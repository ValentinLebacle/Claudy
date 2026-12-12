// Connecteur « avions » (ADR-024, ADR-030) : surveille des zones géographiques.
// Quand un avion entre dans une zone, Claudy joue l'animation d'aviateur et affiche
// son indicatif ; un appui sur le bouton ouvre la page de suivi de l'avion.
//
// Données : API publique adsb.lol, GET /v2/point/{lat}/{lon}/{rayon_nm}.
// Sans clé : 500 requêtes par jour et par IP. Le connecteur répartit un budget
// quotidien sur les heures d'activité prévues (active_hours) et ne consomme rien
// quand le PC est verrouillé ou en veille.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"
)

// ---- Configuration (config.yaml, dans le dossier du connecteur) ----

type Zone struct {
	Name     string  `yaml:"name"`
	Lat      float64 `yaml:"lat"`
	Lon      float64 `yaml:"lon"`
	RadiusKm float64 `yaml:"radius_km"`
	MaxAltFt int     `yaml:"max_alt_ft"` // 0 = pas de limite
	Priority int     `yaml:"priority"`
}

type Config struct {
	PollSeconds     int     `yaml:"poll_seconds"` // 0 = automatique (budget / heures d'activité)
	ActiveHours     float64 `yaml:"active_hours"` // heures d'activité du PC par jour (mode automatique)
	DailyBudget     int     `yaml:"daily_budget"` // requêtes par jour au plus (0 = selon la clé)
	APIKey          string  `yaml:"api_key"`
	API             string  `yaml:"api"`
	Link            string  `yaml:"link"`
	Units           string  `yaml:"units"` // m ou ft
	TTLSeconds      int     `yaml:"ttl_seconds"`
	CooldownMinutes int     `yaml:"cooldown_minutes"`
	IncludeGround   bool    `yaml:"include_ground"`
	Zones           []Zone  `yaml:"zones"`
}

func loadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Config{ActiveHours: 12, API: "https://api.adsb.lol", Link: "https://adsb.lol/?icao={hex}",
		Units: "m", TTLSeconds: 120, CooldownMinutes: 15}
	if err := yaml.Unmarshal(raw, c); err != nil {
		return nil, err
	}
	if len(c.Zones) == 0 {
		return nil, errors.New("aucune zone dans la configuration")
	}
	for i, z := range c.Zones {
		if z.RadiusKm <= 0 || z.RadiusKm > 460 {
			return nil, fmt.Errorf("zone %q : radius_km doit être entre 0 et 460", z.Name)
		}
		if z.Priority == 0 {
			c.Zones[i].Priority = 30
		}
	}
	// Budget quotidien : 500 requêtes sans clé, on garde une marge (480).
	// Avec une clé, le quota dépend de la clé : 1 000 au moins, marge comprise 950.
	if c.DailyBudget <= 0 {
		if c.APIKey == "" {
			c.DailyBudget = 480
		} else {
			c.DailyBudget = 950
		}
	}
	if c.ActiveHours <= 0 || c.ActiveHours > 24 {
		c.ActiveHours = 12
	}
	// Mode automatique : le budget est réparti sur les heures d'activité prévues.
	// Verrouillé ou en veille, le connecteur ne consomme rien : 12 h d'usage réel
	// tiennent donc dans le budget, même si le PC reste allumé toute la journée.
	if c.PollSeconds <= 0 {
		c.PollSeconds = int(math.Ceil(c.ActiveHours * 3600 * float64(len(c.Zones)) / float64(c.DailyBudget)))
	} else {
		hours := float64(c.DailyBudget) * float64(c.PollSeconds) / float64(len(c.Zones)) / 3600.0
		logf.Printf("intervalle fixe de %d s : budget de %d requêtes épuisé après %.1f h d'activité", c.PollSeconds, c.DailyBudget, hours)
	}
	if c.PollSeconds < 5 {
		c.PollSeconds = 5
	}
	return c, nil
}

// ---- Protocole connecteur (JSON, une ligne par message) ----

