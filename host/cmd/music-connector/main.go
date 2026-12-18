// Connecteur « musique » (ADR-044) : quand un morceau démarre, Claudy devient un disque
// qui tourne et affiche le titre et l'artiste ; ensuite il garde un casque audio tant que
// la musique joue. Un appui sur son bouton passe au morceau suivant.
//
// Source : les contrôles multimédias de Windows (ceux du volume et de l'écran de
// verrouillage), que Spotify, les navigateurs, VLC, etc. renseignent. Ils sont lus par
// un petit script PowerShell qui tourne en continu et n'écrit qu'aux changements.
//
// Confidentialité : le titre n'est envoyé qu'à la carte, jamais journalisé.
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

type message struct {
	Type     string `json:"type"`
	ID       string `json:"id,omitempty"`
	Version  string `json:"version,omitempty"`
	Key      string `json:"key,omitempty"`
	Anim     string `json:"anim,omitempty"`
	Text     string `json:"text,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Priority *int   `json:"priority,omitempty"`
	Action   bool   `json:"action,omitempty"`
	Update   bool   `json:"update,omitempty"`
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

// ---- Lecture des contrôles multimédias de Windows ----

// track : état du lecteur en cours, tel que l'écrit le script.
type track struct {
	Status string `json:"status"` // Playing, Paused, Stopped, Changing, None…
	Title  string `json:"title"`
	Artist string `json:"artist"`
}

// Script PowerShell (Windows PowerShell 5.1, qui sait appeler les API WinRT) : toutes les
// secondes, lit la session multimédia en cours et écrit une ligne JSON si elle a changé.
const watchScript = `
$ErrorActionPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$asTask = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {
  $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and
  $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1' })[0]
function Await($op, [Type]$t) {
  $task = $asTask.MakeGenericMethod($t).Invoke($null, @($op)); [void]$task.Wait(5000); $task.Result
}
$M = [Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager, Windows.Media.Control, ContentType = WindowsRuntime]
$P = [Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties, Windows.Media.Control, ContentType = WindowsRuntime]
$last = ''
# S'arrête avec le connecteur : PID du parent remplacé au lancement.
$parent = __PARENT__
while (Get-Process -Id $parent) {
  $o = @{ status = 'None'; title = ''; artist = '' }
  # Gestionnaire redemandé à chaque tour : sans boucle de messages, celui d'origine
  # reste figé sur l'ancienne session et ne voit pas les changements de morceau.
  $mgr = Await ($M::RequestAsync()) $M
  $s = $mgr.GetCurrentSession()
  if ($s) {
    $o.status = [string]$s.GetPlaybackInfo().PlaybackStatus
    $p = Await ($s.TryGetMediaPropertiesAsync()) $P
    if ($p) { $o.title = [string]$p.Title; $o.artist = [string]$p.Artist }
  }
  $line = $o | ConvertTo-Json -Compress
  if ($line -ne $last) {
    try { [Console]::Out.WriteLine($line); [Console]::Out.Flush() } catch { exit }
    $last = $line
  }
  Start-Sleep -Milliseconds 1000
}
`

// watch lance le script et transmet chaque état ; il le relance s'il s'arrête.
func watch(states chan<- track) {
	for {
		script := strings.Replace(watchScript, "__PARENT__", strconv.Itoa(os.Getpid()), 1)
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encoded(script))
		stdout, err := cmd.StdoutPipe()
		if err == nil {
			err = cmd.Start()
		}
		if err != nil {
			logf.Printf("lecture des contrôles multimédias impossible : %v", err)
			time.Sleep(30 * time.Second)
			continue
		}
		watcher.Store(cmd.Process)
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			var t track
			if json.Unmarshal(sc.Bytes(), &t) == nil {
				states <- t
			}
		}
		cmd.Wait()
		logf.Printf("lecteur multimédia : script arrêté, relance dans 10 s")
		time.Sleep(10 * time.Second)
	}
}

// encoded : script pour -EncodedCommand (UTF-16 petit-boutiste en base64).
func encoded(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// watcher : processus PowerShell en cours, arrêté avec le connecteur.
var watcher atomic.Pointer[os.Process]

// ---- Morceau suivant : touche multimédia « suivant » ----

var procKeybd = windows.NewLazySystemDLL("user32.dll").NewProc("keybd_event")

const (
	vkMediaNextTrack = 0xB0
	keyeventfKeyUp   = 0x0002
)

func nextTrack() {
	procKeybd.Call(vkMediaNextTrack, 0, 0, 0)
	procKeybd.Call(vkMediaNextTrack, 0, keyeventfKeyUp, 0)
}

// ---- Texte affiché ----

// noteText : « titre|artiste ». L'artiste tient sur une ligne (20 caractères) ; le titre
// prend le reste des 40 caractères d'une note : trop long pour l'écran, il y glisse
// lentement (display.h).
func noteText(t track) string {
	cut := func(s string, n int) string {
		s = strings.TrimSpace(strings.ReplaceAll(s, "|", "/"))
		if r := []rune(s); len(r) > n {
			s = string(r[:n-1]) + "~"
		}
		return s
	}
	artist := cut(t.Artist, 20)
	if artist == "" {
		return cut(t.Title, 40)
	}
	title := cut(t.Title, 39-len([]rune(artist)))
	if title == "" {
		return artist
	}
	return title + "|" + artist
}

func main() {
	wink := flag.Int("seconds", 20, "durée d'affichage du disque et du titre, en secondes")
	flag.Parse()

	const key = "music"
	prio := 10 // tout le reste passe devant (avions 30, Gen Z et incognito 20)
	ttl := min(max(*wink, 1), 600)
	const hpKey, hpTTL = "headphones", 600
	hpPrio := 5 // sous le CD

	start := make(chan struct{})
	actions := make(chan string, 4) // clés des notes consommées par un appui
	go func() {
		<-start
		states := make(chan track)
		go watch(states)
		// Une écoute commence au premier morceau joué et finit après 5 s sans lecture
		// (pas un simple passage au morceau suivant). Le CD n'apparaît qu'au début d'une
		// écoute : sinon une playlist le relancerait à chaque morceau (demande de
		// l'utilisateur). Un morceau suivant pendant que le CD tourne met seulement à jour
		// le titre, sans relancer l'animation ; après, en casque, rien ne change à l'écran.
		var session, playing bool
		var current string    // titre + artiste du morceau en cours
		var cdUntil time.Time // fin d'affichage du CD
		var hpSent time.Time  // dernier envoi du casque (zéro : pas de casque)
		var stopped time.Time // début de la pause en cours
		showHeadphones := func() {
			hpSent = time.Now()
			send(message{Type: "notify", Key: hpKey, Anim: "headphones",
				TTL: hpTTL, Priority: &hpPrio, Action: true})
		}
		tick := time.NewTicker(time.Second)
		for {
			select {
			case k := <-actions:
				// L'appui a consommé la note sur la carte : le casque doit revenir.
				if k == hpKey {
					hpSent = time.Time{}
				}
				if k == key {
					cdUntil = time.Time{}
				}
			case t := <-states:
				switch t.Status {
				case "Playing":
					// Le casque, sous le CD : il apparaît quand le CD s'en va.
					if hpSent.IsZero() {
						showHeadphones()
					}
					playing = true
					id := t.Title + "\x00" + t.Artist
					if id == current {
						continue // même morceau (reprise après une courte pause)
					}
					current = id
					switch {
					case !session:
						session, cdUntil = true, time.Now().Add(time.Duration(ttl)*time.Second)
						logf.Printf("lecture : disque pendant %d s, puis casque", ttl)
						send(message{Type: "notify", Key: key, Anim: "music", Text: noteText(t),
							TTL: ttl, Priority: &prio, Action: true})
					case time.Now().Before(cdUntil):
						cdUntil = time.Now().Add(time.Duration(ttl) * time.Second)
						logf.Printf("morceau suivant : titre mis à jour sur le disque")
						send(message{Type: "notify", Key: key, Anim: "music", Text: noteText(t),
							TTL: ttl, Priority: &prio, Action: true, Update: true})
					default:
						logf.Printf("morceau suivant : casque, pas de disque")
					}
				case "Changing", "Opened":
					// transition entre deux morceaux : on attend l'état suivant
				default: // pause, arrêt, plus de lecteur
					if playing {
						playing, stopped = false, time.Now()
					}
				}
			case <-tick.C:
				switch {
				// Plus de 5 s sans lecture : fin de l'écoute, disque et casque s'en vont.
				case session && !playing && time.Since(stopped) > 5*time.Second:
					session, current, cdUntil = false, "", time.Time{}
					logf.Printf("lecture arrêtée")
					send(message{Type: "clear", Key: key})
					hpSent = time.Time{}
					send(message{Type: "clear", Key: hpKey})
				// Une note dure 10 min au plus : on renouvelle le casque avant.
				// (sur place : le casque ne rejoue pas son animation)
				case playing && time.Since(hpSent) > time.Duration(hpTTL-60)*time.Second:
					hpSent = time.Now()
					send(message{Type: "notify", Key: hpKey, Anim: "headphones",
						TTL: hpTTL, Priority: &hpPrio, Action: true, Update: true})
				}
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
			send(message{Type: "hello", ID: "music", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
			}
		case "action":
			logf.Printf("bouton : morceau suivant")
			select {
			case actions <- m.Key:
			default:
			}
			nextTrack()
		case "stop":
			send(message{Type: "clear", Key: key})
			send(message{Type: "clear", Key: hpKey})
			if p := watcher.Load(); p != nil {
				p.Kill()
			}
			return
		}
	}
}
