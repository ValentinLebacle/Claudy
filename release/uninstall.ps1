# Désinstallation de Claudy — lancé par Desinstaller.cmd (dans %LOCALAPPDATA%\Claudy).
# Retire les hooks Claude Code, le démarrage avec Windows et le dossier d'installation.

$ErrorActionPreference = 'Continue'
$dest = Join-Path $env:LOCALAPPDATA 'Claudy'
$shortcut = Join-Path ([Environment]::GetFolderPath('Startup')) 'Claudy.lnk'

Write-Host ''
Write-Host '  Désinstallation de Claudy' -ForegroundColor Cyan
$answer = Read-Host "  Supprimer Claudy de ce PC ($dest) ? (o/N)"
if ($answer -notmatch '^[oOyY]') { Write-Host '  Rien n''a été modifié.'; return }

Get-Process claudy -ErrorAction SilentlyContinue |
    Where-Object { $_.Path -and $_.Path.StartsWith($dest, [StringComparison]::OrdinalIgnoreCase) } |
    ForEach-Object { $_ | Stop-Process -Force; $_ | Wait-Process -Timeout 10 -ErrorAction SilentlyContinue }

$cc = Join-Path $dest 'connectors\claudecode\claudecode.exe'
if (Test-Path $cc) { & $cc -uninstall-hooks }
Remove-Item $shortcut -ErrorAction SilentlyContinue
Write-Host '  Démarrage avec Windows retiré.'

# Le script tourne depuis ce dossier : la suppression se termine après sa fermeture.
Start-Process cmd.exe -ArgumentList '/c', "timeout /t 2 >nul & rmdir /s /q `"$dest`"" -WindowStyle Hidden
Write-Host '  Claudy est désinstallé.' -ForegroundColor Green
Write-Host ''
