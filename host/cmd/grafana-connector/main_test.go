package main

import (
	"encoding/json"
	"os"
	"testing"
)

// Charge d'exemple de la documentation Grafana (webhook), réduite.
const firing = `{"status":"firing","alerts":[
 {"status":"firing","labels":{"alertname":"Disque plein","severity":"critical","host":"nas"},
  "annotations":{"summary":"/data à 97 %"},"fingerprint":"c6eadffa33fcdf37",
  "generatorURL":"https://g.example/alerting/1/edit","dashboardURL":"https://g.example/d/abc","panelURL":""},
 {"status":"firing","labels":{"alertname":"CPU","severity":"warning"},"fingerprint":"bc97ff14869b13e3",
  "generatorURL":"https://g.example/alerting/2/edit"}]}`

const resolved = `{"status":"resolved","alerts":[
 {"status":"resolved","labels":{"alertname":"Disque plein","severity":"critical","host":"nas"},
  "fingerprint":"c6eadffa33fcdf37"}]}`

func TestFiringResolved(t *testing.T) {
	raw, err := os.ReadFile("../../../connectors/grafana/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c, err := parseConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	s := &state{links: map[string]string{}}
	var p payload
	if err := json.Unmarshal([]byte(firing), &p); err != nil {
		t.Fatal(err)
	}
	got := s.handle(c, p)
	if len(got) != 1 { // l'alerte warning ne correspond à aucune règle
		t.Fatalf("firing : %d messages, attendu 1 : %+v", len(got), got)
	}
	m := got[0]
	if m.Type != "notify" || m.Key != "c6eadffa33fcdf37" || m.Anim != "alert" || *m.Priority != 60 ||
		m.Text != "Disque plein|/data à 97 %" || !m.Action {
		t.Fatalf("notify inattendu : %+v", m)
	}
	if l := s.link(m.Key); l != "https://g.example/d/abc" {
		t.Fatalf("lien %q, attendu dashboardURL", l)
	}

	if err := json.Unmarshal([]byte(resolved), &p); err != nil {
		t.Fatal(err)
	}
	got = s.handle(c, p)
	if len(got) != 1 || got[0].Type != "clear" || got[0].Key != "c6eadffa33fcdf37" {
		t.Fatalf("resolved : %+v", got)
	}
	if got = s.handle(c, p); len(got) != 0 { // déjà retirée
		t.Fatalf("second resolved : %+v", got)
	}
}

func TestLinkTemplate(t *testing.T) {
	c, err := parseConfig([]byte("rules:\n  - match: {team: \"a|b\"}\n    link: \"https://g.example/d/x?var-host={host}\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	a := alert{Labels: map[string]string{"team": "b", "host": "a b&c"}}
	r := c.rule(a)
	if r == nil {
		t.Fatal("règle attendue")
	}
	if l := linkFor(r, a); l != "https://g.example/d/x?var-host=a+b%26c" {
		t.Fatalf("lien %q", l)
	}
	if c.rule(alert{Labels: map[string]string{"team": "ab"}}) != nil {
		t.Fatal("expression non ancrée")
	}
}
