#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 ]]; then
    echo 'Usage: bash scripts/package-appimage-runtime.sh OUTPUT_DIRECTORY' >&2
    exit 2
fi

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
mkdir -p -- "$1"
output=$(cd -- "$1" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
bundle="$work/AppImage-runtime-source"
mkdir "$bundle"

release=20251108
commit=dd6cebedcbddde9c82f89b011e8e1d40b6e43868

download() {
    local file=$1 sha256=$2 url=$3
    curl --fail --silent --show-error --location --retry 3 --output "$work/$file" "$url"
    printf '%s  %s\n' "$sha256" "$work/$file" | sha256sum --check
}

source_tree() {
    local name=$1 sha256=$2 url=$3
    download "$name.tar" "$sha256" "$url"
    mkdir "$bundle/$name"
    tar -xf "$work/$name.tar" --strip-components=1 -C "$bundle/$name"
}

download runtime-x86_64 2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d \
    "https://github.com/AppImage/type2-runtime/releases/download/$release/runtime-x86_64"
source_tree type2-runtime f5fec23be76e50e2445ed2d018bac49b367490fc483c62c4637e99ec705d27ba \
    "https://codeload.github.com/AppImage/type2-runtime/tar.gz/$commit"
source_tree libfuse 70589cfd5e1cff7ccd6ac91c86c01be340b227285c5e200baa284e401eea2ca0 \
    https://github.com/libfuse/libfuse/releases/download/fuse-3.15.0/fuse-3.15.0.tar.xz
source_tree squashfuse db0238c5981dabbd80ee09ae15387f390091668ca060a7bc38047912491443d3 \
    https://codeload.github.com/vasi/squashfuse/tar.gz/refs/tags/0.5.2
source_tree zstd 30f35f71c1203369dc979ecde0400ffea93c27391bfd2ac5a9715d2173d92ff7 \
    https://codeload.github.com/facebook/zstd/tar.gz/refs/tags/v1.5.6
source_tree zlib 17e88863f3600672ab49182f217281b6fc4d3c762bde361935e436a95214d05c \
    https://codeload.github.com/madler/zlib/tar.gz/refs/tags/v1.3.1
source_tree mimalloc 0eed39319f139afde8515010ff59baf24de9e47ea316a315398e8027d198202d \
    https://codeload.github.com/microsoft/mimalloc/tar.gz/refs/tags/v2.1.7

patch --directory "$bundle/libfuse" -p1 < "$bundle/type2-runtime/patches/libfuse/mount.c.diff"
printf 'https://github.com/AppImage/type2-runtime/commit/%.7s\n' "$commit" > "$bundle/type2-runtime/src/runtime/version"
cp "$root/packaging/appimage/"{Dockerfile,README.md} "$bundle/"

tar -C "$work" -czf "$output/AppImage-runtime-source.tar.gz" AppImage-runtime-source
install -m 0755 "$work/runtime-x86_64" "$output/runtime-x86_64"
