// Cœur Windows de Claudy : relie les connecteurs et la carte (docs/ARCHITECTURE.md §4).
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	"claudy/host/internal/core"
	"claudy/host/internal/device"
	"claudy/host/internal/plugin"
	"claudy/host/internal/sim"
	"claudy/host/internal/syswatch"
)

// sendFactory met Claudy en mode « sortie d'usine », ou l'annule (ADR-035).
func sendFactory(dev *device.Device, on bool) {
	cmd := "FACTORY"
	if !on {
		cmd = "FACTORY off"
	}
	if err := dev.Send(cmd); err != nil {
		log.Printf("%s non transmis : %v", cmd, err)
	}
}

func main() {
	port := flag.String("port", "", "port série de la carte (vide = détection automatique)")
	dir := flag.String("connectors", "connectors", "dossier des connecteurs")
	simAddr := flag.String("sim", "127.0.0.1:8765", "adresse locale du simulateur d'écran (vide = désactivé)")
	duration := flag.Duration("duration", 0, "arrêt automatique après cette durée (tests), 0 = jamais")
	flag.Parse()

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
				sendFactory(dev, true)
			}
		})
		log.Printf("surveillance de l'état du PC indisponible : %v", err)
	}()

	screen := sim.New()
	screen.OnMood = pc.Force
	screen.OnFactory = func(on bool) { sendFactory(dev, on) }
	if *simAddr != "" {
		go func() {
			if err := screen.Serve(*simAddr); err != nil {
				log.Printf("simulateur d'écran indisponible : %v", err)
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
