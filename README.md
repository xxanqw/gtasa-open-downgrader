# GTA SA Open Downgrader

Downgrade GTA San Andreas, install community fixes, and manage multiplayer clients on Windows and Linux.

[![Latest stable release](https://img.shields.io/github/v/release/xxanqw/gtasa-open-downgrader?filter=v%2A&sort=semver&label=Latest%20release)](https://github.com/xxanqw/gtasa-open-downgrader/releases/latest)
[![AUR stable package version](https://img.shields.io/aur/version/gtasa-open-downgrader-bin?label=AUR%20stable&logo=archlinux)](https://aur.archlinux.org/packages/gtasa-open-downgrader-bin)
[![AUR development package version](https://img.shields.io/aur/version/gtasa-open-downgrader-git?label=AUR%20git&logo=archlinux)](https://aur.archlinux.org/packages/gtasa-open-downgrader-git)
[![Scoop package version](https://img.shields.io/scoop/v/gtasa-open-downgrader?bucket=https%3A%2F%2Fgithub.com%2Fxxanqw%2Fscoop-bucket&label=Scoop)](https://github.com/xxanqw/scoop-bucket/blob/main/bucket/gtasa-open-downgrader.json)

Downgrade NewSteam R2 Global, NewSteam R2 German, and classic Rockstar Games Launcher Global to v1.0 US (Hoodlum). The published patch archive covers Steam. [Generate patches locally](docs/development.md#generate-patch-assets) for Rockstar Games Launcher Global.

## Download

**v0.3.2** · [Release notes](docs/releases/v0.3.2.md)

| Platform | Online | Offline |
| --- | --- | --- |
| Windows x64 | [Online EXE](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.2/gtasa-open-downgrader-windows.exe) | [Offline EXE](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.2/gtasa-open-downgrader-windows-offline.exe) |
| Linux x64 | [Online AppImage](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.2/gtasa-open-downgrader-linux.AppImage) | [Offline AppImage](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.2/gtasa-open-downgrader-linux-offline.AppImage) |

Offline builds include patches. Mods, multiplayer clients, and updates still need internet access.

[Download Steam launcher v5 (`gta-sa.exe`)](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/launcher-5/gta-sa.exe)

## Package managers

### Linux

| Package manager | Install | Update |
| --- | --- | --- |
| AM | `am -i gtasa-open-downgrader` | `am -u gtasa-open-downgrader` |
| AppMan | `appman -i gtasa-open-downgrader` | `appman -u gtasa-open-downgrader` |
| pacman | [Download the Arch package](https://github.com/xxanqw/gtasa-open-downgrader/releases/download/v0.3.2/gtasa-open-downgrader-bin-0.3.2-1-x86_64.pkg.tar.gz), then run `sudo pacman -U <package-file>` | `sudo pacman -U <newer-package-file>` |
| AUR (stable) | `yay -S gtasa-open-downgrader-bin` | `yay -Syu` |
| AUR (development) | `yay -S gtasa-open-downgrader-git` | `yay -Syu --devel` |

### Windows (Scoop)

```powershell
scoop bucket add xxanqw https://github.com/xxanqw/scoop-bucket
scoop install xxanqw/gtasa-open-downgrader
```

```powershell
scoop update gtasa-open-downgrader
```

## Quick start

1. Close GTA and back up customized files and saves.
2. Choose the game folder and install or import patches if prompted.
3. Review the downgrade, apply it, and let verification finish.
4. Open **Mods** or **Multiplayer** to set up your game.

On Linux, make the AppImage executable before opening it. If FUSE is unavailable, launch with `--appimage-extract-and-run`.

Originals are kept in `backups/`. **Recovery** can restore them; cancelling an operation does not undo completed changes. ShareMods downloads require manual confirmation in your browser. Linux multiplayer support is experimental.

## Screenshots

<table>
  <tr>
    <td width="50%"><a href="docs/screenshots/game.png"><img src="docs/screenshots/game.png" alt="Game file verification showing downgraded files" width="100%" /></a></td>
    <td width="50%"><a href="docs/screenshots/mods.png"><img src="docs/screenshots/mods.png" alt="Compact mod list with installed versions and expandable details" width="100%" /></a></td>
  </tr>
  <tr>
    <td width="50%"><a href="docs/screenshots/multiplayer.png"><img src="docs/screenshots/multiplayer.png" alt="Multiplayer client management and Steam launcher" width="100%" /></a></td>
    <td width="50%"><a href="docs/screenshots/about.png"><img src="docs/screenshots/about.png" alt="About screen with project information and licenses" width="100%" /></a></td>
  </tr>
</table>

## Guides

- [Usage, mods, multiplayer, and recovery](docs/usage.md)
- [Troubleshooting and sharing logs](docs/troubleshooting.md)
- [Build from source](docs/development.md)
- [Publishing releases](docs/releasing.md)

Found a problem? Choose **Log → I'm creating an issue on GitHub**, or [open an issue](https://github.com/xxanqw/gtasa-open-downgrader/issues).

The previous Python release is preserved on the [`v0.2.3` branch](https://github.com/xxanqw/gtasa-open-downgrader/tree/v0.2.3).

## License

Original code is licensed under [MIT](LICENSE). Third-party components retain their own terms; see [notices and source availability](internal/licenses/NOTICES.txt) and [distribution qualifications](internal/licenses/scope.txt), also available through **About → Licenses**.

## Star History

<a href="https://www.star-history.com/?repos=xxanqw%2Fgtasa-open-downgrader&type=timeline&logscale=&releases=&legend=bottom-right">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=xxanqw/gtasa-open-downgrader&type=timeline&theme=dark&legend=bottom-right" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=xxanqw/gtasa-open-downgrader&type=timeline&legend=bottom-right" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=xxanqw/gtasa-open-downgrader&type=timeline&legend=bottom-right" />
 </picture>
</a>
