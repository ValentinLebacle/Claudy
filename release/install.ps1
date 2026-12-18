# Installation de Claudy (V1) — lancé par Installer.cmd, depuis le dossier du zip décompressé.
#   1. arrête un Claudy déjà installé (mise à jour) ;
#   2. copie Claudy dans %LOCALAPPDATA%\Claudy, en gardant les réglages déjà présents
#      (config.yaml) et l'état des connecteurs ;
#   3. le fait démarrer avec Windows (raccourci dans le dossier Démarrage) ;
#   4. branche Claude Code, si l'utilisateur est d'accord ;
#   5. lance Claudy.
# Aucun droit administrateur : tout reste dans le profil de l'utilisateur.

param([string]$StartupDir = $(if ($env:CLAUDY_STARTUP_DIR) { $env:CLAUDY_STARTUP_DIR } else { [Environment]::GetFolderPath('Startup') }))  # autre dossier : tests

$ErrorActionPreference = 'Stop'
$src  = $PSScriptRoot
$dest = Join-Path $env:LOCALAPPDATA 'Claudy'
$startup  = $StartupDir
$shortcut = Join-Path $startup 'Claudy.lnk'

function Say($msg, $color = 'Gray') { Write-Host $msg -ForegroundColor $color }

Say ''
Say '  Installation de Claudy' 'Cyan'
Say "  Dossier : $dest"
Say ''

if (-not (Test-Path (Join-Path $src 'claudy.exe'))) {
    throw "claudy.exe introuvable à côté de ce script : décompresse d'abord tout le zip."
}

# 1. Un Claudy de ce dossier qui tourne déjà : on l'arrête pour remplacer ses fichiers.
$running = Get-Process claudy -ErrorAction SilentlyContinue |
    Where-Object { $_.Path -and $_.Path.StartsWith($dest, [StringComparison]::OrdinalIgnoreCase) }
if ($running) {
    Say '  Arrêt du Claudy déjà installé...'
    $running | Stop-Process -Force
    $running | Wait-Process -Timeout 10 -ErrorAction SilentlyContinue
    Start-Sleep -Milliseconds 500
}

# 2. Copie. Les réglages et l'état déjà présents sont gardés (mise à jour).
$keep = @('config.yaml', 'budget.json', 'profile.json')
New-Item -ItemType Directory -Force $dest | Out-Null
Copy-Item (Join-Path $src 'claudy.exe') $dest -Force
Copy-Item (Join-Path $src 'Desinstaller.cmd') $dest -Force
Copy-Item (Join-Path $src 'uninstall.ps1') $dest -Force
Get-ChildItem (Join-Path $src 'connectors') -Recurse -File | ForEach-Object {
    $rel = $_.FullName.Substring($src.Length).TrimStart('\')
    $to  = Join-Path $dest $rel
    if ((Test-Path $to) -and ($keep -contains $_.Name)) { return }
    New-Item -ItemType Directory -Force (Split-Path $to) | Out-Null
    Copy-Item $_.FullName $to -Force
}
# Fichiers venus d'Internet : sans ça, Windows peut demander une confirmation à chaque démarrage.
Get-ChildItem $dest -Recurse -File | Unblock-File
Say '  Fichiers copiés.' 'Green'

# 3. Démarrage avec Windows.
$ws = New-Object -ComObject WScript.Shell
$lnk = $ws.CreateShortcut($shortcut)
$lnk.TargetPath = Join-Path $dest 'claudy.exe'
$lnk.WorkingDirectory = $dest
$lnk.Description = 'Claudy, le compagnon de bureau'
$lnk.Save()
Say '  Démarrage avec Windows : activé.' 'Green'

# 4. Claude Code.
Say ''
Say '  Claude Code : Claudy peut réagir quand Claude travaille, attend ta réponse ou a fini.'
Say "  Pour ça, des « hooks » sont ajoutés à tes réglages Claude Code (%USERPROFILE%\.claude\settings.json)."
Say '  Seul le nom du dossier du projet est transmis à Claudy, jamais tes messages.'
$answer = Read-Host '  Brancher Claude Code ? (O/n)'
if ($answer -notmatch '^[nN]') {
    & (Join-Path $dest 'connectors\claudecode\claudecode.exe') -install-hooks
    if ($LASTEXITCODE -eq 0) {
        Say '  Claude Code branché. Redémarre les sessions Claude Code déjà ouvertes.' 'Green'
    } else {
        Say '  Claude Code non branché (voir le message ci-dessus). Claudy marche quand même.' 'Yellow'
    }
} else {
    Say '  Claude Code non branché. Relance Installer.cmd pour le faire plus tard.'
}

# 5. Lancement.
Start-Process (Join-Path $dest 'claudy.exe') -WorkingDirectory $dest
Say ''
Say '  Claudy est lancé. Branche la carte en USB : il se réveille tout seul.' 'Cyan'
Say "  Journal : $dest\claudy.log"
Say '  Écran simulé dans le navigateur : http://127.0.0.1:8765'
Say ''
