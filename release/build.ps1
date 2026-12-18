# Construit le zip de release : .\release\build.ps1 -Version 1.0.0
# Résultat : dist\Claudy-v<version>.zip, avec :
#   claudy.exe (sans console), connectors\<nom>\ (exe + plugin.yaml + config.yaml),
#   firmware\claudy-firmware-<fw>.bin (image complète, à l'adresse 0x0),
#   Installer.cmd / install.ps1, Desinstaller.cmd / uninstall.ps1, LISEZMOI.txt.
# Le connecteur de démonstration n'est pas livré.
# Prérequis : Go, et le firmware déjà compilé (pio run -e c3-sim).

param([Parameter(Mandatory)][string]$Version)

$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot
$out  = Join-Path $root "dist\Claudy-v$Version"
$zip  = "$out.zip"
$connectors = 'claudecode', 'genz', 'incognito', 'music', 'pcstats', 'planes'

if (Test-Path $out) { Remove-Item $out -Recurse -Force }
if (Test-Path $zip) { Remove-Item $zip -Force }
New-Item -ItemType Directory -Force $out | Out-Null

# Cœur et connecteurs.
Push-Location (Join-Path $root 'host')
try {
    go build -trimpath -ldflags '-s -w -H=windowsgui' -o (Join-Path $out 'claudy.exe') ./cmd/claudy
    if ($LASTEXITCODE) { throw 'compilation du cœur' }
    foreach ($c in $connectors) {
        $d = Join-Path $out "connectors\$c"
        New-Item -ItemType Directory -Force $d | Out-Null
        go build -trimpath -ldflags '-s -w' -o (Join-Path $d "$c.exe") "./cmd/$c-connector"
        if ($LASTEXITCODE) { throw "compilation du connecteur $c" }
        foreach ($f in 'plugin.yaml', 'config.yaml') {
            $p = Join-Path $root "connectors\$c\$f"
            if (Test-Path $p) { Copy-Item $p $d }
        }
    }
} finally { Pop-Location }

# Firmware : une seule image (chargeur + partitions + application), flashable à 0x0.
$fwVer = (Select-String -Path (Join-Path $root 'firmware\src\main.cpp') -Pattern 'FW_VERSION\[\] = "([^"]+)"').Matches[0].Groups[1].Value
$b = Join-Path $root 'firmware\.pio\build\c3-sim'
$esptool  = Join-Path $env:USERPROFILE '.platformio\packages\tool-esptool\esptool.exe'
$bootApp0 = Join-Path $env:USERPROFILE '.platformio\packages\framework-arduinoespressif32\tools\partitions\boot_app0.bin'
New-Item -ItemType Directory -Force (Join-Path $out 'firmware') | Out-Null
& $esptool --chip esp32c3 merge-bin -o (Join-Path $out "firmware\claudy-firmware-$fwVer.bin") `
    0x0 "$b\bootloader.bin" 0x8000 "$b\partitions.bin" 0xe000 $bootApp0 0x10000 "$b\firmware.bin"
if ($LASTEXITCODE) { throw 'image du firmware' }

# Scripts : PowerShell 5 (celui de Windows) veut de l'UTF-8 avec BOM pour les accents.
$bom = New-Object Text.UTF8Encoding $true
foreach ($f in 'install.ps1', 'uninstall.ps1') {
    $t = [IO.File]::ReadAllText((Join-Path $PSScriptRoot $f)) -replace "`r?`n", "`r`n"
    [IO.File]::WriteAllText((Join-Path $out $f), $t, $bom)
}
Copy-Item (Join-Path $PSScriptRoot 'Installer.cmd'), (Join-Path $PSScriptRoot 'Desinstaller.cmd') $out
$readme = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'LISEZMOI.txt')).Replace('{VERSION}', $Version).Replace('{FW}', $fwVer)
[IO.File]::WriteAllText((Join-Path $out 'LISEZMOI.txt'), ($readme -replace "`r?`n", "`r`n"), $bom)

Compress-Archive -Path $out -DestinationPath $zip

# Claudy-Setup.exe : le même contenu dans un seul exécutable (host/cmd/claudy-setup).
$setup = Join-Path $root "dist\Claudy-Setup-v$Version.exe"
$embedded = Join-Path $root 'host\cmd\claudy-setup\payload\claudy.zip'
Copy-Item $zip $embedded -Force
Push-Location (Join-Path $root 'host')
try {
    go build -trimpath -ldflags '-s -w' -o $setup ./cmd/claudy-setup
    if ($LASTEXITCODE) { throw 'compilation de Claudy-Setup.exe' }
} finally {
    Pop-Location
    Remove-Item $embedded -ErrorAction SilentlyContinue
}

Get-Item $zip, $setup | ForEach-Object { '{0} ({1:N1} Mo)' -f $_.FullName, ($_.Length / 1MB) }
