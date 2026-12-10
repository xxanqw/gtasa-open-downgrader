param([ValidateSet('online', 'offline')][string]$Variant = 'online')
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if ((go env GOARCH) -ne 'amd64') { throw 'Bundled xdelta3 requires amd64.' }
$Tags = 'release'
$Name = 'gtasa-open-downgrader-windows'
if ($Variant -eq 'offline') {
    go run ./cmd/patch-assets -verify -release
    if ($LASTEXITCODE -ne 0) { throw 'Offline patch validation failed.' }
    $Tags += ',offline'
    $Name += '-offline'
}
$Version = if ($env:VERSION) { $env:VERSION } else { 'v0.3.3' }
$LauncherVersion = if ($env:LAUNCHER_VERSION) { $env:LAUNCHER_VERSION } else { (Get-Content internal/launcherversion/VERSION -Raw).Trim() }
if ($LauncherVersion -notmatch '^[1-9][0-9]{0,19}$') { throw 'Invalid launcher version; use a positive release number.' }
$Resource = 'cmd/downgrader/resources_windows_amd64.syso'
$LauncherResource = 'cmd/steam-launcher/resources_windows_amd64.syso'
$Windres = if ($env:WINDRES) { $env:WINDRES } else { 'windres' }
try {
    go run ./scripts/windows-resource.go $Windres $Version "$Name.exe"
    if ($LASTEXITCODE -ne 0) { throw 'Windows resource generation failed.' }
    go run ./scripts/windows-resource.go $Windres $LauncherVersion 'gta-sa.exe'
    if ($LASTEXITCODE -ne 0) { throw 'Windows launcher resource generation failed.' }
    New-Item -ItemType Directory -Force dist | Out-Null
    $env:CGO_ENABLED = '1'
    go build -trimpath -tags $Tags -ldflags "-s -w -H=windowsgui -X github.com/xxanqw/gtasa-open-downgrader/internal/updater.Version=$Version" -o "dist/$Name.exe" ./cmd/downgrader
    if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
    go build -trimpath -tags release,launcher -ldflags "-s -w -H=windowsgui -X github.com/xxanqw/gtasa-open-downgrader/internal/launcherversion.Identity=GTASA_STEAM_LAUNCHER_VERSION[$LauncherVersion]" -o "dist/gta-sa.exe" ./cmd/steam-launcher
    if ($LASTEXITCODE -ne 0) { throw 'Launcher build failed.' }
} finally {
    Remove-Item -ErrorAction SilentlyContinue $Resource
    Remove-Item -ErrorAction SilentlyContinue $LauncherResource
}
