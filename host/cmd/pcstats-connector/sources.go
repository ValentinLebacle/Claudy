package main

// Lectures Windows (ADR-041), sans pilote ni logiciel tiers :
// CPU par GetSystemTimes, RAM par GlobalMemoryStatusEx, GPU par les compteurs
// PDH « GPU Engine » (nvidia-smi en repli).

import (
	"math"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemTimes   = kernel32.NewProc("GetSystemTimes")
	procGlobalMemoryStat = kernel32.NewProc("GlobalMemoryStatusEx")

	pdh                 = windows.NewLazySystemDLL("pdh.dll")
	procPdhOpenQuery    = pdh.NewProc("PdhOpenQueryW")
	procPdhAddEnglish   = pdh.NewProc("PdhAddEnglishCounterW")
	procPdhCollect      = pdh.NewProc("PdhCollectQueryData")
	procPdhGetFormatted = pdh.NewProc("PdhGetFormattedCounterArrayW")
)

var nan = math.NaN()

// ---- CPU ----

type cpuReader struct{ idle, total uint64 }

func ft(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

// read renvoie l'utilisation depuis l'appel précédent (NaN au premier appel).
func (c *cpuReader) read() float64 {
	var idle, kernel, user windows.Filetime
	r, _, _ := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if r == 0 {
		return nan
	}
	i, t := ft(idle), ft(kernel)+ft(user) // le temps noyau compte le temps d'inactivité
	di, dt := i-c.idle, t-c.total
	first := c.total == 0
	c.idle, c.total = i, t
	if first || dt == 0 {
		return nan
	}
	return 100 * float64(dt-di) / float64(dt)
}

// ---- RAM ----

type memoryStatusEx struct {
	Length     uint32
	MemoryLoad uint32 // % de mémoire physique utilisée
	_          [7]uint64
}

func readRAM() float64 {
	m := memoryStatusEx{Length: uint32(unsafe.Sizeof(memoryStatusEx{}))}
	if r, _, _ := procGlobalMemoryStat.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return nan
	}
	return float64(m.MemoryLoad)
}

// ---- GPU ----

type gpuReader struct {
	query, counter uintptr // requête et compteur PDH
	smi            bool    // repli nvidia-smi
}

const (
	pdhFmtDouble   = 0x00000200
	pdhFmtNoCap    = 0x00008000
	pdhMoreData    = 0x800007D2
	createNoWindow = 0x08000000
)

// pdhItem : PDH_FMT_COUNTERVALUE_ITEM_W en 64 bits.
type pdhItem struct {
	name    *uint16
	cstatus uint32
	_       uint32
	value   float64
}

// newGPU choisit la source : PDH si elle répond, sinon nvidia-smi, sinon rien.
func newGPU() (*gpuReader, string) {
	g := &gpuReader{}
	var q, c uintptr
	path, _ := windows.UTF16PtrFromString(`\GPU Engine(*)\Utilization Percentage`)
	if r, _, _ := procPdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&q))); r == 0 {
		if r, _, _ := procPdhAddEnglish.Call(q, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&c))); r == 0 {
			g.query, g.counter = q, c
			procPdhCollect.Call(q) // compteur de taux : il faut deux relevés
			time.Sleep(time.Second)
			if !math.IsNaN(g.read()) {
				return g, "compteurs PDH « GPU Engine »"
			}
		}
	}
	g.smi = true
	if !math.IsNaN(g.read()) {
		return g, "nvidia-smi"
	}
	return nil, ""
}

func (g *gpuReader) read() float64 {
	if g.smi {
		return readSMI()
	}
	if r, _, _ := procPdhCollect.Call(g.query); r != 0 {
		return nan
	}
	var size, count uint32
	r, _, _ := procPdhGetFormatted.Call(g.counter, pdhFmtDouble|pdhFmtNoCap,
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if r != pdhMoreData || size == 0 {
		return nan
	}
	buf := make([]byte, size)
	r, _, _ = procPdhGetFormatted.Call(g.counter, pdhFmtDouble|pdhFmtNoCap,
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return nan
	}
	items := unsafe.Slice((*pdhItem)(unsafe.Pointer(&buf[0])), count)
	// Instance « pid_X_luid_…_phys_0_eng_N_engtype_3D » : on additionne les processus
	// par moteur, puis on garde le moteur le plus chargé (comme le Gestionnaire des tâches).
	engines := map[string]float64{}
	for _, it := range items {
		if it.cstatus > 1 { // ni PDH_CSTATUS_VALID_DATA ni PDH_CSTATUS_NEW_DATA
			continue
		}
		name := windows.UTF16PtrToString(it.name)
		if i := strings.Index(name, "luid_"); i >= 0 {
			engines[name[i:]] += it.value
		}
	}
	best := 0.0
	for _, v := range engines {
		best = max(best, v)
	}
	return min(best, 100)
}

// readSMI : utilisation du GPU NVIDIA le plus chargé.
func readSMI() float64 {
	cmd := exec.Command("nvidia-smi", "--query-gpu=utilization.gpu", "--format=csv,noheader,nounits")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	out, err := cmd.Output()
	if err != nil {
		return nan
	}
	best := nan
	for _, f := range strings.Fields(string(out)) {
		if v, err := strconv.ParseFloat(f, 64); err == nil && !(v <= best) {
			best = v
		}
	}
	return best
}
