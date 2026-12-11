// Connecteur de démonstration : envoie une notification actionnable,
// et ouvre un lien dans le navigateur quand on appuie sur le bouton de Claudy.
// Sert à tester la chaîne complète (ADR-026) sans source réelle (avion, Grafana).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"sync"
	"time"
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
	Priority int    `json:"priority,omitempty"`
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

// openURL ouvre un lien http(s) dans le navigateur par défaut de Windows.
func openURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("lien refusé : %q (http ou https uniquement)", raw)
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", u.String()).Start()
}

func main() {
	link := flag.String("url", "https://example.com", "lien ouvert à l'appui sur le bouton")
	flag.Parse()

	count := 0
	notify := func() {
		count++
		send(message{
			// "letter" vient de connectors/demo/anims.yaml (ADR-040), envoyée à la carte par le cœur.
			Type: "notify", Key: fmt.Sprintf("test-%d", count), Anim: "letter",
			Text: fmt.Sprintf("Test %d|appuyez", count), TTL: 120, Priority: 60, Action: true,
		})
		logf.Printf("notification test-%d envoyée", count)
	}

	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		var m message
		if err := json.Unmarshal(in.Bytes(), &m); err != nil {
			logf.Printf("message illisible : %v", err)
			continue
		}
		switch m.Type {
		case "hello":
			send(message{Type: "hello", ID: "demo", Version: "0.1.0"})
			notify()
		case "action":
			logf.Printf("bouton pressé sur %s : ouverture de %s", m.Key, *link)
			if err := openURL(*link); err != nil {
				logf.Printf("%v", err)
			}
			go func() {
				time.Sleep(3 * time.Second)
				notify()
			}()
		case "event":
			logf.Printf("événement reçu : %s", m.Name)
		case "stop":
			return
		}
	}
}
