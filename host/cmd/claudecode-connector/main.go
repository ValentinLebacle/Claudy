// Connecteur « Claude Code » (ADR-045) : Claudy montre ce que font les sessions Claude
// Code du PC, même nombreuses :
//   - au moins une session travaille → il réfléchit (note sans texte, priorité basse) ;
//   - une session attend une réponse (permission, question) → un « ! » surgit au-dessus
//     de sa tête, avec le ou les projets ;
//   - une session a fini sa réponse → petite joie de quelques secondes, avec le projet.
//
// Source : les hooks de Claude Code (ADR-010). Chaque hook lance ce même programme avec
// `-hook` ; il lit l'événement sur son entrée et le transmet au connecteur par HTTP local
// (127.0.0.1), puis quitte. Aucun appel au modèle, aucun token consommé.
//
// Confidentialité : seuls le type d'événement, l'identifiant de session et le nom du
// dossier du projet sont transmis ; ni prompt, ni réponse, ni commande.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type message struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Version  string `json:"version,omitempty"`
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

// event : ce que le hook transmet (un sous-ensemble de l'entrée des hooks Claude Code).
type event struct {
	Name    string `json:"hook_event_name"`
	Session string `json:"session_id"`
	Cwd     string `json:"cwd"`
	Kind    string `json:"notification_type,omitempty"`
	Tool    string `json:"tool_name,omitempty"`
}

// ---- Mode hook : lancé par Claude Code, transmet l'événement et quitte ----

