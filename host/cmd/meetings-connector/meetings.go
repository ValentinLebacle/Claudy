package main

import (
	"fmt"
	"hash/fnv"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// event : un rendez-vous lu dans le calendrier. Le corps ne sert qu'à trouver le
// lien Teams : il n'est ni gardé ni journalisé.
type event struct {
	ID       string    `json:"id"` // EntryID Outlook (hexadécimal)
	Start    time.Time `json:"start"`
	Subject  string    `json:"subject"`
	Location string    `json:"location"`
	Body     string    `json:"body"`
	AllDay   bool      `json:"allday"`
	Busy     int       `json:"busy"`   // OlBusyStatus : 0 = disponible
	Status   int       `json:"status"` // OlMeetingStatus : 5 et 7 = annulé
}

// skip : événements qui ne sont pas une réunion à laquelle se rendre (ADR-037).
func (e event) skip() bool {
	return e.AllDay || e.Busy == 0 || e.Status == 5 || e.Status == 7
}

// key distingue les occurrences d'une série sans envoyer l'identifiant Outlook.
func (e event) key() string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%d", e.ID, e.Start.Unix())
	return fmt.Sprintf("%016x", h.Sum64())
}

var teamsRe = regexp.MustCompile(`https://teams\.(?:microsoft|live)\.com/(?:l/meetup-join|meet)/[^\s"'<>]+`)

// teamsLink cherche le lien de la réunion Teams dans l'emplacement puis le corps.
// Les liens réécrits par Safe Links (url=https%3A%2F%2Fteams…) sont décodés.
func teamsLink(texts ...string) string {
	for _, t := range texts {
		if m := teamsRe.FindString(t); m != "" {
			return m
		}
		if strings.Contains(t, "%3A%2F%2Fteams") {
			for _, f := range strings.FieldsFunc(t, func(r rune) bool { return strings.ContainsRune(" \t\r\n\"'<>", r) }) {
				u, err := url.Parse(f)
				if err != nil {
					continue
				}
				if m := teamsRe.FindString(u.Query().Get("url")); m != "" {
					return m
				}
			}
		}
	}
	return ""
}

// due : faut-il prévenir maintenant ? De `lead` avant le début jusqu'à `grace`
// après (événement découvert en retard, PC déverrouillé au dernier moment).
func due(now, start time.Time, lead, grace time.Duration) bool {
	return !now.Before(start.Add(-lead)) && now.Before(start.Add(grace))
}

// noteTTL : la note reste jusqu'à `grace` après le début, 10 min au plus (NOTE).
func noteTTL(now, start time.Time, grace time.Duration) int {
	s := int(start.Add(grace).Sub(now).Seconds())
	return min(max(s, 1), 600)
}

// noteText : « Teams 14:30|titre » ; le cœur retire les accents et coupe à 40.
func noteText(e event, link string, showSubject bool) string {
	kind := "RDV"
	if link != "" {
		kind = "Teams"
	}
	t := kind + " " + e.Start.Local().Format("15:04")
	if s := strings.Join(strings.Fields(strings.ReplaceAll(e.Subject, "|", " ")), " "); showSubject && s != "" {
		t += "|" + s
	}
	return t
}
