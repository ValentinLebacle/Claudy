// Package sim sert le simulateur d'écran : une page locale qui dessine ce que
// l'écran de Claudy afficherait, à partir des lignes SCR de la carte (build c3-sim).
package sim

import (
	_ "embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed screen.html
var page []byte

// Hub diffuse les lignes SCR aux pages ouvertes.
type Hub struct {
	// OnMood impose une humeur depuis la page (tests) ; "" = retour à l'automatique.
	OnMood func(mood string)
	// OnFactory active (true) ou annule (false) le mode « sortie d'usine » (ADR-035),
	// avec le prénom facultatif du destinataire (ADR-042). Erreur : prénom refusé.
	OnFactory func(on bool, name string) error
	// OnAbsent simule un PC absent (true) ou de retour (false), ADR-039.
	OnAbsent func(on bool)

	mu       sync.Mutex
	clients  map[chan string]struct{}
	lastPose string
	lastNote string
}

// New crée un Hub.
func New() *Hub { return &Hub{clients: map[chan string]struct{}{}} }

// Publish transmet une ligne SCR (sans la somme de contrôle) aux pages ouvertes.
func (h *Hub) Publish(payload string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case strings.HasPrefix(payload, "SCR pose "):
		h.lastPose = payload
	case strings.HasPrefix(payload, "SCR note "):
		h.lastNote = payload
	}
	for c := range h.clients {
		select {
		case c <- payload:
		default: // page trop lente : l'image suivante la rattrapera
		}
	}
}

// Serve écoute sur addr (localhost seulement) jusqu'à l'arrêt du programme.
func (h *Hub) Serve(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("le simulateur n'écoute que sur la machine locale (reçu %q)", host)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /events", h.events)
	mux.HandleFunc("POST /mood", func(w http.ResponseWriter, r *http.Request) {
		if !fromPage(w, r) {
			return
		}
		m := r.URL.Query().Get("m")
		switch m {
		case "", "normal", "watch", "sleep", "chill":
		default:
			http.Error(w, "humeur inconnue", http.StatusBadRequest)
			return
		}
		if h.OnMood != nil {
			h.OnMood(m)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /factory", func(w http.ResponseWriter, r *http.Request) {
		if !fromPage(w, r) {
			return
		}
		on := r.URL.Query().Get("on")
		if on != "0" && on != "1" {
			http.Error(w, "on=0 ou on=1", http.StatusBadRequest)
			return
		}
		if h.OnFactory != nil {
			if err := h.OnFactory(on == "1", r.URL.Query().Get("owner")); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /absent", func(w http.ResponseWriter, r *http.Request) {
		if !fromPage(w, r) {
			return
		}
		if h.OnAbsent != nil {
			h.OnAbsent(r.URL.Query().Get("on") == "1")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	log.Printf("simulateur d'écran : http://%s/", addr)
	return http.ListenAndServe(addr, mux)
}

// fromPage exige l'en-tête X-Claudy : un autre site ne peut pas l'ajouter sans accord
// CORS, ce qui empêche une page web quelconque de piloter Claudy.
func fromPage(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("X-Claudy") != "1" {
		http.Error(w, "en-tête X-Claudy manquant", http.StatusForbidden)
		return false
	}
	return true
}

// events envoie le flux en Server-Sent Events.
var bootID = time.Now().UnixNano()

func (h *Hub) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "flux non pris en charge", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	c := make(chan string, 64)
	h.mu.Lock()
	h.clients[c] = struct{}{}
	initial := []string{h.lastPose, h.lastNote}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
	}()

	// Identifiant de ce lancement du programme : la page se recharge d'elle-même
	// quand il change, pour ne jamais garder une ancienne version après un redémarrage.
	fmt.Fprintf(w, "event: boot\ndata: %d\n\n", bootID)
	for _, l := range initial {
		if l != "" {
			fmt.Fprintf(w, "data: %s\n\n", l)
		}
	}
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case l := <-c:
			fmt.Fprintf(w, "data: %s\n\n", l)
			fl.Flush()
		}
	}
}