func runHook(addr string) {
	var e event
	if err := json.NewDecoder(bufio.NewReader(os.Stdin)).Decode(&e); err != nil || e.Name == "" {
		return
	}
	body, _ := json.Marshal(e) // seulement les champs ci-dessus
	req, err := http.NewRequest("POST", "http://"+addr+"/event", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Claudy", "1")
	c := &http.Client{Timeout: time.Second}
	if resp, err := c.Do(req); err == nil {
		resp.Body.Close()
	}
	// Claudy absent : rien à faire, Claude Code ne doit jamais être gêné.
}

// ---- Mode connecteur ----

type status int

const (
	idle status = iota
	working
	waiting
)

type session struct {
	st      status
	project string
	seen    time.Time
}

type board struct {
	mu       sync.Mutex
	sessions map[string]*session
	thinking bool   // note « think » envoyée
	waitText string // texte de la note « wait » envoyée ("" = aucune)
}

const (
	keyThink, keyWait, keyDone = "think", "wait", "done"
	staleAfter                 = 15 * time.Minute // session muette : on l'oublie (fermée sans SessionEnd)
)

var (
	prioThink = 8  // sous le CD de la musique (10), au-dessus du casque (5)
	prioDone  = 22 // clin d'œil, sous les avions (30)
	prioWait  = 45 // une permission bloque Claude : au-dessus des avions
)

// project : nom du dossier, réduit aux caractères que l'écran sait afficher.
func project(cwd string) string {
	n := filepath.Base(filepath.Clean(cwd))
	var b strings.Builder
	for _, r := range n {
		if r >= 32 && r <= 126 && r != '|' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if len(s) > 20 {
		s = s[:19] + "~"
	}
	if s == "" || s == "." {
		s = "Claude"
	}
	return s
}

func (b *board) handle(e event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.sessions[e.Session]
	if s == nil {
		s = &session{}
		b.sessions[e.Session] = s
	}
	s.seen = time.Now()
	if e.Cwd != "" {
		s.project = project(e.Cwd)
	}
	switch e.Name {
	case "PreToolUse":
		s.st = working
		if e.Tool == "AskUserQuestion" { // Claude pose une question et attend la réponse
			s.st = waiting
		}
	case "UserPromptSubmit", "PostToolUse", "PostToolUseFailure", "SubagentStart":
		s.st = working
	case "PermissionRequest":
		s.st = waiting
	case "Notification":
		switch e.Kind {
		case "permission_prompt", "elicitation_dialog":
			s.st = waiting
		case "idle_prompt":
			s.st = idle
		}
	case "Stop":
		if s.st != idle {
			logf.Printf("une session a fini")
			send(message{Type: "notify", Key: keyDone, Anim: "joy", Text: "Fini !|" + s.project,
				TTL: 6, Priority: &prioDone})
		}
		s.st = idle
	case "StopFailure", "SessionEnd":
		s.st = idle
	}
	if e.Name == "SessionEnd" {
		delete(b.sessions, e.Session)
	}
	b.refresh()
}

// refresh met les notes « réfléchit » et « attend » d'accord avec l'état des sessions.
func (b *board) refresh() {
	nWork := 0
	var wait []string
	for id, s := range b.sessions {
		if time.Since(s.seen) > staleAfter {
			delete(b.sessions, id)
			continue
		}
		switch s.st {
		case working:
			nWork++
		case waiting:
			wait = append(wait, s.project)
		}
	}
	switch think := nWork > 0; {
	case think && !b.thinking:
		send(message{Type: "notify", Key: keyThink, Anim: "think", TTL: 600, Priority: &prioThink})
	case !think && b.thinking:
		send(message{Type: "clear", Key: keyThink})
	}
	b.thinking = nWork > 0

	text := ""
	if len(wait) > 0 {
		sort.Strings(wait)
		text = "Claude attend|" + strings.Join(wait, " ")
		if len(wait) > 1 {
			text = "Claude attend x" + string(rune('0'+min(len(wait), 9))) + "|" + strings.Join(wait, " ")
		}
	}
	if text != b.waitText {
		if text == "" {
			send(message{Type: "clear", Key: keyWait})
		} else {
			send(message{Type: "notify", Key: keyWait, Anim: "waiting", Text: text, TTL: 600, Priority: &prioWait})
		}
		b.waitText = text
	}
}

// renew : une note dure 10 min au plus ; on renvoie les notes longues avant leur fin.
func (b *board) renew() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refresh()
	if b.thinking {
		send(message{Type: "notify", Key: keyThink, Anim: "think", TTL: 600, Priority: &prioThink})
	}
	if b.waitText != "" {
		send(message{Type: "notify", Key: keyWait, Anim: "waiting", Text: b.waitText, TTL: 600, Priority: &prioWait})
	}
}

func serve(addr string, b *board) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /event", func(w http.ResponseWriter, r *http.Request) {
		// En-tête obligatoire : une page web ne peut pas l'ajouter sans autorisation (CORS).
		if r.Header.Get("X-Claudy") != "1" {
			http.Error(w, "en-tête X-Claudy manquant", http.StatusForbidden)
			return
		}
		var e event
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&e); err != nil || e.Session == "" {
			http.Error(w, "événement invalide", http.StatusBadRequest)
			return
		}
		b.handle(e)
		w.WriteHeader(http.StatusNoContent)
	})
	// Port encore pris (ancien Claudy qui s'arrête, mise à jour) : on réessaie, sinon les
	// hooks ne seraient plus jamais entendus.
	for wait := 2 * time.Second; ; {
		srv := &http.Server{Addr: addr, Handler: mux, ReadTimeout: 2 * time.Second}
		err := srv.ListenAndServe()
		logf.Printf("écoute sur %s impossible : %v (nouvel essai dans %s)", addr, err, wait)
		time.Sleep(wait)
		if wait < 30*time.Second {
			wait *= 2
		}
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8767", "adresse locale où les hooks envoient les événements")
	hook := flag.Bool("hook", false, "mode hook : lit un événement Claude Code sur l'entrée et le transmet")
	install := flag.Bool("install-hooks", false, "ajoute les hooks Claudy aux réglages Claude Code de l'utilisateur")
	uninstall := flag.Bool("uninstall-hooks", false, "retire les hooks Claudy des réglages Claude Code de l'utilisateur")
	flag.Parse()
	if *install || *uninstall {
		if err := setupHooks(*install); err != nil {
			fmt.Fprintln(os.Stderr, "Claude Code :", err)
			os.Exit(1)
		}
		return
	}
	if *hook {
		runHook(*addr)
		return
	}

	b := &board{sessions: map[string]*session{}}
	start := make(chan struct{})
	go func() {
		<-start
		go serve(*addr, b)
		logf.Printf("à l'écoute des hooks Claude Code sur %s", *addr)
		for range time.Tick(9 * time.Minute) {
			b.renew()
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
			send(message{Type: "hello", ID: "claudecode", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
			}
		case "stop":
			send(message{Type: "clear", Key: keyThink})
			send(message{Type: "clear", Key: keyWait})
			return
		}
	}
}
