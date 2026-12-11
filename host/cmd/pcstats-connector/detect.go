package main

import (
	"fmt"
	"math"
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
	key  string // clé de la note : « cpu », « gpu », « ram »
	lim  limits
	prof profile

	winSum   float64 // moyenne sur 60 s en cours
	winN     int
	winStart time.Time

	above     time.Time // début du dépassement du seuil d'entrée (zéro : en dessous)
	armed     bool      // repassée sous le seuil de sortie depuis la dernière réaction
	shownTill time.Time // fin d'affichage de sa note
}

type detector struct {
	metrics    []*metric
	hold       time.Duration // durée au-dessus du seuil avant de réagir
	gap        time.Duration // délai minimum entre deux réactions
	grace      time.Duration // silence après démarrage, réveil, déverrouillage
	ttl        time.Duration
	last       time.Time // dernière réaction
	quietUntil time.Time
}

type action struct {
	notify    bool // false : clear
	key, text string
}

// resume : (re)démarrage, réveil ou déverrouillage. Silence pendant la grâce, et
// la fenêtre de 60 s repart (la pause n'est pas une mesure).
func (d *detector) resume(now time.Time) {
	d.quietUntil = now.Add(d.grace)
	for _, m := range d.metrics {
		m.winSum, m.winN, m.winStart, m.above = 0, 0, now, time.Time{}
	}
}

// step applique une mesure par métrique (NaN : source absente) et renvoie les
// notes à envoyer ou à retirer.
func (d *detector) step(now time.Time, vals []float64) []action {
	var acts []action
	var best *metric
	var bestV, bestMargin float64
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
			if now.Before(m.shownTill) { // la charge est redescendue : on éteint
				m.shownTill = time.Time{}
				acts = append(acts, action{key: m.key})
			}
		case v < entry:
			m.above = time.Time{}
		default:
			if m.above.IsZero() {
				m.above = now
			}
			if m.armed && now.Sub(m.above) >= d.hold && v-entry >= bestMargin {
				best, bestV, bestMargin = m, v, v-entry
			}
		}
	}
	if best != nil && !now.Before(d.quietUntil) && (d.last.IsZero() || now.Sub(d.last) >= d.gap) {
		d.last = now
		best.armed = false
		best.shownTill = now.Add(d.ttl)
		acts = append(acts, action{notify: true, key: best.key,
			text: fmt.Sprintf("%s %d %%", best.name, int(math.Round(bestV)))})
	}
	return acts
}
