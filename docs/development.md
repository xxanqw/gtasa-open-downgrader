# Development

[Back to the project](../README.md)

## Build from source

Requires **Go 1.25+**, an **amd64** target, and a C compiler for Fyne's CGO desktop driver. Run commands from the repository root. Shell build scripts also require Python 3 to validate third-party notices.

### Linux

On Ubuntu/Debian:

```bash
sudo apt-get install gcc pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev liblzma5 python3
go mod download
go run ./cmd/downgrader
```

Build the online binary:

```bash
./scripts/build.sh online
```

### Windows

Install Go and MSYS2's MinGW-w64 GCC toolchain. Put `gcc` and `windres` on `PATH`, then run in PowerShell:

```powershell
$env:CGO_ENABLED = "1"
$env:CC = "gcc"
$env:WINDRES = "windres"
go mod download
go run ./cmd/downgrader
.\scripts\build.ps1 online
```

Build outputs go to `dist/`. Windows builds also produce the Steam launcher, `gta-sa.exe`. For Linux-to-Windows cross-builds and AppImage packaging, see the [release workflow](../.github/workflows/build.yml) and [launcher build script](../scripts/build-launcher.sh).

### Offline builds

Download and validate the patch assets, then build:

```bash
go run ./cmd/patch-assets
./scripts/build.sh offline
```

On Windows, use `.\scripts\build.ps1 offline` for the second command. To import a local patch ZIP instead, run `go run ./cmd/patch-assets -archive "/path/to/Patches.zip"`. Allow several GiB of free disk space.

### Generate patch assets

Place clean game copies in these directories at the repository root.

| Directory | Edition |
| --- | --- |
| `SA_10US` | v1.0 US (Hoodlum), the downgrade target |
| `SA_RGL` | Classic Rockstar Games Launcher Global |
| `SA_STEAM` | NewSteam R2 Global |
| `SA_STEAM_GERMAN` | NewSteam R2 German, when generating Steam patches |

For RGL Global on its own, use `SA_RGL` and `SA_10US`. When `SA_STEAM` is present, the generator includes the supplied Steam editions in the same manifest. Run `./generate_patches.sh` on Linux or `.\generate_patches.ps1` on Windows. RGL patch generation requires Python 3.8 or later on `PATH`.

The generator writes to `Patches/`. In the app, choose **Tools → Select patches folder**, select that directory, then choose your RGL game folder. You can also launch from the repository root with `go run ./cmd/downgrader -patches Patches`. The game files and generated patches are ignored by Git.

### Checks

```bash
go test -tags ci -race ./...
go vet -tags ci ./...
```

The `ci` tag uses Fyne's headless driver; do not use it for desktop release builds.

Actions caches only Go module downloads. Compiled objects, including embedded offline patch data, stay on the temporary runner. Only default-branch runs save the shared module cache; release tags and pull requests restore it without creating per-release copies.

See [Publishing releases](releasing.md) for versioning and release checks.

## App update sources

Implement `updater.Source` in `internal/updater` to supply a release tag and a compatible download for the installed build. The updater handles staging, integrity checks, and replacement. Select the source when initializing the window in `internal/ui/app.go`.

For packages updated by an external manager, add its install-marker check and update instructions to `packageManagers` in `internal/updater/installation.go`. Detection uses the resolved executable or AppImage directory and is also enforced before staging and replacement.
