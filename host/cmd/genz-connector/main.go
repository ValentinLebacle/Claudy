// Connecteur « mode Gen Z » (ADR-036) : clins d'œil courts selon ce qui est tapé.
//   - « quoi » → FEUR ;
//   - frappe continue pendant longtemps → BOOOORING ;
//   - « 67 » tapé, ou batterie qui passe à 67 % (portable seulement) → le geste « 67 ».
//
// Éteint au démarrage : Ctrl+Alt+Maj+G l'allume ou l'éteint (option -on pour démarrer allumé).
// Éteint, le crochet clavier est retiré : rien n'écoute le clavier.
//
// Confidentialité : crochet clavier global de Windows, mais seules les 4 dernières
// touches et deux heures sont gardées en mémoire (voir detect.go). Rien n'est
// enregistré, journalisé ni envoyé hors du PC ; les touches tapées dans un champ
// Windows de mot de passe sont oubliées.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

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
}

var (
	outMu sync.Mutex
	out   = json.NewEncoder(os.Stdout)
	logf  = log.New(os.Stderr, "", 0) // stdout est réservé au protocole ; jamais de touche ici
)

func send(m message) {
	outMu.Lock()
	defer outMu.Unlock()
	if err := out.Encode(m); err != nil {
		logf.Printf("écriture impossible : %v", err)
	}
}

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	procSetHook     = user32.NewProc("SetWindowsHookExW")
	procUnhook      = user32.NewProc("UnhookWindowsHookEx")
	procRegHotKey   = user32.NewProc("RegisterHotKey")
	procCallNext    = user32.NewProc("CallNextHookEx")
	procGetMessage  = user32.NewProc("GetMessageW")
	procGetWindowLW = user32.NewProc("GetWindowLongW")
	kernel32        = windows.NewLazySystemDLL("kernel32.dll")
	procPowerStatus = kernel32.NewProc("GetSystemPowerStatus")
)

const (
	whKeyboardLL = 13
	wmKeyDown    = 0x100
	wmSysKeyDown = 0x104
	esPassword   = 0x20
	wmHotKey     = 0x312
	// Ctrl+Alt+Maj+G : même famille que Ctrl+Alt+Maj+F (sortie d'usine, ADR-035).
	hotMods = 0x2 | 0x1 | 0x4 | 0x4000 // MOD_CONTROL | MOD_ALT | MOD_SHIFT | MOD_NOREPEAT
	hotKey  = 'G'
)

// keyboardLoop gère le raccourci Ctrl+Alt+Maj+G et, quand le mode est allumé, le
// crochet clavier global : chaque touche appuyée part sur `keys`, sans attendre (une
// touche est perdue si la boucle est en retard). Chaque bascule envoie le nouvel état
// sur `toggled`. Ne revient pas : crochet, raccourci et boucle de messages doivent
// vivre sur le même fil.
func keyboardLoop(keys chan<- uint32, toggled chan<- bool, on bool) {
	runtime.LockOSThread()
	cb := syscall.NewCallback(func(code, wparam uintptr, lparam *uint32) uintptr { // lparam : KBDLLHOOKSTRUCT, vkCode en tête
		if int32(code) == 0 && (wparam == wmKeyDown || wparam == wmSysKeyDown) {
			select {
			case keys <- *lparam:
			default:
			}
		}
		r, _, _ := procCallNext.Call(0, code, wparam, uintptr(unsafe.Pointer(lparam)))
		return r
	})
	var hook uintptr
	setOn := func(v bool) bool {
		if v && hook == 0 {
			h, _, err := procSetHook.Call(whKeyboardLL, cb, 0, 0)
			if h == 0 {
				logf.Printf("crochet clavier impossible : %v", err)
				return false
			}
			hook = h
		} else if !v && hook != 0 {
			procUnhook.Call(hook)
			hook = 0
		}
		return v
	}
	on = setOn(on)
	if r, _, err := procRegHotKey.Call(0, 1, hotMods, hotKey); r == 0 {
		logf.Printf("raccourci Ctrl+Alt+Maj+G indisponible (déjà pris ?) : %v", err)
	}
	var msg [64]byte // MSG : hwnd (8 octets), puis le numéro du message
	for {
		if r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0); int32(r) <= 0 {
			return
		}
		if *(*uint32)(unsafe.Pointer(&msg[8])) == wmHotKey {
			on = setOn(!on)
			toggled <- on
		}
	}
}

// keyChar ramène une touche à une lettre, un chiffre, un séparateur ' ', ou 0 (ignorée).
func keyChar(vk uint32) byte {
	switch {
	case vk >= 'A' && vk <= 'Z':
		return byte(vk) + 'a' - 'A'
	case vk >= '0' && vk <= '9':
		return byte(vk)
	case vk >= 0x60 && vk <= 0x69: // pavé numérique
		return byte(vk-0x60) + '0'
	case vk == 0x10 || vk == 0xA0 || vk == 0xA1 || vk == 0x14: // Maj, verrouillage Maj
		return 0
	}
	return ' '
}