type message struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Version  string `json:"version,omitempty"`
	Name     string `json:"name,omitempty"`
	Key      string `json:"key,omitempty"`
	Anim     string `json:"anim,omitempty"`
	Text     string `json:"text,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Priority *int   `json:"priority,omitempty"`
	Action   bool   `json:"action,omitempty"`
}

var (
	outMu sync.Mutex
	out   = json.NewEncoder(os.Stdout)
	logf  = log.New(os.Stderr, "", 0) // stdout est réservé au protocole
)

func send(m message) {
	outMu.Lock()
	defer outMu.Unlock()
	if err := out.Encode(m); err != nil {
		logf.Printf("écriture impossible : %v", err)
	}
}

// ---- Données d'avions ----

type aircraft struct {
	Hex     string          `json:"hex"`
	Flight  *string         `json:"flight"`
	Reg     *string         `json:"r"`
	Type    *string         `json:"t"`
	Lat     *float64        `json:"lat"`
	Lon     *float64        `json:"lon"`
	AltBaro json.RawMessage `json:"alt_baro"` // pieds, ou "ground"
}

type apiResponse struct {
	Ac  []aircraft `json:"ac"`
	Msg string     `json:"msg"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

// altitude : (pieds, au sol, connue)
func altitude(raw json.RawMessage) (int, bool, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false, false
	}
	if s == `"ground"` {
		return 0, true, true
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false, false
	}
	return v, false, true
}

func distanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * r * math.Asin(math.Sqrt(a))
}

var client = &http.Client{Timeout: 15 * time.Second}

// errRateLimited porte le délai demandé par le serveur (réponse 429).
type errRateLimited struct{ wait time.Duration }

func (e errRateLimited) Error() string { return fmt.Sprintf("quota dépassé, attente %s", e.wait) }

func fetchZone(c *Config, z Zone) ([]aircraft, error) {
	nm := int(math.Ceil(z.RadiusKm / 1.852))
	if nm < 1 {
		nm = 1
	}
	u := fmt.Sprintf("%s/v2/point/%.4f/%.4f/%d", strings.TrimRight(c.API, "/"), z.Lat, z.Lon, nm)
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "claudy-planes/0.1")
	if c.APIKey != "" {
		req.Header.Set("x-api-key", c.APIKey)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		wait := 10 * time.Minute
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			wait = time.Duration(s) * time.Second
		}
		return nil, errRateLimited{wait}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var r apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	return r.Ac, nil
}

// ---- Suivi des avions dans les zones ----

type tracked struct {
	ac   aircraft
	zone Zone
}

type state struct {
	mu      sync.Mutex
	inside  map[string]tracked   // avions actuellement dans une zone (clé : hex)
	leftAt  map[string]time.Time // sortie de zone, pour le délai avant une nouvelle alerte
	shownAt map[string]time.Time
}

func newState() *state {
	return &state{inside: map[string]tracked{}, leftAt: map[string]time.Time{}, shownAt: map[string]time.Time{}}
}

func label(ac aircraft) string {
	if f := str(ac.Flight); f != "" {
		return f
	}
	if r := str(ac.Reg); r != "" {
		return r
	}
	return strings.ToUpper(strings.TrimPrefix(ac.Hex, "~"))
}

func noteText(c *Config, ac aircraft) string {
	line2 := str(ac.Type)
	if ft, ground, ok := altitude(ac.AltBaro); ok && !ground {
		alt := fmt.Sprintf("%d ft", ft)
		if c.Units == "m" {
			alt = fmt.Sprintf("%d m", int(math.Round(float64(ft)*0.3048/10)*10))
		}
		line2 = strings.TrimSpace(line2 + " " + alt)
	}
	if line2 == "" {
		return label(ac)
	}
	return label(ac) + "|" + line2
}

