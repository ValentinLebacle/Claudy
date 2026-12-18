// Claudy-Setup.exe : l'installateur en un seul fichier (V1).
// Il contient le zip de la release (payload/claudy.zip, mis là par release/build.ps1),
// le décompresse dans un dossier temporaire, lance son install.ps1 dans cette console
// (mêmes étapes et mêmes questions que Installer.cmd), puis efface le dossier temporaire.
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed payload
var payload embed.FS

func main() {
	err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "\n  Installation impossible :", err)
	}
	fmt.Print("\n  Appuie sur Entrée pour fermer...")
	bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		os.Exit(1)
	}
}

func run() error {
	data, err := payload.ReadFile("payload/claudy.zip")
	if err != nil {
		return fmt.Errorf("ce Setup a été compilé sans les fichiers de Claudy (utiliser release/build.ps1)")
	}
	tmp, err := os.MkdirTemp("", "claudy-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	script, err := unzip(data, tmp)
	if err != nil {
		return err
	}
	if script == "" {
		return fmt.Errorf("install.ps1 absent du contenu")
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// unzip décompresse dans dir et retourne le chemin de install.ps1.
func unzip(data []byte, dir string) (string, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	script := ""
	for _, f := range r.File {
		name := filepath.FromSlash(strings.ReplaceAll(f.Name, `\`, "/"))
		dst := filepath.Join(dir, name)
		if !strings.HasPrefix(dst, filepath.Clean(dir)+string(os.PathSeparator)) {
			return "", fmt.Errorf("chemin invalide dans le contenu : %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", err
		}
		if err := extract(f, dst); err != nil {
			return "", err
		}
		if strings.EqualFold(filepath.Base(dst), "install.ps1") {
			script = dst
		}
	}
	return script, nil
}

func extract(f *zip.File, dst string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	w, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, rc); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}
