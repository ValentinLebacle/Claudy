// Connecteur « stats PC » (ADR-041) : quand le CPU, le GPU ou la RAM restent au-dessus
// d'un seuil inhabituel pour ce PC, Claudy « s'excite » (animation overdrive, flammes)
// et affiche la stat, par exemple « CPU 97 % ».
//
// Seuils appris sur l'usage du PC (ADR-025 §3, version allégée) : profil.json.
// Confidentialité : mesures et profil restent sur le PC ; seul le texte de la note
// part vers la carte. Aucun nom de processus n'est lu.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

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

// Config : config.yaml facultatif, dans le dossier du connecteur.
type Config struct {
	HoldSeconds  int        `yaml:"hold_seconds"`  // charge soutenue avant de réagir
	GapMinutes   int        `yaml:"gap_minutes"`   // délai minimum entre deux réactions
	GraceSeconds int        `yaml:"grace_seconds"` // silence après démarrage, réveil, déverrouillage
	TTLSeconds   int        `yaml:"ttl_seconds"`
	Priority     int        `yaml:"priority"`
	CPU          [2]float64 `yaml:"cpu"` // [plancher, plafond] du seuil d'entrée, en %
	GPU          [2]float64 `yaml:"gpu"`
	RAM          [2]float64 `yaml:"ram"`
}

func loadConfig(path string) (*Config, error) {
	c := &Config{HoldSeconds: 20, GapMinutes: 15, GraceSeconds: 120, TTLSeconds: 30, Priority: 25,
		CPU: [2]float64{60, 95}, GPU: [2]float64{60, 95}, RAM: [2]float64{75, 92}}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, c); err != nil {
		return nil, err
	}
	for _, l := range [][2]float64{c.CPU, c.GPU, c.RAM} {
		if l[0] <= 0 || l[0] > l[1] || l[1] > 100 {
			return nil, fmt.Errorf("plancher et plafond invalides : %v", l)
		}
	}
	return c, nil
}

func newDetector(c *Config) *detector {
	d := &detector{
		hold:  time.Duration(c.HoldSeconds) * time.Second,
		gap:   time.Duration(c.GapMinutes) * time.Minute,
		grace: time.Duration(c.GraceSeconds) * time.Second,
		ttl:   time.Duration(c.TTLSeconds) * time.Second,
	}
	for _, m := range []struct {
		name, key string
		l         [2]float64
	}{{"CPU", "cpu", c.CPU}, {"GPU", "gpu", c.GPU}, {"RAM", "ram", c.RAM}} {
		d.metrics = append(d.metrics, &metric{name: m.name, key: m.key, lim: limits{m.l[0], m.l[1]}, armed: true})
	}
	return d
}

// Profils enregistrés dans profile.json : clé de la mesure → profil.
func loadProfiles(path string, d *detector) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	p := map[string]profile{}
	if err := json.Unmarshal(raw, &p); err != nil {
		logf.Printf("%s illisible, apprentissage relancé : %v", path, err)
		return
	}
	for _, m := range d.metrics {
		m.prof = p[m.key]
	}
}

func saveProfiles(path string, d *detector) {
	p := map[string]profile{}
	for _, m := range d.metrics {
		p[m.key] = m.prof
	}
	raw, _ := json.Marshal(p)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		logf.Printf("profil non enregistré : %v", err)
	}
}

func main() {
	cfgPath := flag.String("config", "config.yaml", "fichier de configuration (facultatif)")
	profPath := flag.String("profile", "profile.json", "profil d'usage appris")
	every := flag.Duration("every", 2*time.Second, "intervalle de mesure")
	once := flag.Bool("once", false, "affiche une mesure CPU, GPU, RAM et quitte (test)")
	flag.Parse()

	c, err := loadConfig(*cfgPath)
	if err != nil {
		logf.Fatalf("configuration : %v", err)
	}

	cpu := &cpuReader{}
	cpu.read()
	gpu, gpuSrc := newGPU() // attend 1 s : sert aussi d'intervalle pour la première mesure CPU
	if gpu == nil {
		logf.Printf("GPU : aucune source (ni compteurs PDH, ni nvidia-smi), mesure désactivée")
	} else {
		logf.Printf("GPU : %s", gpuSrc)
	}
	read := func() []float64 {
		g := nan
		if gpu != nil {
			g = gpu.read()
		}
		return []float64{cpu.read(), g, readRAM()}
	}

	if *once {
		time.Sleep(*every) // compteurs de taux : un intervalle depuis le relevé précédent
		v := read()
		fmt.Printf("CPU %.1f %%  GPU %.1f %%  RAM %.0f %%\n", v[0], v[1], v[2])
		return
	}

	d := newDetector(c)
	loadProfiles(*profPath, d)
	var mu sync.Mutex // protège d et paused
	paused := false

	start := make(chan struct{})
	go func() {
		<-start
		mu.Lock()
		d.resume(time.Now())
		for _, m := range d.metrics {
			logf.Printf("%s : seuil %.0f %% (profil sur %.1f h)", m.name, m.prof.entry(m.lim), m.prof.Hours)
		}
		mu.Unlock()
		lastSave := time.Now()
		for range time.Tick(*every) {
			v := read()
			mu.Lock()
			if !paused {
				for _, a := range d.step(time.Now(), v) {
					if a.notify {
						logf.Printf("à fond : %s", a.text)
						send(message{Type: "notify", Key: a.key, Anim: "overdrive", Text: a.text,
							TTL: c.TTLSeconds, Priority: &c.Priority})
					} else {
						logf.Printf("%s redescendu", a.key)
						send(message{Type: "clear", Key: a.key})
					}
				}
			}
			if time.Since(lastSave) >= 10*time.Minute {
				lastSave = time.Now()
				saveProfiles(*profPath, d)
			}
			mu.Unlock()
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
			send(message{Type: "hello", ID: "pcstats", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
			}
		case "event":
			mu.Lock()
			switch m.Name {
			case "system.session.locked", "system.power.sleep":
				paused = true
			case "system.session.unlocked", "system.power.wake":
				paused = false
				d.resume(time.Now())
			}
			mu.Unlock()
		case "stop":
			mu.Lock()
			saveProfiles(*profPath, d)
			mu.Unlock()
			for _, k := range []string{"cpu", "gpu", "ram"} {
				send(message{Type: "clear", Key: k})
			}
			return
		}
	}
	mu.Lock()
	saveProfiles(*profPath, d)
	mu.Unlock()
}
