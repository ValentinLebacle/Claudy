package main

import "time"

// Clins d'œil reconnus.
const (
	winkFeur   = "FEUR"
	winkBoring = "BOOOORING"
	win67      = "67"
)

// detector reconnaît les déclencheurs à partir des touches, une par une.
// Confidentialité (ADR-036) : il ne garde que les 4 dernières touches et deux heures.
type detector struct {
	gap, long, cooldown time.Duration

	last4      [4]byte   // 'a'..'z', '0'..'9' ou ' ' (séparateur)
	lastKey    time.Time // heure de la dernière touche
	burstStart time.Time // début de la frappe continue
	lastWink   time.Time
}

// key ajoute une touche et renvoie le clin d'œil reconnu, ou "".
func (d *detector) key(c byte, now time.Time) string {
	copy(d.last4[:], d.last4[1:])
	d.last4[3] = c
	if d.lastKey.IsZero() || now.Sub(d.lastKey) > d.gap {
		d.burstStart = now
	}
	d.lastKey = now
	switch {
	case string(d.last4[:]) == "quoi":
		return winkFeur
	case d.last4[2] == '6' && d.last4[3] == '7': // à chaque 6 puis 7, même dans « 1967 »
		return win67
	case now.Sub(d.burstStart) >= d.long:
		d.burstStart = now // le compteur repart de zéro
		return winkBoring
	}
	return ""
}

// forget efface tout (touche dans un champ de mot de passe).
func (d *detector) forget() {
	d.last4 = [4]byte{}
	d.lastKey = time.Time{}
	d.burstStart = time.Time{}
}

// allow dit si un clin d'œil peut partir maintenant (délai minimum entre deux).
// Le « 67 » part à chaque fois et ne compte pas dans le délai.
func (d *detector) allow(w string, now time.Time) bool {
	if w == win67 {
		return true
	}
	if !d.lastWink.IsZero() && now.Sub(d.lastWink) < d.cooldown {
		return false
	}
	d.lastWink = now
	return true
}

