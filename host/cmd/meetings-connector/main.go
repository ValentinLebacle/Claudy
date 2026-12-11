// Connecteur « rendez-vous » (ADR-037) : quelques minutes avant une réunion Teams
// ou un rendez-vous du calendrier Outlook, Claudy affiche l'heure et le titre ; un
// appui sur le bouton ouvre la réunion Teams, ou à défaut l'événement dans Outlook.
//
// Source : Outlook classique, lu en local par COM (Windows PowerShell). Aucun
// jeton ni mot de passe : Outlook est déjà connecté au compte.
//
// Confidentialité : ni titre, ni participants, ni corps, ni lien dans le journal ;
// le corps de l'invitation ne sert qu'à trouver le lien Teams.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	LeadMinutes    int  `yaml:"lead_minutes"`
	GraceMinutes   int  `yaml:"grace_minutes"`
	RefreshMinutes int  `yaml:"refresh_minutes"`
	Priority       int  `yaml:"priority"`
	ShowSubject    bool `yaml:"show_subject"`
}

func loadConfig(path string) Config {
	c := Config{LeadMinutes: 5, GraceMinutes: 2, RefreshMinutes: 2, Priority: 50, ShowSubject: true}
	if raw, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(raw, &c); err != nil {
			logf.Printf("configuration : %v (valeurs par défaut)", err)
		}
	}
	c.LeadMinutes = min(max(c.LeadMinutes, 0), 120)
	c.GraceMinutes = min(max(c.GraceMinutes, 0), 10)
	c.RefreshMinutes = max(c.RefreshMinutes, 1)
	return c
}

// ---- Protocole connecteur (JSON, une ligne par message) ----

