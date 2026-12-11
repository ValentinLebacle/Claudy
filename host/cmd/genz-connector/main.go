// Connecteur « mode Gen Z » (ADR-036) : clins d'œil courts selon ce qui est tapé.
//   - « quoi » → FEUR ;
//   - frappe continue pendant longtemps → BOOOORING ;
//   - « 67 » tapé, ou batterie qui passe à 67 % (portable seulement) → le geste « 67 ».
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
)

// hookKeyboard pose le crochet clavier global et envoie le code de chaque touche
// appuyée sur `keys`, sans attendre (une touche est perdue si la boucle est en retard).
// Ne revient pas : la boucle de messages doit tourner sur le fil du crochet.
func hookKeyboard(keys chan<- uint32) {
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
	h, _, err := procSetHook.Call(whKeyboardLL, cb, 0, 0)
	if h == 0 {
		logf.Printf("crochet clavier impossible : %v", err)
		return
	}
	var msg [64]byte // MSG, jamais lu
	for {
		if r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0); int32(r) <= 0 {
			return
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
	long := flag.Duration("long", 45*time.Second, "durée de frappe continue pour BOOOORING")
	cooldown := flag.Duration("cooldown", 2*time.Minute, "délai minimum entre deux clins d'œil")
	wink := flag.Int("seconds", 5, "durée d'un clin d'œil, en secondes")
	flag.Parse()

	const key = "genz"
	prio := 20 // comme l'incognito : sous les avions (30)
	ttl := min(max(*wink, 1), 600)
	anims := map[string]string{winkFeur: "joy", winkBoring: "", win67: "sixseven"}

	start := make(chan struct{})
	go func() {
		<-start
		keys := make(chan uint32, 64)
		bat67 := make(chan struct{}, 1)
		go hookKeyboard(keys)
		go func() {
			prev := batteryPercent()
			for range time.Tick(time.Minute) {
				p := batteryPercent()
				if p == 67 && prev != 67 {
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
				if passwordFocus() {
					d.forget()
					continue
				}
				if c := keyChar(vk); c != 0 {
					w = d.key(c, time.Now())
				}
			case <-bat67:
				w = win67
			}
			if w != "" && d.allow(time.Now()) {
				send(message{Type: "notify", Key: key, Anim: anims[w], Text: w, TTL: ttl, Priority: &prio})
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
