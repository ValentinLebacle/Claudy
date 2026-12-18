// Démarrage en application (V1) : claudy.exe installé dans %LOCALAPPDATA%\Claudy et lancé
// avec Windows, sans console.
//   - Les connecteurs sont cherchés à côté de l'exécutable quand le chemin relatif donné
//     n'existe pas dans le dossier courant (lancement par un raccourci ou un double-clic).
//   - Sans console, le journal va dans claudy.log, à côté de l'exécutable (remis à zéro
//     au-delà de 1 Mo).
//   - Une seule instance : une deuxième (double-clic alors qu'il tourne déjà) s'arrête,
//     sinon elle se disputerait le port série avec la première.
package main

import (
	"log"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

var procGetConsoleWindow = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")

// exeDir : dossier de claudy.exe (dossier courant si on ne le trouve pas).
func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// resolveConnectors : chemin des connecteurs, relatif au dossier courant s'il y existe,
// sinon au dossier de claudy.exe.
func resolveConnectors(dir string) string {
	if filepath.IsAbs(dir) {
		return dir
	}
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir
	}
	return filepath.Join(exeDir(), dir)
}

// logToFileIfNoConsole envoie le journal dans claudy.log quand il n'y a pas de console.
func logToFileIfNoConsole() {
	if h, _, _ := procGetConsoleWindow.Call(); h != 0 {
		return
	}
	path := filepath.Join(exeDir(), "claudy.log")
	if st, err := os.Stat(path); err == nil && st.Size() > 1<<20 {
		os.Remove(path)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	log.SetOutput(f) // les journaux des connecteurs passent aussi par log (prefixWriter)
	os.Stderr = f
}

// singleInstance retourne false si un autre Claudy tourne déjà pour cet utilisateur.
// Le mutex reste tenu jusqu'à la fin du processus.
func singleInstance() bool {
	name, _ := windows.UTF16PtrFromString(`Local\ClaudyCore`)
	_, err := windows.CreateMutex(nil, false, name)
	return err != windows.ERROR_ALREADY_EXISTS
}
