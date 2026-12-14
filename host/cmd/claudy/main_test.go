package main

import "testing"

func TestCleanName(t *testing.T) {
	ok := map[string]string{"Félix": "Felix", " Zoé ": "Zoe", "Jean Pierre": "Jean-Pierre", "R2-D2": "R2-D2", "Chloé-Anaïs": "Chloe-Anais"}
	for in, want := range ok {
		if got, err := cleanName(in); err != nil || got != want {
			t.Errorf("cleanName(%q) = %q, %v ; attendu %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "  ", "Bob|x", "Ab=c", "Treizecaracts", "李"} {
		if got, err := cleanName(in); err == nil {
			t.Errorf("cleanName(%q) = %q, erreur attendue", in, got)
		}
	}
}
