// Package syswatch signale le verrouillage de session et la mise en veille de Windows
// (ADR-020, ADR-029), via une fenêtre cachée qui reçoit les messages du système.
package syswatch

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Event est un changement d'état du PC.
type Event int

const (
	Locked Event = iota
	Unlocked
	Suspend
	Resume
)

func (e Event) String() string {
	return [...]string{"verrouillage", "déverrouillage", "mise en veille", "sortie de veille"}[e]
}

const (
	wmPowerBroadcast     = 0x0218
	wmWtsSessionChange   = 0x02B1
	wtsSessionLock       = 0x7
	wtsSessionUnlock     = 0x8
	pbtApmSuspend        = 0x4
	pbtApmResumeSuspend  = 0x7
	pbtApmResumeAuto     = 0x12
	notifyForThisSession = 0
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	pRegisterClassExW  = user32.NewProc("RegisterClassExW")
	pCreateWindowExW   = user32.NewProc("CreateWindowExW")
	pDefWindowProcW    = user32.NewProc("DefWindowProcW")
	pGetMessageW       = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessageW  = user32.NewProc("DispatchMessageW")
	pGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	pWTSRegisterNotify = wtsapi32.NewProc("WTSRegisterSessionNotification")
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSm     uintptr
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
	private uint32
}

// Run crée la fenêtre cachée et appelle handle à chaque événement, sur le fil de la
// fenêtre. Pour Suspend, handle doit agir vite : Windows se met en veille juste après.
// Ne rend la main qu'en cas d'erreur.
func Run(handle func(Event)) error {
	runtime.LockOSThread() // une fenêtre Windows appartient à son fil

	proc := syscall.NewCallback(func(hwnd, m, wParam, lParam uintptr) uintptr {
		switch uint32(m) {
		case wmWtsSessionChange:
			switch wParam {
			case wtsSessionLock:
				handle(Locked)
			case wtsSessionUnlock:
				handle(Unlocked)
			}
		case wmPowerBroadcast:
			switch wParam {
			case pbtApmSuspend:
				handle(Suspend)
			case pbtApmResumeAuto, pbtApmResumeSuspend:
				handle(Resume)
			}
			return 1 // TRUE : message traité
		}
		r, _, _ := pDefWindowProcW.Call(hwnd, m, wParam, lParam)
		return r
	})

	inst, _, _ := pGetModuleHandleW.Call(0)
	name, _ := windows.UTF16PtrFromString("ClaudySysWatch")
	wc := wndClassEx{wndProc: proc, instance: inst, className: name}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassExW : %w", err)
	}
	// Fenêtre de premier niveau jamais affichée : WM_POWERBROADCAST n'est pas
	// envoyé aux fenêtres « message-only ».
	hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)),
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW : %w", err)
	}
	if r, _, err := pWTSRegisterNotify.Call(hwnd, notifyForThisSession); r == 0 {
		return fmt.Errorf("WTSRegisterSessionNotification : %w", err)
	}

	var m msg
	for {
		r, _, err := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return fmt.Errorf("boucle de messages arrêtée : %v", err)
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
