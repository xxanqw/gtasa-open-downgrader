# Publishing releases

Development and stable releases use `main`. The `v0.2.3` branch preserves the final Python implementation. Release tags are immutable; do not move an existing tag or replace its published binaries.

## Downgrader

1. Update the default version in `internal/updater/updater.go`, `scripts/build.sh`, `scripts/build.ps1`, and `FyneApp.toml`.
2. Write `docs/releases/vX.Y.Z.md`, complete [the checks](development.md#checks), and merge into `main`.
3. Push the matching `vX.Y.Z` tag. Woodpecker runs native Windows checks, then validates the official patches and builds Windows and Linux online/offline distributions, the AppImage runtime source bundle, the x86-64 Arch package, notices, and checksums on Linux.
4. Wait for every build and publishing job to succeed. A stable `vX.Y.Z` release becomes GitHub's Latest release. The workflow refreshes the README's Download section and Arch package link after publication. Tags such as `vX.Y.Z-rc.N` remain prereleases and never become Latest.
5. Verify all release assets and both managed update channels. Refresh the update server's pinned release snapshot after publication.

### Patch bundle updates

Generate a single `Patches_v2.1.zip` that includes all previously published editions. Give each new bundle a distinct `release_id` in `Patches/manifest.json` while its schema remains compatible with version `2.1`.

Replace the archive at the combined share `/s/uDddg836rL`. Select **Read release ID from ZIP manifest** and set the public release ID override to `od_new`. v0.3.2 downloads the original Steam-only archive from `/s/ARC9NX3rm5` and verifies its fixed SHA-256.

Verify that `/s/uDddg836rL/release` returns `release_id: od_new`, the distinct `manifest_release_id`, version `2.1`, archive SHA-256, size, and download URL. The downgrader checks that endpoint at startup and verifies the new archive before switching to it.

### AppImage runtime

`AppImage-runtime-source.tar.gz` accompanies both Linux AppImages and is listed in `SHA256SUMS`. It contains the patched libfuse source, the runtime and its other library sources, and a Docker build recipe with instructions for replacing the runtime in an AppImage. When changing the pinned runtime in `scripts/package-appimage-runtime.sh`, update the matching sources and verify the rebuild using the instructions inside the bundle.

### Arch Linux and AUR

The workflow publishes three Arch assets. The `.pkg.tar.gz` archive installs with `pacman -U`. The `.src.tar.gz` archive contains the AUR-ready `PKGBUILD` and `.SRCINFO`. Its checksum-pinned source is the `gtasa-open-downgrader-linux-x86_64.tar.gz` payload from the same release.

For a local build on Arch, build the online Linux binary and the bundled launcher first, then package them from `dist/`.

```sh
export VERSION=vX.Y.Z
bash scripts/build.sh online
bash scripts/build-launcher.sh
bash scripts/arch-package.sh "$VERSION"
```

The local archives are written to `dist/arch/`. After a stable GitHub release is published, the release workflow verifies the Arch source payload and syncs its recipe to `gtasa-open-downgrader-bin`. Users can install it with `yay -S gtasa-open-downgrader-bin`.

After the Go checks pass for a push to `main`, the workflow updates `gtasa-open-downgrader-git` with the checked commit's revision count and short hash. The recipe builds both the downgrader and bundled launcher from `main`. After editing the recipe in `packaging/arch/gtasa-open-downgrader-git/`, run `makepkg --printsrcinfo > .SRCINFO` in that directory. Users can check for upstream commits with `yay -Syu --devel`.

Set up a dedicated SSH key for an AUR account authorized to publish both packages. Add its public key to the account's SSH keys and save its private key as the Woodpecker repository secret `aur_ssh_private_key`, available for pushes, tags, and manual runs. [AUR authentication](https://wiki.archlinux.org/title/AUR_submission_guidelines#Authentication)

In Woodpecker, run the **aur** workflow manually on `main`. Set `AUR_CHANNEL` to `git` to sync the current recipe or `bin` to sync the latest stable release. The default is `git`. An unchanged recipe produces no commit.

### Windows and Scoop

The tagged release includes `gtasa-open-downgrader-windows-scoop.zip` with the online Windows x64 app, matching Steam launcher, and license notices. After the first stable release with this bundle, the [Scoop bucket](https://github.com/xxanqw/scoop-bucket) adds the manifest on its next Excavator run. Excavator runs daily at 03:20 UTC and can be run manually for an immediate update. It uses the stable release and its SHA-256 checksum.

## Steam launcher

Launcher versions are independent positive integers in `internal/launcherversion/VERSION`.

1. For a new launcher build, increment that integer and write `docs/releases/launcher-N.md`.
2. Merge into `main`, then push the matching `launcher-N` tag.
3. The workflow publishes `gta-sa.exe`, third-party notices, and checksums as a **stable** release with **`make_latest: false`**. It never replaces the repository's Latest downgrader release.
4. Verify `/api/v1/launcher/latest` reports the integer version and matching checksum, and `/api/v1/releases/latest` still reports the stable downgrader.

Launcher v4 was initially published as a prerelease. Promoting it changes its release metadata and notes; its existing tag and artifacts remain intact. Future launcher tags publish stable automatically.

## Storage and validation

Release files and validated patches stay in the Linux workflow's temporary workspace. The workflow uploads the distributable files and `SHA256SUMS` directly to a GitHub Release. Woodpecker removes the workspace when the workflow ends.

To test a release build, run the **release** workflow manually with `RELEASE_TEST_TAG` set to a version such as `v0.3.3` or `launcher-5`. The workflow runs the native Windows checks, builds the packages on Linux, and verifies the checksums. Publication runs on tag events.

Set `github_release_token` as a Woodpecker repository secret for tag and manual events. Use a token scoped to this repository with Contents read and write access for releases and README updates.

The `ci` build tag is only for headless tests. Release builds use the desktop driver. No game files, generated patches, private logs, temporary screenshots, or local build products belong in commits.
