// Connecteur « incognito » (ADR-033) : quand une fenêtre de navigation privée est
// ouverte, Claudy se déguise (chapeau, lunettes, moustache) pendant
// 20 s (un clin d'œil, pas un affichage permanent).
//
// Détection, toutes les 2 s, sur les fenêtres visibles des navigateurs :
//   - Edge et Firefox l'indiquent dans le titre de la fenêtre (« [InPrivate] »,
//     « Navigation privée de Mozilla Firefox »), lu en local ;
//   - Chrome ne l'indique pas dans le titre : le connecteur cherche, une seule fois
//     par nouvelle fenêtre, le bouton « Navigation privée » de sa barre d'outils
//     via l'accessibilité de Windows (UI Automation).
//
// Confidentialité : les titres (donc les pages visitées) ne sont ni gardés, ni
// journalisés, ni envoyés ; seul le nombre de fenêtres privées compte.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	Name     string `json:"name,omitempty"`
	Key      string `json:"key,omitempty"`
	Anim     string `json:"anim,omitempty"`
	Text     string `json:"text,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Priority *int   `json:"priority,omitempty"`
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

// ---- Fenêtres ----

// Marques de navigation privée dans la fin du titre (Edge, Firefox ; français et anglais).
var titleMarkers = []string{"[InPrivate]", "Navigation privée", "Private Browsing"}

// Navigateurs surveillés. `uia` : pas de marque dans le titre, on interroge l'accessibilité.
var browsers = map[string]struct {
	name string
	uia  bool
}{
	"msedge.exe":  {"Edge", false},
	"firefox.exe": {"Firefox", false},
	"chrome.exe":  {"Chrome", true},
	"brave.exe":   {"Brave", true},
}

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	procGetWindowW = user32.NewProc("GetWindowTextW")
)

type window struct {
	hwnd    windows.HWND
	browser string
	uia     bool
	tail    string // fin du titre seulement (60 caractères), jamais journalisée
}

func windowTail(h windows.HWND) string {
	buf := make([]uint16, 512)
	n, _, _ := procGetWindowW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	r := []rune(syscall.UTF16ToString(buf[:n]))
	if len(r) > 60 {
		r = r[len(r)-60:]
	}
	return string(r)
}

func exeName(pid uint32) string {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(p)
	buf := make([]uint16, 512)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(p, 0, &buf[0], &n) != nil {
		return ""
	}
	return strings.ToLower(filepath.Base(syscall.UTF16ToString(buf[:n])))
}

// browserWindows liste les fenêtres principales visibles des navigateurs.
func browserWindows() []window {
	var list []window
	cls := make([]uint16, 64)
	cb := syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		if !windows.IsWindowVisible(h) {
			return 1
		}
		n, _ := windows.GetClassName(h, &cls[0], int32(len(cls)))
		c := syscall.UTF16ToString(cls[:n])
		if c != "Chrome_WidgetWin_1" && c != "MozillaWindowClass" {
			return 1
		}
		var pid uint32
		windows.GetWindowThreadProcessId(h, &pid)
		b, ok := browsers[exeName(pid)]
		if !ok {
			return 1
		}
		t := windowTail(h)
		if t == "" {
			return 1
		}
		list = append(list, window{hwnd: h, browser: b.name, uia: b.uia, tail: t})
		return 1
	})
	_ = windows.EnumWindows(cb, nil)
	return list
}

// uiaScript : pour chaque fenêtre (handle en hexadécimal), affiche le handle si sa
// barre d'outils a un bouton de navigation privée. Windows PowerShell 5 (UIAutomationClient).
const uiaScript = `
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
$names = @('Navigation privée', 'Incognito')
$cond = New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, [System.Windows.Automation.ControlType]::Button)
foreach ($h in $hs) {
  try {
    $el = [System.Windows.Automation.AutomationElement]::FromHandle([IntPtr][Convert]::ToInt64($h, 16))
    foreach ($b in $el.FindAll([System.Windows.Automation.TreeScope]::Descendants, $cond)) {
      if ($names -contains $b.Current.Name) { $h; break }
    }
  } catch {}
}
`

// uiaPrivate interroge l'accessibilité pour une liste de fenêtres Chromium.
func uiaPrivate(hwnds []windows.HWND) map[windows.HWND]bool {
	res := map[windows.HWND]bool{}
	// Les handles (hexadécimal seulement) sont écrits dans le script : avec -Command,
	// PowerShell ne transmet pas d'arguments séparés.
	var hs []string
	for _, h := range hwnds {
		hs = append(hs, "'"+strconv.FormatUint(uint64(h), 16)+"'")
		res[h] = false
	}
	script := "$hs = @(" + strings.Join(hs, ",") + ")\n" + uiaScript
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	outb, err := cmd.Output()
	if err != nil {
		logf.Printf("accessibilité indisponible : %v", err)
		return res
	}
	for _, line := range strings.Fields(string(outb)) {
		if v, err := strconv.ParseUint(line, 16, 64); err == nil {
			res[windows.HWND(v)] = true
		}
	}
	return res
}

// ---- Suivi ----

type tracker struct {
	uiaCache map[windows.HWND]bool // fenêtres Chromium déjà examinées
}

// count renvoie le nombre de fenêtres privées ouvertes, par navigateur.
func (t *tracker) count() map[string]int {
	wins := browserWindows()
	seen := map[windows.HWND]bool{}
	var unknown []windows.HWND
	for _, w := range wins {
		seen[w.hwnd] = true
		if _, ok := t.uiaCache[w.hwnd]; w.uia && !ok {
			unknown = append(unknown, w.hwnd)
		}
	}
	if len(unknown) > 0 {
		for h, v := range uiaPrivate(unknown) {
			t.uiaCache[h] = v
		}
	}
	for h := range t.uiaCache {
		if !seen[h] {
			delete(t.uiaCache, h) // fenêtre fermée
		}
	}
	res := map[string]int{}
	for _, w := range wins {
		private := false
		if w.uia {
			private = t.uiaCache[w.hwnd]
		} else {
			for _, m := range titleMarkers {
				if strings.Contains(w.tail, m) {
					private = true
					break
				}
			}
		}
		if private {
			res[w.browser]++
		}
	}
	return res
}

func summary(c map[string]int) (int, string) {
	total := 0
	var parts []string
	for b, n := range c {
		total += n
		parts = append(parts, fmt.Sprintf("%s %d", b, n))
	}
	return total, strings.Join(parts, ", ")
}

func main() {
	every := flag.Duration("every", 2*time.Second, "intervalle de détection")

	wink := flag.Int("seconds", 20, "durée du clin d'œil (déguisement), en secondes")
	flag.Parse()

	// Un clin d'œil, pas un affichage permanent : le déguisement apparaît à
	// l'ouverture de la première fenêtre privée, reste `seconds` s, puis s'en va.
	// Il ne revient qu'après la fermeture de toutes les fenêtres privées.
	const key = "private"
	prio := 20 // sous les avions (30) : un avion passe devant
	ttl := min(max(*wink, 1), 600)

	start := make(chan struct{})
	go func() {
		<-start
		t := &tracker{uiaCache: map[windows.HWND]bool{}}
		open := false
		for {
			total, detail := summary(t.count())
			switch {
			case total > 0 && !open:
				open = true
				logf.Printf("navigation privée ouverte (%s) : clin d'œil de %d s", detail, ttl)
				send(message{Type: "notify", Key: key, Anim: "incognito", // sans texte : le déguisement suffit
					TTL: ttl, Priority: &prio})
			case total == 0 && open:
				open = false
				logf.Printf("plus de navigation privée")
				send(message{Type: "clear", Key: key}) // fermée avant la fin du clin d'œil
			}
			time.Sleep(*every)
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
			send(message{Type: "hello", ID: "incognito", Version: "0.1.0"})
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
