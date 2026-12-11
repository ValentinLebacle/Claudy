package core

import (
	"log"
	"sync"
)

// PCState déduit l'humeur de Claudy de l'état du PC (ADR-020, ADR-029) :
// en veille → sleep ; verrouillé → watch ; sinon → normal.
type PCState struct {
	Device Sender
	Router *Router

	mu      sync.Mutex
	locked  bool
	asleep  bool
	forced  string // humeur imposée depuis le simulateur (tests), "" = automatique
	current string
}

// Mood renvoie l'humeur voulue.
func (s *PCState) mood() string {
	switch {
	case s.forced != "":
		return s.forced
	case s.asleep:
		return "sleep"
	case s.locked:
		return "watch"
	}
	return "normal"
}

// SetLocked enregistre le verrouillage ou déverrouillage de la session.
func (s *PCState) SetLocked(v bool) {
	s.mu.Lock()
	s.locked = v
	s.apply(false)
	s.mu.Unlock()
	if v {
		s.Router.Broadcast("system.session.locked")
	} else {
		s.Router.Broadcast("system.session.unlocked")
	}
}

// SetAsleep enregistre la mise en veille ou la sortie de veille.
func (s *PCState) SetAsleep(v bool) {
	s.mu.Lock()
	s.asleep = v
	s.apply(false)
	s.mu.Unlock()
	if v {
		s.Router.Broadcast("system.power.sleep")
	} else {
		s.Router.Broadcast("system.power.wake")
	}
}

// Force impose une humeur pour tester ("" pour revenir à l'automatique).
func (s *PCState) Force(m string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forced = m
	s.apply(false)
}

// Resend renvoie l'humeur à la carte (après une reconnexion).
func (s *PCState) Resend() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apply(true)
}

// apply : appelé avec s.mu verrouillé.
func (s *PCState) apply(always bool) {
	m := s.mood()
	if m == s.current && !always {
		return
	}
	if err := s.Device.Send("MOOD " + m); err != nil {
		log.Printf("humeur %s non transmise : %v", m, err)
		s.current = "" // renvoyée à la reconnexion
		return
	}
	if m != s.current {
		log.Printf("humeur : %s", m)
	}
	s.current = m
}
