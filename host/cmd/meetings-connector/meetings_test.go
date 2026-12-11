package main

import (
	"testing"
	"time"
)

func TestTeamsLink(t *testing.T) {
	join := "https://teams.microsoft.com/l/meetup-join/19%3ameeting_abc%40thread.v2/0?context=%7b%22Tid%22%3a%221%22%7d"
	cases := []struct{ loc, body, want string }{
		{"Réunion Microsoft Teams", "Rejoindre : <" + join + ">\r\nID : 123", join},
		{"", "Cliquez ici\n" + "https://teams.microsoft.com/meet/3456789?p=XyZ fin", "https://teams.microsoft.com/meet/3456789?p=XyZ"},
		{"https://teams.live.com/meet/9311?p=ab", "", "https://teams.live.com/meet/9311?p=ab"},
		{"", "<https://eur01.safelinks.protection.outlook.com/?url=https%3A%2F%2Fteams.microsoft.com%2Fl%2Fmeetup-join%2F19%253ameeting_x&data=05>", "https://teams.microsoft.com/l/meetup-join/19%3ameeting_x"},
		{"Salle B", "https://evil.example/teams.microsoft.com/l/meetup-join/x", ""},
		{"Salle B", "Pas de lien", ""},
	}
	for _, c := range cases {
		if got := teamsLink(c.loc, c.body); got != c.want {
			t.Errorf("teamsLink(%q, %q) = %q, attendu %q", c.loc, c.body, got, c.want)
		}
	}
}

func TestDue(t *testing.T) {
	start := time.Date(2026, 12, 11, 14, 30, 0, 0, time.Local)
	lead, grace := 5*time.Minute, 2*time.Minute
	cases := []struct {
		before time.Duration // now = start - before
		want   bool
	}{
		{5*time.Minute + time.Second, false}, {5 * time.Minute, true}, {time.Minute, true},
		{0, true}, {-2*time.Minute + time.Second, true}, {-2 * time.Minute, false},
	}
	for _, c := range cases {
		if got := due(start.Add(-c.before), start, lead, grace); got != c.want {
			t.Errorf("due %s avant le début = %v, attendu %v", c.before, got, c.want)
		}
	}
	if ttl := noteTTL(start.Add(-lead), start, grace); ttl != 420 {
		t.Errorf("noteTTL = %d, attendu 420", ttl)
	}
	if got := noteText(event{Start: start, Subject: "Point | hebdo"}, "x", true); got != "Teams 14:30|Point hebdo" {
		t.Errorf("noteText = %q", got)
	}
}
