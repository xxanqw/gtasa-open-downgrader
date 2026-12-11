#!/usr/bin/env bash
# Invoked by scripts/build.sh after validating patch assets and licenses.
set -euo pipefail

name=$1
version=$2
tags=$3
flags=$4
if [[ ! "$version" =~ ^v?([0-9]+\.[0-9]+\.[0-9]+)([-+][0-9A-Za-z.+-]+)?$ ]]; then
  echo 'Invalid VERSION for the macOS bundle. Use a semantic version such as v0.3.3.' >&2
  exit 2
fi
bundle_version=${BASH_REMATCH[1]}

export MACOSX_DEPLOYMENT_TARGET=15.0
export GOMAXPROCS=${GOMAXPROCS:-2}
jobs=${BUILD_JOBS:-2}
clang=$(xcrun --find clang)
sdk=$(xcrun --sdk macosx --show-sdk-path)
export SDKROOT="$sdk"
deployment_flag="-mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"

mkdir -p build dist
work=$(mktemp -d "$PWD/build/macos.XXXXXX")
trap 'rm -rf "$work"' EXIT
app="$work/GTA SA Open Downgrader.app"
contents="$app/Contents"
mkdir -p "$contents"/{MacOS,Helpers,Resources}

xdelta_commit=7508fd2a823443b1f0173ca361620f21d62a7d37 # release3_1_apl (Apache-2.0)
xdelta_sha256=e5aa66a79eab43e85597f54a15dce699488a301535afd264e30432cc076ad218
xz_version=5.8.5
xz_sha256=7393bd41ebac79c9817547f27b599a55db5574978f5902453f5a9e6665fec789
download_source() {
  local url=$1 archive=$2 sha256=$3
  curl --fail --location --retry 3 --silent --show-error -o "$work/$archive" "$url"
  (cd "$work" && echo "$sha256  $archive" | shasum -a 256 --check --status)
  tar -xzf "$work/$archive" -C "$work"
}
download_source "https://codeload.github.com/jmacd/xdelta/tar.gz/$xdelta_commit" xdelta.tar.gz "$xdelta_sha256"
download_source "https://github.com/tukaani-project/xz/releases/download/v$xz_version/xz-$xz_version.tar.gz" xz.tar.gz "$xz_sha256"
xdelta="$work/xdelta-$xdelta_commit/xdelta3"
xz="$work/xz-$xz_version"

for arch in arm64 x86_64; do
  echo "Building macOS $arch"
  goarch=$arch
  if [[ "$arch" == x86_64 ]]; then goarch=amd64; fi
  GOOS=darwin GOARCH=$goarch GOAMD64=v1 GOARM64=v8.0 CGO_ENABLED=1 CC="$clang" \
    CGO_CFLAGS="-O2 -g $deployment_flag" CGO_LDFLAGS="-O2 -g $deployment_flag" \
    go build -p "$jobs" -trimpath -buildvcs=false -tags "$tags" -ldflags "$flags" \
    -o "$work/downgrader-$arch" ./cmd/downgrader

  # Build a static liblzma per slice so the helper only needs macOS system libraries.
  mkdir "$work/xz-$arch"
  (
    cd "$work/xz-$arch"
    if ! CC="$clang" CFLAGS="-O2 -arch $arch $deployment_flag" "$xz/configure" \
      --build="$("$xz/build-aux/config.guess")" --host="$arch-apple-darwin" \
      --disable-shared --enable-static --disable-nls --disable-doc \
      --disable-xz --disable-xzdec --disable-lzmadec --disable-lzmainfo --disable-scripts > configure.log 2>&1; then
      cat configure.log >&2
      exit 1
    fi
    if ! make -j"$jobs" -C src/liblzma > build.log 2>&1; then
      tail -60 build.log >&2
      exit 1
    fi
  )

  # Both Darwin slices use the same LP64 data model. Keep the upstream secondary
  # compressors, including LZMA, for compatibility with existing VCDIFF patches.
  "$clang" -arch "$arch" "$deployment_flag" -O2 -std=gnu11 -include assert.h \
    -DSIZEOF_SIZE_T=8 -DSIZEOF_UNSIGNED_INT=4 -DSIZEOF_UNSIGNED_LONG=8 -DSIZEOF_UNSIGNED_LONG_LONG=8 \
    -DXD3_MAIN=1 -DSECONDARY_DJW=1 -DSECONDARY_FGK=1 -DHAVE_LZMA_H=1 \
    -I"$xz/src/liblzma/api" "$xdelta/xdelta3.c" "$work/xz-$arch/src/liblzma/.libs/liblzma.a" \
    -o "$work/xdelta3-$arch"
  xcrun strip -x "$work/xdelta3-$arch"
done

xcrun lipo -create "$work/downgrader-arm64" "$work/downgrader-x86_64" -output "$contents/MacOS/gtasa-open-downgrader"
xcrun lipo -create "$work/xdelta3-arm64" "$work/xdelta3-x86_64" -output "$contents/Helpers/xdelta3"

iconset="$work/AppIcon.iconset"
mkdir "$iconset"
for size in 16 32 128 256 512; do
  sips -z "$size" "$size" internal/assets/icon.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
  sips -z "$((size * 2))" "$((size * 2))" internal/assets/icon.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns -o "$contents/Resources/AppIcon.icns" "$iconset"
cp dist/THIRD-PARTY-NOTICES.zip "$contents/Resources/"

python3 - "$contents/Info.plist" "$bundle_version" "$MACOSX_DEPLOYMENT_TARGET" <<'PY'
import plistlib
import sys

path, version, minimum = sys.argv[1:]
with open(path, "wb") as file:
    plistlib.dump({
        "CFBundleDisplayName": "GTA SA Open Downgrader",
        "CFBundleExecutable": "gtasa-open-downgrader",
        "CFBundleIconFile": "AppIcon",
        "CFBundleIdentifier": "me.xxanqw.gtasa-open-downgrader",
        "CFBundleName": "GTA SA Open Downgrader",
        "CFBundlePackageType": "APPL",
        "CFBundleShortVersionString": version,
        "CFBundleVersion": version,
        "LSMinimumSystemVersion": minimum,
        "NSHighResolutionCapable": True,
    }, file)
PY

for executable in "$contents/MacOS/gtasa-open-downgrader" "$contents/Helpers/xdelta3"; do
  xcrun lipo "$executable" -verify_arch arm64 x86_64
  for arch in arm64 x86_64; do
    minos=$(xcrun vtool -arch "$arch" -show-build "$executable" | awk '$1 == "minos" { print $2 }')
    if [[ "$minos" != "$MACOSX_DEPLOYMENT_TARGET" ]]; then
      echo "Unexpected macOS deployment target for $(basename "$executable") ($arch): $minos" >&2
      exit 1
    fi
  done
done
codesign --force --sign - --timestamp=none "$contents/Helpers/xdelta3"
codesign --force --sign - --timestamp=none "$app"
codesign --verify --deep --strict "$app"

target="dist/$name.app"
rm -rf "$target"
mv "$app" "$target"
echo "Built $target"
