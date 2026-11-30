# Rebuild the AppImage runtime

This archive contains the source for the x86-64 AppImage runtime shipped in both Linux AppImages. The runtime is AppImage type2-runtime release `20251108` (commit `dd6cebedcbddde9c82f89b011e8e1d40b6e43868`). The archive includes libfuse 3.15.0 with the upstream `mount.c.diff` patch already applied, squashfuse 0.5.2, zstd 1.5.6, zlib 1.3.1, mimalloc 2.1.7, and their license files. The build uses Alpine 3.21 for the compiler, musl, and build tools.

To relink with your own changes, edit the files in `libfuse/`. From the extracted archive directory, build with Docker and BuildKit on x86-64 Linux.

```sh
docker build --platform linux/amd64 --output type=local,dest=out .
```

To use the rebuilt runtime, copy the original AppImage's SquashFS payload after the new runtime. Change `appimage` to point to either downloaded AppImage.

```sh
appimage=../gtasa-open-downgrader-linux.AppImage
chmod +x "$appimage"
offset=$("$appimage" --appimage-offset)
cat out/runtime-x86_64 > downgrader-relinked.AppImage
tail -c "+$((offset + 1))" -- "$appimage" >> downgrader-relinked.AppImage
chmod +x downgrader-relinked.AppImage
./downgrader-relinked.AppImage --appimage-extract-and-run --version
```
