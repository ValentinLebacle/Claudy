// Connecteur Grafana (ADR-026, ADR-038) : reçoit le webhook d'un contact point Grafana
// (ou d'Alertmanager, même format) sur un port local. Chaque alerte passe par les règles
// de config.yaml : la première qui correspond choisit animation, priorité, texte et lien.
// firing → notify, resolved → clear ; le bouton ouvre le lien de l'alerte affichée.
package main

import (
	"bufio"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// ---- Configuration ----

type Rule struct {
	Match    map[string]string `yaml:"match"` // étiquette → expression régulière (ancrée)
	Anim     string            `yaml:"anim"`
	Priority *int              `yaml:"priority"`
	TTL      int               `yaml:"ttl"`
	Text     string            `yaml:"text"`
	Link     string            `yaml:"link"`
	Action   *bool             `yaml:"action"`
	re       map[string]*regexp.Regexp
}

type Config struct {
	Listen   string `yaml:"listen"`
	Path     string `yaml:"path"`
	TokenEnv string `yaml:"token_env"`
	Rules    []Rule `yaml:"rules"`
	token    string
}

func parseConfig(raw []byte) (*Config, error) {
	c := &Config{Listen: "127.0.0.1:8767", Path: "/grafana", TokenEnv: "CLAUDY_GRAFANA_TOKEN"}
	if err := yaml.Unmarshal(raw, c); err != nil {
		return nil, err
	}
	if len(c.Rules) == 0 {
		return nil, errors.New("aucune règle dans la configuration")
	}
	for i := range c.Rules {
		r := &c.Rules[i]
		r.re = map[string]*regexp.Regexp{}
		for k, v := range r.Match {
			re, err := regexp.Compile("^(?:" + v + ")$")
			if err != nil {
				return nil, fmt.Errorf("règle %d, %s : %w", i+1, k, err)
			}
			r.re[k] = re
		}
		if r.Priority == nil {
			p := 60
			r.Priority = &p
		}
		if r.TTL <= 0 || r.TTL > 600 {
			r.TTL = 600
		}
		if r.Text == "" {
			r.Text = "{alertname}|{summary}"
		}
		if r.Action == nil {
			t := true
			r.Action = &t
		}
	}
	return c, nil
}

// ---- Protocole connecteur (JSON, une ligne par message) ----

type message struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Version  string `json:"version,omitempty"`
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

// ---- Webhook Grafana / Alertmanager ----

type alert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	Fingerprint  string            `json:"fingerprint"`
	GeneratorURL string            `json:"generatorURL"`
	SilenceURL   string            `json:"silenceURL"`
	DashboardURL string            `json:"dashboardURL"`
	PanelURL     string            `json:"panelURL"`
}

type payload struct {
	Alerts []alert `json:"alerts"`
}

func (a alert) key() string {
	if a.Fingerprint != "" {
		return a.Fingerprint
	}
	ks := make([]string, 0, len(a.Labels))
	for k, v := range a.Labels {
		ks = append(ks, k+"="+v)
	}
	sort.Strings(ks)
	return strings.Join(ks, ",")
}

// field renvoie l'étiquette, sinon l'annotation, sinon le champ de l'alerte du même nom.
// esc ne s'applique qu'aux étiquettes et annotations : les champs *URL sont déjà des liens.
func (a alert) field(name string, esc func(string) string) string {
	if v, ok := a.Labels[name]; ok {
		return esc(v)
	}
	if v, ok := a.Annotations[name]; ok {
		return esc(v)
	}
	switch name {
	case "status":
		return a.Status
	case "fingerprint":
		return a.Fingerprint
	case "dashboardURL":
		return a.DashboardURL
	case "panelURL":
		return a.PanelURL
	case "generatorURL":
		return a.GeneratorURL
	case "silenceURL":
		return a.SilenceURL
	}
	return ""
}

var placeholder = regexp.MustCompile(`\{([A-Za-z0-9_.]+)\}`)

func expand(tpl string, a alert, esc func(string) string) string {
	return placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
		return a.field(m[1:len(m)-1], esc)
	})
}

func (c *Config) rule(a alert) *Rule {
	for i := range c.Rules {
		r := &c.Rules[i]
		ok := true
		for k, re := range r.re {
			if !re.MatchString(a.Labels[k]) {
				ok = false
				break
			}
		}
		if ok {
			return r
		}
	}
	return nil
}