// passwordFocus dit si le contrôle qui a le focus est un champ Windows de mot de passe.
func passwordFocus() bool {
	var tid uint32
	if fg := windows.GetForegroundWindow(); fg != 0 {
		tid, _ = windows.GetWindowThreadProcessId(fg, nil)
	}
	info := windows.GUIThreadInfo{Size: uint32(unsafe.Sizeof(windows.GUIThreadInfo{}))}
	if tid == 0 || windows.GetGUIThreadInfo(tid, &info) != nil || info.Focus == 0 {
		return false
	}
	cls := make([]uint16, 64)
	n, _ := windows.GetClassName(info.Focus, &cls[0], int32(len(cls)))
	if !strings.Contains(strings.ToUpper(syscall.UTF16ToString(cls[:n])), "EDIT") {
		return false // le bit ES_PASSWORD n'a ce sens que pour les champs de saisie
	}
	gwlStyle := int32(-16)
	style, _, _ := procGetWindowLW.Call(uintptr(info.Focus), uintptr(gwlStyle))
	return style&esPassword != 0
}

// batteryPercent renvoie le niveau de la batterie, ou -1 sans batterie (PC fixe).
func batteryPercent() int {
	var s struct {
		ACLine, Flag, Percent, Saver uint8
		LifeTime, FullLifeTime       uint32
	}
	if r, _, _ := procPowerStatus.Call(uintptr(unsafe.Pointer(&s))); r == 0 {
		return -1
	}
	if s.Flag&128 != 0 || s.Percent > 100 {
		return -1
	}
	return int(s.Percent)
}

func main() {
	gap := flag.Duration("gap", 2*time.Second, "pause qui interrompt une frappe continue")
	long := flag.Duration("long", 15*time.Second, "durée de frappe continue pour BOOOORING")
	cooldown := flag.Duration("cooldown", 2*time.Minute, "délai minimum entre deux clins d'œil")
	wink := flag.Int("seconds", 5, "durée d'un clin d'œil, en secondes")
	startOn := flag.Bool("on", false, "démarrer allumé (sinon : Ctrl+Alt+Maj+G)")
	flag.Parse()

	const key = "genz"
	prio := 20 // comme l'incognito : sous les avions (30)
	ttl := min(max(*wink, 1), 600)
	anims := map[string]string{winkFeur: "marquee", winkBoring: "marquee", win67: "sixseven"}

	start := make(chan struct{})
	go func() {
		<-start
		keys := make(chan uint32, 64)
		toggled := make(chan bool)
		bat67 := make(chan struct{}, 1)
		var enabled atomic.Bool
		enabled.Store(*startOn)
		go keyboardLoop(keys, toggled, *startOn)
		go func() {
			prev := batteryPercent()
			for range time.Tick(time.Minute) {
				p := batteryPercent()
				if p == 67 && prev != 67 && enabled.Load() {
					bat67 <- struct{}{}
				}
				prev = p
			}
		}()
		d := &detector{gap: *gap, long: *long, cooldown: *cooldown}
		for {
			w := ""
			select {
			case vk := <-keys:
				if !enabled.Load() {
					continue // touche restée en file après l'extinction
				}
				if passwordFocus() {
					d.forget()
					continue
				}
				if c := keyChar(vk); c != 0 {
					w = d.key(c, time.Now())
				}
			case <-bat67:
				w = win67
			case on := <-toggled:
				enabled.Store(on)
				d.forget()
				d.lastWink = time.Time{} // allumé : le premier clin d'œil part tout de suite
				logf.Printf("mode Gen Z %s", map[bool]string{true: "allumé", false: "éteint"}[on])
				note := message{Type: "notify", Key: key, Text: "GEN Z OFF", TTL: 3, Priority: &prio}
				if on {
					note.Anim, note.Text = "joy", "GEN Z ON"
				}
				send(note) // la bascule ne compte pas dans le délai entre deux clins d'œil
				continue
			}
			if w != "" && d.allow(w, time.Now()) {
				d := ttl
				if anims[w] == "marquee" {
					d = marqueeSeconds(w) // le bandeau passe une seule fois
				}
				send(message{Type: "notify", Key: key, Anim: anims[w], Text: w, TTL: d, Priority: &prio})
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
			send(message{Type: "hello", ID: "genz", Version: "0.1.0"})
			if !started {
				started = true
				close(start)
			}
		case "stop":
			send(message{Type: "clear", Key: key})
			return
		}
	}
}

// marqueeSeconds : durée d'un passage du bandeau plein écran (ADR-043, display.h) :
// 80 pixels de grille d'écran plus 52 par lettre, à 120 pixels par seconde, arrondie
// à la seconde supérieure. FEUR : 3 s, BOOOORING : 5 s.
func marqueeSeconds(text string) int {
	return (80 + 52*len(text) + 119) / 120
}
