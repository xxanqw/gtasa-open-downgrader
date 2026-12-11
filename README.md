# GTA SA Open Downgrader

Downgrade classic GTA San Andreas files on Windows, Linux, and macOS. Install community fixes and manage multiplayer clients on all three platforms.

[![Woodpecker CI pipeline status](https://ci.xxanqw.me/api/badges/1/status.svg?branch=main)](https://ci.xxanqw.me/repos/1/branches/main)
[![Latest stable release](https://img.shields.io/github/v/release/xxanqw/gtasa-open-downgrader?filter=v%2A&sort=semver&label=Latest%20release)](https://github.com/xxanqw/gtasa-open-downgrader/releases/latest)
[![AUR stable package version](https://img.shields.io/aur/version/gtasa-open-downgrader-bin?label=AUR%20stable&logo=archlinux)](https://aur.archlinux.org/packages/gtasa-open-downgrader-bin)
[![AUR development package version](https://img.shields.io/aur/version/gtasa-open-downgrader-git?label=AUR%20git&logo=archlinux)](https://aur.archlinux.org/packages/gtasa-open-downgrader-git)
[![Scoop package version](https://img.shields.io/scoop/v/gtasa-open-downgrader?bucket=https%3A%2F%2Fgithub.com%2Fxxanqw%2Fscoop-bucket&label=Scoop)](https://github.com/xxanqw/scoop-bucket/blob/main/bucket/gtasa-open-downgrader.json)

## Supported editions

Starting with v0.3.3, the downgrader supports these editions on Windows and Linux. The downgrade target is **v1.0 US (Hoodlum)**.

<div align="center">

| Store | Source edition |
| --- | --- |
| Steam | NewSteam R2 (Global) |
| Steam | NewSteam R2 (German) |
| Rockstar Games Launcher | Classic San Andreas (Global) |

</div>

## Download

**Stable release v0.3.3** · [Release notes](docs/releases/v0.3.3.md)

<div align="center">

| Platform | Online | Offline |
| --- | --- | --- |
| Windows x64 | [Online EXE](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.3/gtasa-open-downgrader-windows.exe) | [Offline EXE](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.3/gtasa-open-downgrader-windows-offline.exe) |
| Linux x64 | [Online AppImage](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.3/gtasa-open-downgrader-linux.AppImage) | [Offline AppImage](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.3/gtasa-open-downgrader-linux-offline.AppImage) |

</div>

Offline builds include patches. Mods, multiplayer clients, and updates still need internet access.

On Linux, make the AppImage executable before opening it. If FUSE is unavailable, run it with `--appimage-extract-and-run`.

The macOS Universal 2 app builds from source for macOS 15.0 Sequoia or later. It finds classic San Andreas installations registered by Rockstar Games Launcher in CrossOver. After downgrading, play the Rockstar copy in CrossOver or save a launcher that appears in CrossOver. You can also choose a writable PC game folder containing `gta_sa.exe` or `gta-sa.exe`. The Multiplayer tab runs SA-MP, open.mp and MTA in a selected CrossOver bottle. Steam/Proton launch options are available on Linux. Mods and the 4GB patch target the Windows game. [macOS build instructions](docs/development.md#macos)

## Quick start

1. Close GTA and back up your saves and customized files.
2. Open the downgrader and choose your game folder.
3. If prompted, choose **Install patches**. To use a local archive, import it from **Tools**. [Combined patch archive for v0.3.3 and newer](https://files.xxanqw.me/s/uDddg836rL)

### Steam

Choose **Review downgrade**, confirm the changes, and wait for verification. The downgrader saves original files in `backups/`. Use **Recovery** to restore them. Cancelling stops further work. Completed changes stay in place.

### Rockstar Games Launcher

Starting with v0.3.3, choose **Create moddable copy** and review the destination. After verification, use **Play GTA** on Windows or Linux. Keep the original folder for Rockstar Games Launcher, where a required update can replace downgraded files. [Rockstar setup and Wine prefixes](docs/usage.md#rockstar-games-launcher)

### Mods and multiplayer

Once verification finishes, open **Mods** or **Multiplayer**. ShareMods downloads require confirmation in your browser. Multiplayer support on Linux and macOS is experimental. [Mods guide](docs/usage.md#mods) · [Multiplayer and Steam Deck guide](docs/usage.md#multiplayer-and-steam-deck) · [Steam launcher v5 (`gta-sa.exe`)](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/launcher-5/gta-sa.exe)

## Package managers

### Linux

#### AM

```bash
am -i gtasa-open-downgrader
```

#### AppMan

```bash
appman -i gtasa-open-downgrader
```

#### pacman

Download the package, then replace `<package-file>` with its path. [Arch package](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.3/gtasa-open-downgrader-bin-0.3.3-1-x86_64.pkg.tar.gz)

```bash
sudo pacman -U <package-file>
```

#### AUR (stable)

```bash
yay -S gtasa-open-downgrader-bin
```

#### AUR (development)

```bash
yay -S gtasa-open-downgrader-git
```

### Windows (Scoop)

```bash
scoop bucket add xxanqw https://github.com/xxanqw/scoop-bucket
scoop install xxanqw/gtasa-open-downgrader
```

## Screenshots

<table align="center">
  <tr>
    <td width="50%"><a href="docs/screenshots/game.png"><img src="docs/screenshots/game.png" alt="Game file verification showing downgraded files" width="100%" /></a></td>
    <td width="50%"><a href="docs/screenshots/mods.png"><img src="docs/screenshots/mods.png" alt="Compact mod list with installed versions and expandable details" width="100%" /></a></td>
  </tr>
  <tr>
    <td width="50%"><a href="docs/screenshots/multiplayer.png"><img src="docs/screenshots/multiplayer.png" alt="Multiplayer client management and Steam launcher" width="100%" /></a></td>
    <td width="50%"><a href="docs/screenshots/about.png"><img src="docs/screenshots/about.png" alt="About screen with project information and licenses" width="100%" /></a></td>
  </tr>
</table>

## Help

- [Usage, mods, multiplayer, and recovery](docs/usage.md)
- [Troubleshooting and sharing logs](docs/troubleshooting.md)
- [Report an issue](https://github.com/xxanqw/gtasa-open-downgrader/issues) or choose **Log → I'm creating an issue on GitHub** in the app.

## Development

- [Build from source](docs/development.md)
- [Generate patches locally](docs/development.md#generate-patch-assets)
- [Publishing releases](docs/releasing.md)

The previous Python release is preserved on the [`v0.2.3` branch](https://github.com/xxanqw/gtasa-open-downgrader/tree/v0.2.3).

## License

The original code is licensed under [MIT](LICENSE). Third-party terms are available through **About → Licenses**. [Notices and source availability](internal/licenses/NOTICES.txt) · [Distribution qualifications](internal/licenses/scope.txt)

## Star History

<a href="https://www.star-history.com/?repos=xxanqw%2Fgtasa-open-downgrader&type=timeline&logscale=&releases=&legend=bottom-right">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=xxanqw/gtasa-open-downgrader&type=timeline&theme=dark&legend=bottom-right" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=xxanqw/gtasa-open-downgrader&type=timeline&legend=bottom-right" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=xxanqw/gtasa-open-downgrader&type=timeline&legend=bottom-right" />
 </picture>
</a>
