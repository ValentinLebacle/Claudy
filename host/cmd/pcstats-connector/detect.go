package main

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"
)

// ---- Profil d'usage (ADR-025 §3, version allégée de l'ADR-041) ----

// profile est l'histogramme (0 à 100 %) des moyennes sur 60 s d'une mesure,
// avec oubli exponentiel : demi-vie = durée déjà mesurée, entre 1 h et 7 jours.
type profile struct {
	Bins  [101]float64 `json:"bins"`  // poids en heures
	Hours float64      `json:"hours"` // durée mesurée en tout
}

func (p *profile) add(v float64, dt time.Duration) {
	h := dt.Hours()
	decay := math.Pow(0.5, h/min(max(p.Hours, 1), 7*24))
	for i := range p.Bins {
		p.Bins[i] *= decay
	}
	p.Bins[int(math.Round(min(max(v, 0), 100)))] += h
	p.Hours += h
}

func (p *profile) percentile(q float64) float64 {
	total := 0.0
	for _, w := range p.Bins {
		total += w
	}
	acc := 0.0
	for i, w := range p.Bins {
		acc += w
		if total > 0 && acc >= q*total {
			return float64(i)
		}
	}
	return 100
}

// limits : plancher et plafond du seuil d'entrée, en %.
type limits struct{ Floor, Ceil float64 }

// entry : seuil d'entrée. Part du plafond (prudent) et rejoint le P99,5 du profil
// en 24 h de mesure.
func (p *profile) entry(l limits) float64 {
	c := min(p.Hours/24, 1)
	return min(max(c*p.percentile(0.995)+(1-c)*l.Ceil, l.Floor), l.Ceil)
}

const exitGap = 10 // seuil de sortie = entrée − 10 points (hystérésis)

// ---- Détection ----

type metric struct {
	name string // affiché : « CPU », « GPU », « RAM »
	lim  limits
	prof profile

	winSum   float64 // moyenne sur 60 s en cours
	winN     int
	winStart time.Time

	above  time.Time // début du dépassement du seuil d'entrée (zéro : en dessous)
	armed  bool      // repassée sous le seuil de sortie depuis sa dernière réaction
	val    float64   // valeur affichée (au moment où elle a rejoint la note)
	margin float64   // écart au seuil, pour l'ordre d'entrée
}

const noteKey = "load" // une seule note, les mesures s'y ajoutent (ADR-041 §4 bis)

type detector struct {
	metrics    []*metric
	hold       time.Duration // durée au-dessus du seuil avant de réagir
	gap        time.Duration // délai minimum entre deux épisodes
	grace      time.Duration // silence après démarrage, réveil, déverrouillage
	ttl        time.Duration
	last       time.Time // début du dernier épisode
	quietUntil time.Time
	ep         []*metric // mesures de la note affichée, dans l'ordre d'entrée
	shownTill  time.Time // fin d'affichage de la note
}

type action struct {
	notify bool // false : clear
	text   string
}

// resume : (re)démarrage, réveil ou déverrouillage. Silence pendant la grâce, et
// la fenêtre de 60 s repart (la pause n'est pas une mesure).
func (d *detector) resume(now time.Time) {
	d.quietUntil = now.Add(d.grace)
	for _, m := range d.metrics {
		m.winSum, m.winN, m.winStart, m.above = 0, 0, now, time.Time{}
	}
}

// step applique une mesure par métrique (NaN : source absente) et renvoie la note
// à envoyer (complétée) ou à retirer.
func (d *detector) step(now time.Time, vals []float64) []action {
	if !now.Before(d.shownTill) {
		d.ep = nil // note expirée
	}
	var ready []*metric
	for i, m := range d.metrics {
		v := vals[i]
		if math.IsNaN(v) {
			continue
		}
		if m.winStart.IsZero() {
			m.winStart = now
		}
		m.winSum += v
		m.winN++
		if dt := now.Sub(m.winStart); dt >= time.Minute {
			m.prof.add(m.winSum/float64(m.winN), dt)
			m.winSum, m.winN, m.winStart = 0, 0, now
		}

		entry := m.prof.entry(m.lim)
		switch {
		case v < entry-exitGap:
			m.armed, m.above = true, time.Time{}
		case v < entry:
			m.above = time.Time{}
		default:
			if m.above.IsZero() {
				m.above = now
			}
			if m.armed && now.Sub(m.above) >= d.hold {
				m.val, m.margin = v, v-entry
				ready = append(ready, m)
			}
		}
	}

	var acts []action
	if len(d.ep) > 0 && allArmed(d.ep) { // toute la charge est redescendue : on éteint
		d.ep, d.shownTill = nil, time.Time{}
		acts = append(acts, action{})
	}
	open := len(d.ep) > 0
	if len(ready) == 0 || (!open && (now.Before(d.quietUntil) || (!d.last.IsZero() && now.Sub(d.last) < d.gap))) {
		return acts
	}
	if !open {
		d.last = now
	}
	sort.SliceStable(ready, func(i, j int) bool { return ready[i].margin > ready[j].margin })
	added := false
	for _, m := range ready {
		m.armed = false // déjà dans la note (redescendue puis remontée) : rien à ajouter
		if !slices.Contains(d.ep, m) {
			d.ep = append(d.ep, m)
			added = true
		}
	}
	if !added {
		return acts
	}
	d.shownTill = now.Add(d.ttl)
	return append(acts, action{notify: true, text: d.text()})
}

func allArmed(ms []*metric) bool {
	for _, m := range ms {
		if !m.armed {
			return false
		}
	}
	return true
}

// text : « CPU 97 % », « CPU 97 %|GPU 99 % », « CPU 97% GPU 99%|RAM 93 % »
// (à trois, la première ligne est tassée pour tenir sur l'écran).
func (d *detector) text() string {
	p := make([]string, len(d.ep))
	for i, m := range d.ep {
		p[i] = fmt.Sprintf("%s %d %%", m.name, int(math.Round(m.val)))
	}
	if len(p) == 3 {
		return strings.ReplaceAll(p[0]+" "+p[1], " %", "%") + "|" + p[2]
	}
	return strings.Join(p, "|")
}