// poll interroge toutes les zones et envoie notify / clear.
func (s *state) poll(c *Config) error {
	now := time.Now()
	found := map[string]tracked{}
	for _, z := range c.Zones {
		list, err := fetchZone(c, z)
		if err != nil {
			return fmt.Errorf("zone %q : %w", z.Name, err)
		}
		for _, ac := range list {
			if ac.Lat == nil || ac.Lon == nil || ac.Hex == "" {
				continue
			}
			ft, ground, known := altitude(ac.AltBaro)
			if ground && !c.IncludeGround {
				continue
			}
			if z.MaxAltFt > 0 && known && !ground && ft > z.MaxAltFt {
				continue
			}
			if distanceKm(z.Lat, z.Lon, *ac.Lat, *ac.Lon) > z.RadiusKm {
				continue
			}
			// Plusieurs zones : on garde la plus prioritaire.
			if prev, ok := found[ac.Hex]; !ok || z.Priority > prev.zone.Priority {
				found[ac.Hex] = tracked{ac: ac, zone: z}
			}
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	cooldown := time.Duration(c.CooldownMinutes) * time.Minute

	// Entrées, dans l'ordre de priorité (la plus haute en dernier : c'est elle qui reste affichée).
	var entering []tracked
	for hex, t := range found {
		if _, already := s.inside[hex]; already {
			s.inside[hex] = t // position à jour, pour le lien
			continue
		}
		if left, ok := s.leftAt[hex]; ok && now.Sub(left) < cooldown {
			s.inside[hex] = t // déjà signalé il y a peu : suivi sans nouvelle alerte
			continue
		}
		entering = append(entering, t)
	}
	sort.Slice(entering, func(i, j int) bool { return entering[i].zone.Priority < entering[j].zone.Priority })
	for _, t := range entering {
		hex := t.ac.Hex
		s.inside[hex] = t
		s.shownAt[hex] = now
		prio := t.zone.Priority
		send(message{Type: "notify", Key: hex, Anim: "pilot", Text: noteText(c, t.ac),
			TTL: c.TTLSeconds, Priority: &prio, Action: true})
		logf.Printf("entrée dans %q : %s (%s)", t.zone.Name, label(t.ac), hex)
	}

	// Sorties
	for hex, t := range s.inside {
		if _, still := found[hex]; still {
			continue
		}
		delete(s.inside, hex)
		s.leftAt[hex] = now
		if _, shown := s.shownAt[hex]; shown {
			delete(s.shownAt, hex)
			send(message{Type: "clear", Key: hex})
			logf.Printf("sortie de %q : %s", t.zone.Name, label(t.ac))
		}
	}
	// Oubli des vieux départs
	for hex, left := range s.leftAt {
		if now.Sub(left) > cooldown {
			delete(s.leftAt, hex)
		}
	}
	return nil
}

func (s *state) lookup(hex string) (aircraft, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.inside[hex]
	return t.ac, ok
}

// ---- Lien de suivi ----

func trackingURL(c *Config, hex string, ac aircraft) string {
	r := strings.NewReplacer(
		"{hex}", url.PathEscape(strings.ToLower(strings.TrimPrefix(hex, "~"))),
		"{flight}", url.PathEscape(str(ac.Flight)),
		"{reg}", url.PathEscape(str(ac.Reg)),
	)
	return r.Replace(c.Link)
}

func openURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("lien refusé : %q (http ou https uniquement)", raw)
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", u.String()).Start()
}

// ---- Programme ----

func main() {
	cfgPath := flag.String("config", "config.yaml", "fichier de configuration")
	fake := flag.Bool("fake", false, "test : simule un avion qui entre dans la première zone toutes les 60 s")
	flag.Parse()

	c, err := loadConfig(*cfgPath)
	if err != nil {
		logf.Printf("configuration : %v", err)
		os.Exit(1)
	}
	s := newState()
	start := make(chan struct{})

	go func() {
		<-start
		if *fake {
			runFake(c, s)
			return
		}
		b := loadBudget(filepath.Join(filepath.Dir(*cfgPath), "budget.json"))
		logf.Printf("%d zone(s), interrogation toutes les %d s (budget %d requêtes par jour pour %.0f h d'activité, %d déjà utilisées aujourd'hui)",
			len(c.Zones), c.PollSeconds, c.DailyBudget, c.ActiveHours, c.DailyBudget-b.left(time.Now(), c.DailyBudget))
		netFails := 0 // erreurs réseau consécutives
		for {
			wait := time.Duration(c.PollSeconds) * time.Second
			// PC verrouillé ou en veille : personne ne regarde, on économise le quota (ADR-024).
			if paused.Load() {
				time.Sleep(5 * time.Second)
				continue
			}
			// Budget du jour épuisé : on attend le lendemain plutôt que de se faire refuser (429).
			if now := time.Now(); b.left(now, c.DailyBudget) < len(c.Zones) {
				d := untilTomorrow(now)
				logf.Printf("budget du jour épuisé (%d requêtes) : reprise dans %s", c.DailyBudget, d.Round(time.Minute))
				time.Sleep(d)
				continue
			}
			b.spend(len(c.Zones))
			if err := s.poll(c); err != nil {
				var rl errRateLimited
				var ue *url.Error
				switch {
				case errors.As(err, &rl):
					wait = rl.wait
				case errors.As(err, &ue):
					// Erreur réseau (délai dépassé, connexion refusée…) : la requête n'a
					// sans doute pas abouti, on ne la compte pas et on réessaie vite,
					// 15 s puis 30 s, 60 s… sans dépasser l'intervalle normal.
					b.spend(-1)
					netFails++
					retry := time.Duration(15<<min(netFails-1, 4)) * time.Second
					if retry < wait {
						wait = retry
					}
				}
				logf.Printf("interrogation : %v (nouvel essai dans %s)", err, wait)
			} else {
				netFails = 0
			}
			time.Sleep(wait)
		}
	}()

	in := bufio.NewScanner(os.Stdin)
	started := false
	for in.Scan() {
		var m message
		if err := json.Unmarshal(in.Bytes(), &m); err != nil {
			continue
		}
		switch m.Type {
		case "hello":
			send(message{Type: "hello", ID: "planes", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
			}
		case "action":
			ac, ok := s.lookup(m.Key)
			if !ok {
				ac = aircraft{Hex: m.Key}
			}
			link := trackingURL(c, m.Key, ac)
			logf.Printf("bouton : ouverture du suivi de %s : %s", label(ac), link)
			if err := openURL(link); err != nil {
				logf.Printf("%v", err)
			}
		case "event":
			switch m.Name {
			case "system.session.locked", "system.power.sleep":
				paused.Store(true)
				logf.Printf("pause (%s)", m.Name)
			case "system.session.unlocked", "system.power.wake":
				paused.Store(false)
				logf.Printf("reprise (%s)", m.Name)
			}
		case "stop":
			return
		}
	}
}

var paused atomic.Bool

// ---- Budget quotidien (compteur gardé dans budget.json, pour survivre aux redémarrages) ----

type budget struct {
	path string
	Day  string `json:"day"`  // jour local, AAAA-MM-JJ
	Used int    `json:"used"` // requêtes déjà faites ce jour-là
}

func loadBudget(path string) *budget {
	b := &budget{path: path}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, b)
	}
	return b
}

