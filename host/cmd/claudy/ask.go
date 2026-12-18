package main

import (
	"encoding/base64"
	"os/exec"
	"syscall"
	"strings"
	"unicode/utf16"
)

// Fenêtre de saisie du prénom, ouverte par Ctrl+Alt+Maj+F (ADR-042) : le cœur n'a pas
// d'interface, une petite fenêtre Windows Forms est lancée via PowerShell (inclus dans
// Windows). Trois issues : « Mettre en boîte » avec ou sans prénom, ou « Annuler ».
const askScript = `
Add-Type -AssemblyName System.Windows.Forms
[Console]::OutputEncoding = [Text.Encoding]::UTF8
[Windows.Forms.Application]::EnableVisualStyles()
$f = New-Object Windows.Forms.Form
$f.Text = 'Claudy : sortie d''usine'
$f.FormBorderStyle = 'FixedDialog'; $f.MaximizeBox = $false; $f.MinimizeBox = $false
$f.StartPosition = 'CenterScreen'; $f.TopMost = $true
$f.ClientSize = New-Object Drawing.Size(380, 165)
$f.Font = New-Object Drawing.Font('Segoe UI', 10)
$l = New-Object Windows.Forms.Label
$l.Text = "Prénom de la personne qui reçoit Claudy (facultatif).` + "`" + `nIl la saluera par ce prénom à son premier réveil."
$l.SetBounds(14, 12, 360, 44)
$e = New-Object Windows.Forms.Label
$e.Text = __ERROR__; $e.ForeColor = 'Firebrick'; $e.SetBounds(14, 92, 360, 22)
$t = New-Object Windows.Forms.TextBox
$t.Text = __DEFAULT__; $t.MaxLength = 24; $t.SetBounds(14, 60, 352, 26)
$ok = New-Object Windows.Forms.Button
$ok.Text = 'Mettre en boîte'; $ok.SetBounds(146, 122, 130, 32); $ok.DialogResult = 'OK'
$no = New-Object Windows.Forms.Button
$no.Text = 'Annuler'; $no.SetBounds(284, 122, 82, 32); $no.DialogResult = 'Cancel'
$f.AcceptButton = $ok; $f.CancelButton = $no
$f.Controls.AddRange(@($l, $e, $t, $ok, $no))
$f.Add_Shown({ $f.Activate(); $t.Focus() })
if ($f.ShowDialog() -eq 'OK') { [Console]::Out.Write('OK:' + $t.Text) } else { [Console]::Out.Write('CANCEL') }
`

// psString : chaîne PowerShell entre apostrophes (les apostrophes sont doublées).
func psString(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// askOwner ouvre la fenêtre ; ok = false si l'utilisateur annule (ou si elle ne s'ouvre pas).
func askOwner(def, errMsg string) (name string, ok bool) {
	script := strings.NewReplacer("__DEFAULT__", psString(def), "__ERROR__", psString(errMsg)).Replace(askScript)
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // pas de fenêtre noire, seulement la boîte
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	res := strings.TrimSpace(string(out))
	if !strings.HasPrefix(res, "OK:") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimPrefix(res, "OK:")), true
}
