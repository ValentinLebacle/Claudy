// Installation des hooks Claude Code (V1, ADR-045) : `claudecode.exe -install-hooks`
// ajoute aux réglages de l'utilisateur (%USERPROFILE%\.claude\settings.json, ou
// CLAUDE_CONFIG_DIR) un hook asynchrone par événement utile, qui lance cet exécutable avec
// -hook. `-uninstall-hooks` les retire. Lancé par l'installateur, avec l'accord de
// l'utilisateur.
//
//   - Les autres réglages et les autres hooks ne sont pas touchés ; une copie de
//     sauvegarde est faite avant toute modification (settings.json.claudy-bak).
//   - Les hooks Claudy déjà présents (reconnus à « claudecode.exe ») sont remplacés :
//     réinstaller ne crée pas de doublon, même si le dossier d'installation a changé.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// Événements écoutés (voir board.handle).
var hookEvents = []string{
	"UserPromptSubmit", "PreToolUse", "PostToolUse", "PostToolUseFailure", "SubagentStart",
	"PermissionRequest", "Notification", "Stop", "StopFailure", "SessionEnd",
}

const hookMarker = "claudecode.exe"

func settingsPath() (string, error) {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "settings.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "settings.json"), nil
}

// hookCommand : commande du hook, chemin en barres obliques (compris par Git Bash comme
// par PowerShell), entre guillemets seulement s'il contient une espace.
func hookCommand() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// Un chemin avec espace (« C:\Users\Jean Dupont\… ») : nom court 8.3 s'il existe,
	// compris tel quel par Git Bash comme par PowerShell ; sinon des guillemets (Git Bash).
	if strings.ContainsRune(exe, ' ') {
		if long, err := windows.UTF16PtrFromString(exe); err == nil {
			buf := make([]uint16, 1024)
			if n, err := windows.GetShortPathName(long, &buf[0], uint32(len(buf))); err == nil && n > 0 && n < uint32(len(buf)) {
				exe = windows.UTF16ToString(buf[:n])
			}
		}
	}
	p := filepath.ToSlash(exe)
	if strings.ContainsRune(p, ' ') {
		p = `"` + p + `"`
	}
	return p + " -hook", nil
}

func loadSettings(path string) (map[string]any, []byte, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	s := map[string]any{}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, nil, fmt.Errorf("%s n'est pas du JSON valide, rien n'est modifié : %v", path, err)
		}
	}
	return s, raw, nil
}

// withoutClaudy retire, d'une liste de groupes de hooks, ceux qui lancent claudecode.exe.
func withoutClaudy(groups []any) []any {
	var out []any
	for _, g := range groups {
		gm, ok := g.(map[string]any)
		if !ok {
			out = append(out, g)
			continue
		}
		hs, _ := gm["hooks"].([]any)
		var keep []any
		for _, h := range hs {
			hm, _ := h.(map[string]any)
			if cmd, _ := hm["command"].(string); strings.Contains(cmd, hookMarker) {
				continue
			}
			keep = append(keep, h)
		}
		if len(keep) == 0 && len(hs) > 0 {
			continue // groupe qui ne contenait que Claudy
		}
		gm["hooks"] = keep
		out = append(out, gm)
	}
	return out
}

func setupHooks(install bool) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	s, raw, err := loadSettings(path)
	if err != nil {
		return err
	}
	hooks, _ := s["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	// Retire d'abord les hooks Claudy existants, partout.
	for ev, v := range hooks {
		groups, _ := v.([]any)
		if g := withoutClaudy(groups); len(g) > 0 {
			hooks[ev] = g
		} else {
			delete(hooks, ev)
		}
	}
	if install {
		cmd, err := hookCommand()
		if err != nil {
			return err
		}
		for _, ev := range hookEvents {
			groups, _ := hooks[ev].([]any)
			hooks[ev] = append(groups, map[string]any{
				"hooks": []any{map[string]any{"type": "command", "command": cmd, "async": true}},
			})
		}
	}
	if len(hooks) > 0 {
		s["hooks"] = hooks
	} else {
		delete(s, "hooks")
	}
	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if raw != nil {
		if err := os.WriteFile(path+".claudy-bak", raw, 0o644); err != nil {
			return fmt.Errorf("sauvegarde impossible, rien n'est modifié : %v", err)
		}
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
		return err
	}
	if install {
		fmt.Printf("Hooks Claude Code installés dans %s\n", path)
	} else {
		fmt.Printf("Hooks Claude Code retirés de %s\n", path)
	}
	return nil
}