// left renvoie le nombre de requêtes restantes aujourd'hui (remis à zéro au changement de jour).
func (b *budget) left(now time.Time, limit int) int {
	if day := now.Format("2006-01-02"); b.Day != day {
		b.Day, b.Used = day, 0
	}
	return limit - b.Used
}

func (b *budget) spend(n int) {
	b.Used += n
	if raw, err := json.Marshal(b); err == nil {
		_ = os.WriteFile(b.path, raw, 0o644)
	}
}

// untilTomorrow renvoie la durée jusqu'à minuit et une minute (heure locale).
func untilTomorrow(now time.Time) time.Duration {
	y, m, d := now.Date()
	return time.Date(y, m, d+1, 0, 1, 0, 0, now.Location()).Sub(now)
}

// runFake simule le passage d'un avion (test sans requête réseau). Indicatif et
// adresse ICAO d'un vol réel (EZY24PA, 406319) pour que le lien de suivi mène
// à une vraie page. Type plausible (A320, flotte easyJet) pour tester son affichage ;
// immatriculation inconnue.
func runFake(c *Config, s *state) {
	z := c.Zones[0]
	flight := "EZY24PA "
	typ := "A320"
	const hex = "406319"
	for {
		time.Sleep(5 * time.Second)
		lat, lon := z.Lat, z.Lon
		ac := aircraft{Hex: hex, Flight: &flight, Type: &typ, Lat: &lat, Lon: &lon, AltBaro: json.RawMessage("3500")}
		s.mu.Lock()
		s.inside[hex] = tracked{ac: ac, zone: z}
		s.shownAt[hex] = time.Now()
		s.mu.Unlock()
		prio := z.Priority
		send(message{Type: "notify", Key: hex, Anim: "pilot", Text: noteText(c, ac),
			TTL: c.TTLSeconds, Priority: &prio, Action: true})
		logf.Printf("[test] avion fictif %s dans %q", label(ac), z.Name)
		time.Sleep(55 * time.Second)
		send(message{Type: "clear", Key: hex})
	}
}
