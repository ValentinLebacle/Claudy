// Cœur Windows de Claudy : relie les connecteurs et la carte (docs/ARCHITECTURE.md §4).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"time"

	"claudy/host/internal/core"
	"claudy/host/internal/device"
	"claudy/host/internal/plugin"
	"claudy/host/internal/sim"
	"claudy/host/internal/syswatch"
)

// sendFactory met Claudy en mode « sortie d'usine », avec le prénom facultatif
// de la personne qui le reçoit,
// ou l'annule (ADR-035, ADR-042).
func sendFactory(dev *device.Device, on bool, name string) error {
	cmd := "FACTORY"
	if !on {
		cmd = "FACTORY off"
	} else if name != "" {
		n, err := cleanName(name)
		if err != nil {
			return err
		}
		cmd += " owner=" + n
	}
	if err := dev.Send(cmd); err != nil {
		log.Printf("%s non transmis : %v", cmd, err)
	}
	return nil
}

// asking : une seule fenêtre de saisie à la fois (le raccourci peut être répété).
var asking atomic.Bool

// askFactory demande le prénom puis met Claudy en boîte ; un prénom refusé rouvre la
// fenêtre avec l'explication, Annuler ne change rien.
func askFactory(dev *device.Device, def string) {
	if !asking.CompareAndSwap(false, true) {
		return
	}
	defer asking.Store(false)
	msg := ""
	for {
		n, ok := askOwner(def, msg)
		if !ok {
			log.Printf("sortie d'usine annulée")
			return
		}
		if err := sendFactory(dev, true, n); err != nil {
			def, msg = n, err.Error()
			continue
		}
		if n == "" {
			log.Printf("sortie d'usine, sans prénom")
		} else {
			log.Printf("sortie d'usine, avec un prénom")
		}
		return
	}
}

var accents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "á", "a", "ã", "a", "å", "a", "ç", "c",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "í", "i", "ì", "i",
	"ô", "o", "ö", "o", "ó", "o", "ò", "o", "õ", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u",
	"ÿ", "y", "ñ", "n", "À", "A", "Â", "A", "Ä", "A", "Á", "A", "Ç", "C",
	"É", "E", "È", "E", "Ê", "E", "Ë", "E", "Î", "I", "Ï", "I", "Í", "I",
	"Ô", "O", "Ö", "O", "Ó", "O", "Ù", "U", "Û", "U", "Ü", "U", "Ú", "U", "Ñ", "N",
	"æ", "ae", "Æ", "AE", "œ", "oe", "Œ", "OE", " ", "-",
)

// cleanName simplifie un prénom pour la carte (PROTOCOL.md §4.10) : accents retirés,
// espaces en tirets, puis 1 à 12 caractères A-Z a-z 0-9 '-'.
func cleanName(s string) (string, error) {
	n := accents.Replace(strings.TrimSpace(s))
	if n == "" || len(n) > 12 {
		return "", fmt.Errorf("prénom de 1 à 12 lettres attendu (reçu %q)", s)
	}
	for _, c := range n {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return "", fmt.Errorf("prénom %q : seulement lettres, chiffres et tirets", s)
		}
	}
	return n, nil
}

func main() {
	port := flag.String("port", "", "port série de la carte (vide = détection automatique)")
	dir := flag.String("connectors", "connectors", "dossier des connecteurs")
	simAddr := flag.String("sim", "127.0.0.1:8765", "adresse locale du simulateur d'écran (vide = désactivé)")
	duration := flag.Duration("duration", 0, "arrêt automatique après cette durée (tests), 0 = jamais")
	name := flag.String("owner", "", "prénom de la personne qui reçoit Claudy, proposé dans la fenêtre de la sortie d'usine (Ctrl+Alt+Maj+F)")
	flag.Parse()
	logToFileIfNoConsole()
	if !singleInstance() {
		log.Printf("Claudy tourne déjà : cette copie s'arrête")
		return
	}
	*dir = resolveConnectors(*dir)
	if *name != "" {
		if _, err := cleanName(*name); err != nil {
			log.Fatalf("-owner : %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *duration)
		defer cancel()
	}

	plugins, err := plugin.LoadAll(*dir)
	if err != nil {
		log.Fatalf("connecteurs : %v", err)
	}
	log.Printf("%d connecteur(s) chargé(s) depuis %s", len(plugins), *dir)

	dev := device.New(*port)
	router := core.New(dev, plugins)
	pc := &core.PCState{Device: dev, Router: router}
	dev.OnConnect = func() {
		pc.Resend()
		router.Resend()
	}

	// État du PC : verrouillage → surveillance, veille → sommeil (ADR-029).
	go func() {
		err := syswatch.Run(func(e syswatch.Event) {
			log.Printf("système : %s", e)
			switch e {
			case syswatch.Locked:
				pc.SetLocked(true)
			case syswatch.Unlocked:
				pc.SetLocked(false)
			case syswatch.Suspend:
				pc.SetAsleep(true)
			case syswatch.Resume:
				pc.SetAsleep(false)
			case syswatch.Factory:
				go askFactory(dev, *name)
			}
		})
		log.Printf("surveillance de l'état du PC indisponible : %v", err)
	}()

	screen := sim.New()
	screen.OnMood = pc.Force
	screen.OnFactory = func(on bool, name string) error { return sendFactory(dev, on, name) }
	screen.OnAbsent = func(on bool) {
		dev.Silent.Store(on)
		if !on {
			dev.OnConnect() // renvoie l'humeur et les notes tues pendant l'absence
		}
	}
	if *simAddr != "" {
		go func() {
			// Port encore pris (ancien Claudy qui s'arrête, mise à jour) : on réessaie.
			for wait := 2 * time.Second; ctx.Err() == nil; {
				err := screen.Serve(*simAddr)
				log.Printf("simulateur d'écran indisponible : %v (nouvel essai dans %s)", err, wait)
				time.Sleep(wait)
				if wait < 30*time.Second {
					wait *= 2
				}
			}
		}()
	}

	incoming := make(chan plugin.Incoming, 32)
	for _, p := range plugins {
		go p.Run(ctx, incoming)
	}
	go dev.Run(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Printf("arrêt")
			time.Sleep(200 * time.Millisecond) // laisse les connecteurs recevoir l'arrêt
			return
		case in := <-incoming:
			router.HandlePlugin(in)
		case line := <-dev.Lines:
			if strings.HasPrefix(line, "SCR ") {
				screen.Publish(line)
				continue
			}
			router.HandleDevice(line)
		}
	}
}