func linkFor(r *Rule, a alert) string {
	if r.Link != "" {
		return expand(r.Link, a, url.QueryEscape)
	}
	for _, u := range []string{a.DashboardURL, a.PanelURL, a.GeneratorURL} {
		if u != "" {
			return u
		}
	}
	return ""
}

// ---- État : alertes affichées, pour le bouton et le retrait ----

type state struct {
	mu    sync.Mutex
	links map[string]string // clé → lien
}

// handle traduit un envoi du webhook en messages pour le cœur.
func (s *state) handle(c *Config, p payload) []message {
	s.mu.Lock()
	defer s.mu.Unlock()
	var notes, clears []message
	for _, a := range p.Alerts {
		k := a.key()
		if a.Status == "resolved" {
			if _, shown := s.links[k]; shown {
				delete(s.links, k)
				clears = append(clears, message{Type: "clear", Key: k})
			}
			continue
		}
		r := c.rule(a)
		if r == nil {
			continue
		}
		s.links[k] = linkFor(r, a)
		prio := *r.Priority
		notes = append(notes, message{Type: "notify", Key: k, Anim: r.Anim,
			Text: expand(r.Text, a, func(v string) string { return v }), TTL: r.TTL,
			Priority: &prio, Action: *r.Action && s.links[k] != ""})
	}
	// La plus prioritaire en dernier : c'est elle qui reste affichée.
	sort.SliceStable(notes, func(i, j int) bool { return *notes[i].Priority < *notes[j].Priority })
	return append(clears, notes...)
}

func (s *state) link(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.links[key]
}

func (s *state) serve(c *Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != c.Path {
			http.NotFound(w, req)
			return
		}
		if req.Method != http.MethodPost && req.Method != http.MethodPut {
			http.Error(w, "POST ou PUT", http.StatusMethodNotAllowed)
			return
		}
		if c.token != "" {
			got := strings.TrimSpace(strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer "))
			if subtle.ConstantTimeCompare([]byte(got), []byte(c.token)) != 1 {
				logf.Printf("webhook refusé : jeton absent ou faux (%s)", req.RemoteAddr)
				http.Error(w, "jeton refusé", http.StatusUnauthorized)
				return
			}
		}
		var p payload
		if err := json.NewDecoder(io.LimitReader(req.Body, 1<<20)).Decode(&p); err != nil {
			http.Error(w, "JSON invalide", http.StatusBadRequest)
			return
		}
		for _, m := range s.handle(c, p) {
			send(m)
			logf.Printf("%s %s", m.Type, m.Key)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func openURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("lien refusé : %q (http ou https uniquement)", raw)
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", u.String()).Start()
}

func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ---- Programme ----

func main() {
	cfgPath := flag.String("config", "config.yaml", "fichier de configuration")
	flag.Parse()

	raw, err := os.ReadFile(*cfgPath)
	if err == nil {
		var c *Config
		if c, err = parseConfig(raw); err == nil {
			run(c)
			return
		}
	}
	logf.Printf("configuration : %v", err)
	os.Exit(1)
}

func run(c *Config) {
	c.token = os.Getenv(c.TokenEnv)
	if c.token == "" && !loopback(c.Listen) {
		logf.Printf("écoute sur %s (hors de cette machine) sans jeton : refusé. Définir la variable %s.", c.Listen, c.TokenEnv)
		os.Exit(1)
	}
	s := &state{links: map[string]string{}}
	start := make(chan struct{})
	go func() {
		<-start // rien n'est envoyé au cœur avant le hello
		logf.Printf("webhook sur http://%s%s, %d règle(s), jeton %s", c.Listen, c.Path, len(c.Rules),
			map[bool]string{true: "exigé", false: "non défini"}[c.token != ""])
		if err := http.ListenAndServe(c.Listen, s.serve(c)); err != nil {
			logf.Printf("écoute impossible : %v", err)
			os.Exit(1)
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
			send(message{Type: "hello", ID: "grafana", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
			}
		case "action":
			link := s.link(m.Key)
			logf.Printf("bouton : ouverture de %s", link)
			if err := openURL(link); err != nil {
				logf.Printf("%v", err)
			}
		case "stop":
			return
		}
	}
}
