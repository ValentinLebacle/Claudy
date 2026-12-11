package main

import (
	"math"
	"testing"
	"time"
)

// Logique de seuil sans matériel : charge soutenue, délai entre deux réactions,
// réarmement, retrait quand la charge redescend, profil appris.
func TestDetector(t *testing.T) {
	c, _ := loadConfig("absent.yaml") // valeurs par défaut
	d := newDetector(c)
	t0 := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	now := t0
	d.resume(now)
	// cpu, gpu (absent), ram : le profil est vide, donc seuil = plafond (CPU 95 %).
	run := func(cpu float64, dur time.Duration) []action {
		var acts []action
		for end := now.Add(dur); now.Before(end); now = now.Add(2 * time.Second) {
			acts = append(acts, d.step(now, []float64{cpu, math.NaN(), 40})...)
		}
		return acts
	}

	if a := run(99, 2*time.Minute+10*time.Second); len(a) != 0 { // grâce de 2 min, puis…
		if len(a) != 1 || !a[0].notify || a[0].text != "CPU 99 %" || now.Sub(t0) < 2*time.Minute {
			t.Fatalf("une seule réaction attendue après la grâce, eu %v", a)
		}
	} else {
		t.Fatal("aucune réaction à 99 % soutenu")
	}
	if a := run(50, 10*time.Second); len(a) != 1 || a[0].notify {
		t.Fatalf("retrait attendu quand la charge redescend, eu %v", a)
	}
	if a := run(99, 5*time.Minute); len(a) != 0 { // réarmé, mais moins de 15 min
		t.Fatalf("réaction pendant le délai minimum : %v", a)
	}
	run(50, 10*time.Minute) // le délai de 15 min est passé
	if a := run(99, 18*time.Second); len(a) != 0 {
		t.Fatalf("réaction avant 20 s de charge soutenue : %v", a)
	}
	if a := run(90, 4*time.Second); len(a) != 0 { // sous le seuil : le compteur repart
		t.Fatalf("réaction sous le seuil : %v", a)
	}
	if a := run(99, 18*time.Second); len(a) != 0 {
		t.Fatalf("la durée soutenue aurait dû repartir de zéro : %v", a)
	}
	if a := run(99, 4*time.Second); len(a) != 1 || !a[0].notify {
		t.Fatalf("réaction attendue après 20 s soutenues, eu %v", a)
	}
	if a := run(99, 30*time.Minute); len(a) != 0 { // jamais repassé sous la sortie
		t.Fatalf("pas de nouvelle réaction sans redescendre : %v", a)
	}
}

// Plusieurs stats à fond : elles s'ajoutent une par une à la note affichée, sans
// attendre le délai entre deux épisodes ; la note part quand toutes sont redescendues.
func TestStacking(t *testing.T) {
	c, _ := loadConfig("absent.yaml")
	d := newDetector(c)
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	d.resume(now)
	run := func(cpu, gpu, ram float64, dur time.Duration) []action {
		var acts []action
		for end := now.Add(dur); now.Before(end); now = now.Add(2 * time.Second) {
			acts = append(acts, d.step(now, []float64{cpu, gpu, ram})...)
		}
		return acts
	}
	run(10, 10, 40, 3*time.Minute) // fin de la grâce
	if a := run(99, 10, 40, 22*time.Second); len(a) != 1 || a[0].text != "CPU 99 %" {
		t.Fatalf("CPU seul attendu, eu %v", a)
	}
	if a := run(99, 98, 40, 22*time.Second); len(a) != 1 || a[0].text != "CPU 99 %|GPU 98 %" {
		t.Fatalf("GPU ajouté attendu, eu %v", a)
	}
	if a := run(50, 98, 40, 10*time.Second); len(a) != 0 { // le CPU redescend, le GPU tient
		t.Fatalf("rien à changer tant qu'une stat tient, eu %v", a)
	}
	if a := run(99, 98, 93, 22*time.Second); len(a) != 1 || a[0].text != "CPU 99% GPU 98%|RAM 93 %" {
		t.Fatalf("RAM ajoutée (et CPU pas en double) attendue, eu %v", a)
	}
	if a := run(50, 50, 50, 4*time.Second); len(a) != 1 || a[0].notify {
		t.Fatalf("retrait attendu quand tout redescend, eu %v", a)
	}
	if a := run(99, 99, 99, time.Minute); len(a) != 0 { // nouvel épisode : délai de 15 min
		t.Fatalf("nouvel épisode trop tôt : %v", a)
	}
}

func TestProfile(t *testing.T) {
	l := limits{60, 95}
	var p profile
	if e := p.entry(l); e != 95 {
		t.Fatalf("profil vide : seuil %v, attendu le plafond", e)
	}
	for range 12 * 60 { // 12 h vers 30 %, quelques pics à 85 %
		p.add(30, time.Minute)
	}
	for range 3 {
		p.add(85, time.Minute)
	}
	if e := p.entry(l); e <= 60 || e >= 95 {
		t.Fatalf("après 12 h, seuil à mi-chemin attendu, eu %v", e)
	}
	for range 24 * 60 {
		p.add(30, time.Minute)
	}
	if e := p.entry(l); e != 60 {
		t.Fatalf("PC calme depuis 36 h : seuil au plancher attendu, eu %v", e)
	}
}
