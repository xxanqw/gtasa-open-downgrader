# Using the downgrader

[Back to the project](../README.md)

## Downgrade your game

Close GTA and back up your saves and customized mod files before starting.

1. Choose your game folder. The app checks the executable to identify the installation; detected Steam installations are checked automatically.
2. Choose **Install patches** to get the hosted bundle, or use **Tools** to import a ZIP or select a `Patches/` folder. The app checks installed patches for updates at startup. Offline builds include a patch bundle. The game file check starts when the patches are ready. [Combined archive for v0.3.3 and newer](https://files.xxanqw.me/s/uDddg836rL) · [Steam-only archive for v0.3.2](https://files.xxanqw.me/s/ARC9NX3rm5) · [Generate patches locally](development.md#generate-patch-assets)
3. Choose **Review downgrade**, check the target folder, edition, affected files, and backup location, then confirm.
4. Let the verification scan finish. **Mods** and **Multiplayer** unlock once the target files are verified.

Original files are saved in `backups/` inside the game folder. Use **Recovery** to restore them. Cancelling stops further work but does not undo completed changes; an interruption warning remains visible after verification. Routine success is reported in the status bar, without a persistent banner. Restoring downgrade backups does not uninstall mods. Permanent user-data deletion in Recovery also deletes the gallery—copy your user-data folder somewhere safe first.

### Rockstar Games Launcher

Select the classic Rockstar Games Launcher installation. Install or import a v2.1 patch bundle that supports your Rockstar edition, then choose **Create moddable copy** and review the destination. After patching, the app selects the copy. Use **Open existing copy…** to reopen one. Keep using the source folder in Rockstar Games Launcher.

On Windows and Linux, choose **Play GTA** on Game. On Linux, open **Manage install** to see the Wine prefix, or change it in **Multiplayer → Wine prefix**. The app remembers the selection for the copy and uses it for **Play GTA** and multiplayer client setup.

On macOS, choose **Play in CrossOver** to start single-player in the original installation's bottle. Choose **Save CrossOver launcher** to add **GTA San Andreas (Downgraded)** in CrossOver. The shortcut runs Downgrader in the background to restore any files left over from an interrupted multiplayer session before starting GTA. Save the shortcut again if it was created by an earlier build or you move the app or the game folder.

Store the copy in a folder such as `~/Games` so CrossOver can read the executable and its supporting files. A launcher for a copy on the Desktop, in Documents, or in Downloads needs permission to read that folder. GTA also uses Documents for saved games.

On Windows and Linux, install the **Optional mode chooser** from Multiplayer to choose single-player or multiplayer at launch. **Multiplayer → Launch through Steam** has the shortcut instructions and Linux Proton launch options. Steam uses the shortcut's own compatibility prefix.

Open **Manage install** on Game to change folders, rescan, or inspect hashes. If the copy has usable pre-downgrade backups, **Tools → Advanced** can restore those files in the copy.

## Mods

The app offers ASI Loader, ModLoader, SilentPatch, Widescreen Fixes, Windowed Mode, Open Limit Adjuster, LOD Vegetation, Framerate Vigilante, GInput, SkyGFX, Project 2DFX, and optional interface, font, and translation packages.

Select rows in **Mods**, then use **Install** or **Update selected**. Selecting mods reveals **Reinstall**, **Remove**, and **Clear** directly in the header. Required dependencies are selected automatically and stay locked while needed. Expand a row with its chevron to view versions, requirements, download details, caveats, and the official source without leaving the list. The settings gear edits supported INI files. Keyboard users can select with Space or Enter and expand or collapse with the right and left arrows.

Mod removals are backed up under `backups/mods/`. Reinstallation can overwrite customized settings.

ShareMods downloads use one queue for the selected mods, including required helpers. Choose **Open remaining pages**, finish the ShareMods download steps in your browser, and save to the watched folder. Archives can finish in any order; shared packages are downloaded once. The app detects completed matching archives, checks reviewed package checksums where available, and starts installation automatically when all required archives are ready. Verified packages are cached for reuse, and your browser downloads are kept. Each row offers **Open page** and **Use existing archive…** for retrying or selecting an archive you already have. You can change the watched folder from the queue; start new downloads after changing folders. Cancel stops waiting, not the browser downloads. **Tools → Import mod archive** remains available for individual imports.

On macOS, the queue also detects a new matching folder when Safari unpacks a ZIP, such as `Framerate_Vigilante`. Packages with a reviewed checksum require the original archive. If Safari unpacks one of those, turn off **Open “safe” files after downloading** in Safari’s General settings and download the ZIP again. [Safari General settings](https://support.apple.com/guide/safari/change-general-settings-ibrw1072/mac)

## Multiplayer and Steam Deck

### macOS and CrossOver

Open **Multiplayer** after verifying the downgraded copy. Downgrader finds the original Rockstar installation's CrossOver bottle automatically. For a different bottle or a standalone game folder, choose **Choose bottle…** and select an existing bottle containing `cxbottle.conf` and `drive_c`. Downgrader remembers this choice for the game folder. **Use automatic** restores detection. **Play in CrossOver** and newly saved CrossOver shortcuts also use the selected bottle.

- **SA-MP** opens the download page. Choose the Windows client installer and use the GTA path shown by Downgrader. After installation, choose **Play**.
- **open.mp** installs a portable launcher and managed SA-MP clients in the bottle. Choose **Servers…** to search the server list or enter an address, port and nickname. The password is never saved. Use **Repair** if managed files are missing.
- **MTA** uses **Manage…** to install or select a version. The app verifies the installer signature and prepares missing fonts. Keep MTA in its own default folder and select the displayed Windows path for GTA. Turn off automatic launch at the end of setup, then choose **Play** in Multiplayer.

Close the client and game before changing files. Downgrader hides its window while the installer or client runs. It restores temporary changes when CrossOver finishes. macOS may request access to the game folder and Documents for saves. Multiplayer on macOS is experimental. Client compatibility and server anti-cheat requirements vary. The Linux serial validation helper is unavailable on macOS.

### Windows and Linux

Use **Multiplayer** to manage SA-MP, open.mp, MTA, and the optional Steam launcher. The launcher adds a mode chooser to Steam while keeping the real game executable intact. Use **Check updates** to download a verified launcher release, or **Remove & restore** to undo its installation. Close GTA and the launcher before updating. The launcher's **Settings** menu also offers an update check; installation is handled by the downgrader. **Launch this mode automatically next time** saves your mode. Future launches show a five-second countdown with **Choose another mode** as the safe default; choose it for a one-time bypass, or uncheck automatic launch to disable it.

On native Windows, installers that require administrator access open a UAC approval prompt; the downgrader itself stays unelevated. Finish or close an elevated installer before cancellation can complete.

On Linux and Steam Deck, Steam copies use the detected Proton prefix. open.mp uses a built-in server browser under Proton. Rockstar copies use the Wine prefix shown under **Multiplayer → Wine prefix** and run the Windows client installers there. If you cancel a Bottles setup, close its installer window to finish cancellation.

**Linux multiplayer support is experimental.** Server and anti-cheat compatibility is not guaranteed. MTA 1.6 is the default; MTA 1.7 is an opt-in development build. Keep their installation folders separate.

