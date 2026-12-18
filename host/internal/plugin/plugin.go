// Package plugin charge et lance les connecteurs (ARCHITECTURE.md §5) :
// un exécutable par connecteur, une ligne JSON par message sur stdin/stdout.
package plugin

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"syscall"
	"path/filepath"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// API est la version de l'API connecteur prise en charge.
const API = 1

// Manifest est le contenu de plugin.yaml.
type Manifest struct {
	ID          string   `yaml:"id"`
	Version     string   `yaml:"version"`
	API         int      `yaml:"api"`
	Command     []string `yaml:"command"`
	Events      []string `yaml:"events"`
	Listens     []string `yaml:"listens"`
	Permissions []string `yaml:"permissions"`
	Disabled    bool     `yaml:"disabled"` // true : le connecteur n'est pas lancé
}

// Message est un message JSON échangé avec un connecteur.
type Message struct {
	Type     string         `json:"type"`
	API      int            `json:"api,omitempty"`
	ID       string         `json:"id,omitempty"`
	Version  string         `json:"version,omitempty"`
	Name     string         `json:"name,omitempty"`
	TS       int64          `json:"ts,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	Key      string         `json:"key,omitempty"`
	Anim     string         `json:"anim,omitempty"`
	Text     string         `json:"text,omitempty"`
	TTL      int            `json:"ttl,omitempty"`
	Priority *int           `json:"priority,omitempty"`
	Action   bool           `json:"action,omitempty"`
	// Update (notify) : si la clé est déjà affichée, la modifie sur place sans rejouer
	// l'animation (ADR-044, changement de morceau pendant le CD).
	Update bool `json:"update,omitempty"`
}

// Incoming associe un message à son connecteur d'origine.
type Incoming struct {
	Plugin *Plugin
	Msg    Message
}

// Plugin est un connecteur chargé.
type Plugin struct {
	Manifest
	Dir string

	mu    sync.Mutex
	stdin io.WriteCloser
}

// LoadAll charge tous les connecteurs d'un dossier (un sous-dossier avec plugin.yaml chacun).
func LoadAll(dir string) ([]*Plugin, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []*Plugin
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// Chemin absolu : la commande du connecteur est résolue par rapport à son dossier.
		pdir, err := filepath.Abs(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		raw, err := os.ReadFile(filepath.Join(pdir, "plugin.yaml"))
		if err != nil {
			continue // pas un connecteur
		}
		var m Manifest
		if err := yaml.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("%s/plugin.yaml : %w", e.Name(), err)
		}
		if m.ID == "" || len(m.Command) == 0 {
			return nil, fmt.Errorf("%s/plugin.yaml : id et command sont obligatoires", e.Name())
		}
		if m.Disabled {
			log.Printf("[%s] désactivé (disabled: true)", m.ID)
			continue
		}
		if m.API != API {
			return nil, fmt.Errorf("%s : API %d non prise en charge (attendue : %d)", m.ID, m.API, API)
		}
		out = append(out, &Plugin{Manifest: m, Dir: pdir})
	}
	return out, nil
}

// Declares indique si le connecteur a déclaré cet événement dans `events`.
func (p *Plugin) Declares(name string) bool { return contains(p.Events, name) }

// ListensTo indique si le connecteur écoute cet événement (`listens`, ADR-024).
func (p *Plugin) ListensTo(name string) bool { return contains(p.Listens, name) }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Send envoie un message au connecteur. Sans effet s'il ne tourne pas.
func (p *Plugin) Send(m Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stdin == nil {
		return fmt.Errorf("%s ne tourne pas", p.ID)
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = p.stdin.Write(append(b, '\n'))
	return err
}

// Run lance le connecteur et le relance en cas d'arrêt, au plus 3 fois par heure (ARCHITECTURE.md §5.2).
func (p *Plugin) Run(ctx context.Context, out chan<- Incoming) {
	var starts []time.Time
	for ctx.Err() == nil {
		now := time.Now()
		recent := starts[:0]
		for _, t := range starts {
			if now.Sub(t) < time.Hour {
				recent = append(recent, t)
			}
		}
		starts = recent
		if len(starts) > 3 {
			log.Printf("[%s] trop de redémarrages en une heure : connecteur désactivé", p.ID)
			return
		}
		starts = append(starts, now)
		err := p.runOnce(ctx, out)
		if ctx.Err() != nil {
			return
		}
		log.Printf("[%s] arrêté : %v", p.ID, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// CREATE_NO_WINDOW : processus console lancé sans fenêtre (et ses enfants aussi).
const createNoWindow = 0x08000000

func (p *Plugin) runOnce(ctx context.Context, out chan<- Incoming) error {
	exe := p.Command[0]
	if !filepath.IsAbs(exe) {
		exe = filepath.Join(p.Dir, exe)
	}
	cmd := exec.CommandContext(ctx, exe, p.Command[1:]...)
	cmd.Dir = p.Dir
	// Sans fenêtre : lancé par un claudy.exe sans console (démarrage avec Windows), un
	// connecteur console ouvrirait sinon sa propre fenêtre noire.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	cmd.Stderr = &prefixWriter{prefix: "[" + p.ID + "] "}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	log.Printf("[%s] lancé (pid %d)", p.ID, cmd.Process.Pid)
	p.mu.Lock()
	p.stdin = stdin
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		p.stdin = nil
		p.mu.Unlock()
	}()

	if err := p.Send(Message{Type: "hello", API: API}); err != nil {
		return err
	}
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		var m Message
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			log.Printf("[%s] message JSON invalide ignoré : %v", p.ID, err)
			continue
		}
		out <- Incoming{Plugin: p, Msg: m}
	}
	return cmd.Wait()
}

// prefixWriter relaie la sortie d'erreur d'un connecteur dans le journal du cœur.
type prefixWriter struct{ prefix string }

func (w *prefixWriter) Write(b []byte) (int, error) {
	log.Printf("%s%s", w.prefix, string(trimNL(b)))
	return len(b), nil
}

func trimNL(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}