type message struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Version  string `json:"version,omitempty"`
	Name     string `json:"name,omitempty"`
	Key      string `json:"key,omitempty"`
	Text     string `json:"text,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Priority *int   `json:"priority,omitempty"`
	Action   bool   `json:"action,omitempty"`
}

var (
	outMu sync.Mutex
	out   = json.NewEncoder(os.Stdout)
	logf  = log.New(os.Stderr, "", 0) // stdout est réservé au protocole
)

func send(m message) {
	outMu.Lock()
	defer outMu.Unlock()
	if err := out.Encode(m); err != nil {
		logf.Printf("écriture impossible : %v", err)
	}
}

// ---- Outlook (COM par Windows PowerShell) ----

// readScript : rendez-vous du calendrier par défaut qui commencent dans la fenêtre
// [$from ; $to], récurrences développées, un objet JSON par ligne.
const readScript = `
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$o = New-Object -ComObject Outlook.Application
$items = $o.Session.GetDefaultFolder(9).Items
$items.IncludeRecurrences = $true
$items.Sort('[Start]')
$f = "[Start] >= '" + $from.ToString('g') + "' AND [Start] <= '" + $to.ToString('g') + "'"
foreach ($i in $items.Restrict($f)) {
  [pscustomobject]@{
    id = $i.EntryID; start = $i.StartUTC.ToString('yyyy-MM-ddTHH:mm:ssZ')
    subject = $i.Subject; location = $i.Location; body = $i.Body
    allday = $i.AllDayEvent; busy = $i.BusyStatus; status = $i.MeetingStatus
  } | ConvertTo-Json -Compress
}
`

func powershell(script string) ([]byte, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	var stderr []byte
	outb, err := cmd.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		stderr = ee.Stderr
	}
	if err != nil {
		return nil, fmt.Errorf("%v %s", err, stderr)
	}
	return outb, nil
}

// readCalendar lit les rendez-vous qui commencent entre now-back et now+ahead.
func readCalendar(now time.Time, back, ahead time.Duration) ([]event, error) {
	script := fmt.Sprintf("$from = (Get-Date).AddMinutes(%d)\n$to = (Get-Date).AddMinutes(%d)\n",
		-int(back.Minutes())-1, int(ahead.Minutes())) + readScript
	outb, err := powershell(script)
	if err != nil {
		return nil, err
	}
	var list []event
	sc := bufio.NewScanner(bytes.NewReader(outb))
	sc.Buffer(make([]byte, 1<<20), 16<<20) // corps d'invitation parfois long
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) == nil && !e.skip() {
			list = append(list, e)
		}
	}
	return list, sc.Err()
}

var hexRe = regexp.MustCompile(`^[0-9A-Fa-f]{2,1000}$`)

// openEvent affiche l'événement dans Outlook (pour une occurrence : la série).
func openEvent(id string) error {
	if !hexRe.MatchString(id) {
		return fmt.Errorf("identifiant Outlook refusé")
	}
	_, err := powershell("(New-Object -ComObject Outlook.Application).Session.GetItemFromID('" + id + "').Display()")
	return err
}

func openURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || (u.Host != "teams.microsoft.com" && u.Host != "teams.live.com") {
		return fmt.Errorf("lien refusé (https Teams uniquement)")
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", u.String()).Start()
}

// ---- Suivi ----

type pending struct {
	id, link string
	until    time.Time // fin de la note
}

type state struct {
	mu       sync.Mutex
	events   []event
	notified map[string]pending // clé de note → de quoi agir au bouton
}

// check envoie les notes dues et retire celles dont l'événement a disparu.
func (s *state) check(c Config, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lead := time.Duration(c.LeadMinutes) * time.Minute
	grace := time.Duration(c.GraceMinutes) * time.Minute
	present := map[string]bool{}
	for _, e := range s.events {
		k := e.key()
		present[k] = true
		if _, done := s.notified[k]; done || !due(now, e.Start, lead, grace) {
			continue
		}
		link := teamsLink(e.Location, e.Body)
		prio := c.Priority
		send(message{Type: "notify", Key: k, Text: noteText(e, link, c.ShowSubject),
			TTL: noteTTL(now, e.Start, grace), Priority: &prio, Action: true})
		s.notified[k] = pending{id: e.ID, link: link, until: e.Start.Add(grace)}
		logf.Printf("rendez-vous à %s (Teams : %v) : note envoyée", e.Start.Local().Format("15:04"), link != "")
	}
	for k, p := range s.notified {
		switch {
		case now.After(p.until.Add(time.Minute)):
			delete(s.notified, k)
		case !present[k] && now.Before(p.until):
			send(message{Type: "clear", Key: k}) // déplacé ou annulé
			delete(s.notified, k)
			logf.Printf("rendez-vous déplacé ou annulé : note retirée")
		}
	}
}

func (s *state) action(key string) {
	s.mu.Lock()
	p, ok := s.notified[key]
	s.mu.Unlock()
	var err error
	switch {
	case !ok:
		err = fmt.Errorf("rendez-vous inconnu")
	case p.link != "":
		logf.Printf("bouton : ouverture de la réunion Teams")
		err = openURL(p.link)
	default:
		logf.Printf("bouton : ouverture de l'événement dans Outlook")
		err = openEvent(p.id)
	}
	if err != nil {
		logf.Printf("bouton : %v", err)
	}
}

var paused atomic.Bool

func main() {
	cfgPath := flag.String("config", "config.yaml", "fichier de configuration")
	list := flag.Int("list", 0, "test : affiche les rendez-vous des N prochaines heures (heures seulement) et quitte")
	fake := flag.Bool("fake", false, "test : un faux rendez-vous Teams, prévenu 15 s après le démarrage")
	flag.Parse()
	c := loadConfig(*cfgPath)

	if *list > 0 {
		evs, err := readCalendar(time.Now(), 0, time.Duration(*list)*time.Hour)
		if err != nil {
			logf.Fatalf("calendrier Outlook illisible : %v", err)
		}
		fmt.Printf("%d rendez-vous dans les %d h à venir\n", len(evs), *list)
		for _, e := range evs {
			fmt.Printf("  %s  Teams : %v\n", e.Start.Local().Format("02/01 15:04"), teamsLink(e.Location, e.Body) != "")
		}
		return
	}

	s := &state{notified: map[string]pending{}}
	refresh := make(chan struct{}, 1)
	start := make(chan struct{})
	go func() {
		<-start
		lead := time.Duration(c.LeadMinutes) * time.Minute
		grace := time.Duration(c.GraceMinutes) * time.Minute
		var last time.Time
		for {
			now := time.Now()
			if !paused.Load() {
				if now.Sub(last) >= time.Duration(c.RefreshMinutes)*time.Minute {
					last = now
					evs, err := readCalendar(now, grace, 3*time.Hour)
					if *fake {
						evs, err = []event{{ID: "00", Start: fakeStart(lead), Subject: "Réunion d'essai",
							Body: "<https://teams.microsoft.com/l/meetup-join/essai>"}}, nil
					}
					if err != nil {
						logf.Printf("calendrier Outlook illisible : %v", err)
					} else {
						s.mu.Lock()
						s.events = evs
						s.mu.Unlock()
					}
				}
				s.check(c, now)
			}
			select {
			case <-refresh:
				last = time.Time{}
			case <-time.After(10 * time.Second):
			}
		}
	}()

	in := bufio.NewScanner(os.Stdin)
	started := false
	for in.Scan() {
		var m message
		if err := json.Unmarshal(in.Bytes(), &m); err != nil {
			continue
		}
		switch m.Type {
		case "hello":
			send(message{Type: "hello", ID: "meetings", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
				logf.Printf("prévient %d min avant, relit Outlook toutes les %d min", c.LeadMinutes, c.RefreshMinutes)
			}
		case "action":
			go s.action(m.Key)
		case "event":
			switch m.Name {
			case "system.session.locked", "system.power.sleep":
				paused.Store(true)
			case "system.session.unlocked", "system.power.wake":
				paused.Store(false)
				select { // relecture tout de suite : le calendrier a pu changer
				case refresh <- struct{}{}:
				default:
				}
			}
		case "stop":
			return
		}
	}
}

var fakeOnce sync.Once
var fakeAt time.Time

func fakeStart(lead time.Duration) time.Time {
	fakeOnce.Do(func() { fakeAt = time.Now().Add(lead + 15*time.Second) })
	return fakeAt
}
