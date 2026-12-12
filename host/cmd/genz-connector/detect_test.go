package main

import (
	"testing"
	"time"
)

func typeText(d *detector, s string, t time.Time, step time.Duration) (string, time.Time) {
	got := ""
	for i := 0; i < len(s); i++ {
		t = t.Add(step)
		if w := d.key(s[i], t); w != "" {
			got = w
		}
	}
	return got, t
}

func TestDetector(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	newD := func() *detector {
		return &detector{gap: 2 * time.Second, long: 45 * time.Second, cooldown: 2 * time.Minute}
	}

	for _, c := range []struct{ in, want string }{
		{"quoi", winkFeur},
		{"pourquoi", winkFeur},
		{"qu oi", ""},
		{"67", win67},
		{"a 67", win67},
		{"1967", win67},
		{"6 7", ""},
		{"bonjour", ""},
	} {
		if got, _ := typeText(newD(), c.in, t0, 100*time.Millisecond); got != c.want {
			t.Errorf("%q : %q, attendu %q", c.in, got, c.want)
		}
	}

	// Frappe longue : 50 s de frappe continue (une touche toutes les 200 ms).
	d := newD()
	long := make([]byte, 250)
	for i := range long {
		long[i] = 'a'
	}
	if got, _ := typeText(d, string(long), t0, 200*time.Millisecond); got != winkBoring {
		t.Errorf("frappe longue : %q", got)
	}
	// Même durée, mais une pause de 3 s au milieu : rien.
	d = newD()
	_, end := typeText(d, string(long[:125]), t0, 200*time.Millisecond)
	if got, _ := typeText(d, string(long[:125]), end.Add(3*time.Second), 200*time.Millisecond); got != "" {
		t.Errorf("frappe coupée : %q", got)
	}

	// Champ de mot de passe : « qu », oubli, « oi » ne fait rien.
	d = newD()
	typeText(d, "qu", t0, time.Millisecond)
	d.forget()
	if got, _ := typeText(d, "oi", t0, time.Millisecond); got != "" {
		t.Errorf("après forget : %q", got)
	}

	// Délai minimum entre deux clins d'œil.
	d = newD()
	if !d.allow(winkFeur, t0) || d.allow(winkFeur, t0.Add(time.Minute)) || !d.allow(winkFeur, t0.Add(3*time.Minute)) ||
		!d.allow(win67, t0.Add(3*time.Minute+time.Second)) {
		t.Error("délai minimum non respecté")
	}
}
