// Package device gère la liaison USB série avec la carte Claudy :
// détection, poignée de main, battement de cœur et reconnexion (PROTOCOL.md §4.1, §4.4, §5).
package device

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"

	"claudy/host/internal/proto"
)

// VID USB d'Espressif (ESP32-C3 en USB natif).
const espressifVID = "303A"

// Device représente la carte. Port vide = détection automatique.
type Device struct {
	Port string
	// Lines reçoit les lignes vérifiées venant de la carte (hors pong).
	Lines chan string
	// OnConnect est appelé après une poignée de main réussie.
	OnConnect func()
	// Silent fait taire le PC sans couper le port (simulateur, ADR-039) :
	// plus de PING ni de commande, la carte doit se croire seule au bout de 15 s.
	Silent atomic.Bool

	mu   sync.Mutex
	port serial.Port
}

// New crée un Device.
func New(port string) *Device {
	return &Device{Port: port, Lines: make(chan string, 32)}
}

// Find cherche le port de la carte par son VID USB.
func Find() (string, error) {
	list, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return "", err
	}
	for _, p := range list {
		if p.IsUSB && strings.EqualFold(p.VID, espressifVID) {
			return p.Name, nil
		}
	}
	return "", errors.New("carte Claudy introuvable (aucun port USB Espressif)")
}

// Send envoie une commande. Échoue si la carte n'est pas connectée.
func (d *Device) Send(payload string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.port == nil {
		return errors.New("carte non connectée")
	}
	if d.Silent.Load() {
		return errors.New("PC absent (simulateur)")
	}
	_, err := d.port.Write(proto.Frame(payload))
	return err
}

// Run maintient la liaison jusqu'à l'arrêt du contexte, avec reconnexion
// (2 s, 4 s, 8 s… plafonné à 30 s).
func (d *Device) Run(ctx context.Context) {
	backoff := 2 * time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := d.session(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(start) > 30*time.Second {
			backoff = 2 * time.Second
		}
		log.Printf("liaison : %v ; nouvelle tentative dans %s", err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}
	}
}

func (d *Device) session(ctx context.Context) error {
	name := d.Port
	if name == "" {
		n, err := Find()
		if err != nil {
			return err
		}
		name = n
	}
	// DTR et RTS au repos : sur l'ESP32-C3 en USB natif, certaines combinaisons
	// de ces lignes redémarrent la carte. Claudy ne doit pas redémarrer à chaque connexion.
	p, err := serial.Open(name, &serial.Mode{
		BaudRate:          115200,
		InitialStatusBits: &serial.ModemOutputBits{DTR: false, RTS: false},
	})
	if err != nil {
		return fmt.Errorf("ouverture de %s : %w", name, err)
	}
	d.mu.Lock()
	d.port = p
	d.mu.Unlock()

	done := make(chan struct{})
	defer func() {
		close(done)
		d.mu.Lock()
		d.port.Close()
		d.port = nil
		d.mu.Unlock()
	}()

	lines := make(chan string, 32)
	errc := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(p)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-done:
				return
			}
		}
		err := sc.Err()
		if err == nil {
			err = io.EOF
		}
		errc <- err
	}()

	// Poignée de main
	if err := d.Send("HELLO proto=1"); err != nil {
		return err
	}
	deadline := time.After(2 * time.Second)
	for handshake := false; !handshake; {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errc:
			return err
		case <-deadline:
			return errors.New("pas de réponse à HELLO")
		case l := <-lines:
			payload, err := proto.Parse(l)
			if err != nil {
				continue
			}
			switch {
			case strings.HasPrefix(payload, "HELLO fw="):
				log.Printf("carte connectée sur %s : %s", name, payload)
				handshake = true
			case strings.HasPrefix(payload, "ERR PROTO"):
				return fmt.Errorf("version de protocole refusée : %s", payload)
			}
		}
	}
	if d.OnConnect != nil {
		d.OnConnect()
	}

	ping := time.NewTicker(5 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errc:
			return err
		case <-ping.C:
			if d.Silent.Load() {
				continue
			}
			if err := d.Send("PING"); err != nil {
				return err
			}
		case l := <-lines:
			payload, err := proto.Parse(l)
			if err != nil {
				log.Printf("ligne ignorée : %v", err)
				continue
			}
			if strings.HasPrefix(payload, "STATUS pong") {
				continue
			}
			d.Lines <- payload
		}
	}
}
