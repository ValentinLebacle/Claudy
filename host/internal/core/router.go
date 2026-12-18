// Package core relie les connecteurs et la carte (ADR-026) :
// notifications → NOTE/CLEAR, appui sur le bouton → action au seul connecteur concerné.
package core

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"claudy/host/internal/plugin"
	"claudy/host/internal/proto"
)

// Anims associe les noms d'animations aux identifiants du firmware (firmware/src/anims.h).
// À générer depuis schema/registry.yaml (ADR-027) ; écrit à la main en attendant.
var Anims = map[string]int{
	"ack":        1,
	"surprise":   2,
	"alert":      3,
	"joy":        4,
	"pilot":      5,  // avion dans la zone : avion qui traverse + casquette d'aviateur (ADR-030)
	"incognito":  6,  // fenêtre de navigation privée : chapeau, lunettes, moustache (ADR-033)
	"overdrive":  12, // PC à fond : Claudy tremble, flammes sur la tête (ADR-041)
	"marquee":    13, // bandeau plein écran, le texte défile en grosses lettres (ADR-043)
	"music":      14, // musique en cours : Claudy devient un disque qui tourne (ADR-044)
	"headphones": 15, // musique qui continue : Claudy garde un casque audio (ADR-044)
	"think":      16, // une session Claude Code travaille : Claudy réfléchit (ADR-045)
	"waiting":    17, // une session Claude Code attend une réponse : un « ! » surgit (ADR-045)
	"sixseven":   8,  // mode Gen Z : « 67 » tapé ou batterie à 67 %, le geste des deux mains (ADR-036)
}

const (
	defaultPrio = 30
	defaultTTL  = 20
	refMargin   = 10 * time.Second // la référence reste connue 10 s après la fin du ttl
)

// Sender envoie une commande à la carte.
type Sender interface {
	Send(payload string) error
}

type note struct {
	plugin  *plugin.Plugin
	key     string
	prio    int
	anim    int
	act     bool
	text    string
	expires time.Time // fin d'affichage
}

// Router tient la table des notifications en cours.
type Router struct {
	Device  Sender
	Plugins []*plugin.Plugin

	mu      sync.Mutex
	nextRef uint16
	byRef   map[uint16]*note
	byKey   map[string]uint16 // "<id connecteur>\x00<clé>" → référence
}

// New crée un Router.
func New(dev Sender, plugins []*plugin.Plugin) *Router {
	return &Router{Device: dev, Plugins: plugins, byRef: map[uint16]*note{}, byKey: map[string]uint16{}}
}

func keyOf(p *plugin.Plugin, key string) string { return p.ID + "\x00" + key }

// HandlePlugin traite un message venant d'un connecteur.
func (r *Router) HandlePlugin(in plugin.Incoming) {
	p, m := in.Plugin, in.Msg
	switch m.Type {
	case "hello":
		log.Printf("[%s] prêt (version %s)", p.ID, m.Version)
	case "notify":
		r.notify(p, m)
	case "clear":
		r.clear(p, m.Key)
	case "event":
		if !p.Declares(m.Name) {
			log.Printf("[%s] événement non déclaré ignoré : %s", p.ID, m.Name)
			return
		}
		r.broadcast(m.Name, p)
	default:
		log.Printf("[%s] type de message inconnu ignoré : %q", p.ID, m.Type)
	}
}

func (r *Router) notify(p *plugin.Plugin, m plugin.Message) {
	if m.Key == "" {
		log.Printf("[%s] notify sans clé ignorée", p.ID)
		return
	}
	prio := defaultPrio
	if m.Priority != nil {
		prio = clamp(*m.Priority, 0, 99)
	}
	ttl := defaultTTL
	if m.TTL > 0 {
		ttl = clamp(m.TTL, 1, 600)
	}
	anim := 0
	if m.Anim != "" {
		id, ok := Anims[m.Anim]
		if !ok {
			log.Printf("[%s] animation inconnue %q : texte seul", p.ID, m.Anim)
		}
		anim = id
	}

	r.mu.Lock()
	r.gc()
	// Même clé déjà affichée : `update` la modifie sur place (même référence : la carte
	// change le texte et la durée sans rejouer l'animation, ADR-044) ; sinon on retire
	// l'ancienne et la nouvelle rejoue son animation.
	var ref uint16
	if old, ok := r.byKey[keyOf(p, m.Key)]; ok {
		if m.Update {
			ref = old
		} else {
			delete(r.byRef, old)
			delete(r.byKey, keyOf(p, m.Key))
			r.send(fmt.Sprintf("CLEAR ref=%d", old))
		}
	}
	if ref == 0 {
		ref = r.allocRef()
	}
	n := &note{plugin: p, key: m.Key, prio: prio, anim: anim, act: m.Action,
		text: proto.CleanText(m.Text), expires: time.Now().Add(time.Duration(ttl) * time.Second)}
	r.byRef[ref] = n
	r.byKey[keyOf(p, m.Key)] = ref
	r.send(noteLine(ref, n, ttl))
	r.mu.Unlock()
}

func (r *Router) clear(p *plugin.Plugin, key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ref, ok := r.byKey[keyOf(p, key)]
	if !ok {
		return
	}
	delete(r.byRef, ref)
	delete(r.byKey, keyOf(p, key))
	r.send(fmt.Sprintf("CLEAR ref=%d", ref))
}

// HandleDevice traite une ligne venant de la carte.
func (r *Router) HandleDevice(payload string) {
	if !strings.HasPrefix(payload, "INPUT ") {
		if strings.HasPrefix(payload, "ERR") || payload == "OK FACTORY" {
			log.Printf("carte : %s", payload)
		}
		return
	}
	ref := 0
	for _, f := range strings.Fields(payload)[1:] {
		if v, ok := strings.CutPrefix(f, "ref="); ok {
			ref, _ = strconv.Atoi(v)
		}
	}
	r.mu.Lock()
	n, ok := r.byRef[uint16(ref)]
	if ok {
		delete(r.byRef, uint16(ref))
		delete(r.byKey, keyOf(n.plugin, n.key))
	}
	r.mu.Unlock()

	if ref != 0 && ok {
		log.Printf("bouton : action pour [%s] clé %q", n.plugin.ID, n.key)
		if err := n.plugin.Send(plugin.Message{Type: "action", Key: n.key}); err != nil {
			log.Printf("[%s] action non transmise : %v", n.plugin.ID, err)
		}
		return
	}
	log.Printf("bouton : aucune notification actionnable, événement device.button.press")
	r.broadcast("device.button.press", nil)
}

// Broadcast envoie un événement du cœur (état du PC…) aux connecteurs qui l'écoutent.
func (r *Router) Broadcast(name string) { r.broadcast(name, nil) }

// broadcast envoie un événement aux connecteurs qui l'écoutent (sauf l'émetteur).
func (r *Router) broadcast(name string, from *plugin.Plugin) {
	msg := plugin.Message{Type: "event", Name: name, TS: time.Now().UnixMilli(), Data: map[string]any{}}
	for _, p := range r.Plugins {
		if p != from && p.ListensTo(name) {
			if err := p.Send(msg); err != nil {
				log.Printf("[%s] événement non transmis : %v", p.ID, err)
			}
		}
	}
}

// Resend renvoie les notifications encore valides, après une reconnexion de la carte.
func (r *Router) Resend() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gc()
	now := time.Now()
	for ref, n := range r.byRef {
		left := int(n.expires.Sub(now).Seconds())
		if left >= 1 {
			r.send(noteLine(ref, n, left))
		}
	}
}

func noteLine(ref uint16, n *note, ttl int) string {
	act := 0
	if n.act {
		act = 1
	}
	return fmt.Sprintf("NOTE ref=%d prio=%d ttl=%d anim=%d act=%d text=%s", ref, n.prio, ttl, n.anim, act, n.text)
}

// send : appelé avec r.mu verrouillé.
func (r *Router) send(line string) {
	if err := r.Device.Send(line); err != nil {
		log.Printf("envoi à la carte impossible (%v) : %s", err, line)
	}
}

// allocRef : appelé avec r.mu verrouillé. Références de 1 à 65534 : jamais 0, et
// 65535 est réservée à la note locale de la carte (PROTOCOL.md §4.2, ADR-042).
func (r *Router) allocRef() uint16 {
	for {
		r.nextRef++
		if r.nextRef == 0 || r.nextRef == 65535 {
			r.nextRef = 1
		}
		if _, used := r.byRef[r.nextRef]; !used {
			return r.nextRef
		}
	}
}

// gc oublie les références expirées depuis plus de refMargin. Appelé avec r.mu verrouillé.
func (r *Router) gc() {
	now := time.Now()
	for ref, n := range r.byRef {
		if now.After(n.expires.Add(refMargin)) {
			delete(r.byRef, ref)
			delete(r.byKey, keyOf(n.plugin, n.key))
		}
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
