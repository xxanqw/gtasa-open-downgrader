#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tag=${1:-}
# Arch pkgver cannot contain a hyphen. The pre suffix sorts before the stable version.
if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-([0-9A-Za-z]+([.-][0-9A-Za-z]+)*))?$ ]]; then
  echo 'Usage: bash scripts/arch-package.sh vX.Y.Z[-rc.N]' >&2
  exit 2
fi
pkgver="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.${BASH_REMATCH[3]}"
if [[ -n ${BASH_REMATCH[5]:-} ]]; then
  prerelease=${BASH_REMATCH[5]}
  pkgver+="pre.${prerelease//-/.}"
fi

mkdir -p build dist/arch
work=$(mktemp -d "$root/build/arch.XXXXXX")
trap 'rm -rf -- "$work"' EXIT
payload="$work/payload/gtasa-open-downgrader"
mkdir -p "$work/recipe" "$work/packages"
install -D -m755 -t "$payload/dist" dist/gtasa-open-downgrader-linux dist/gta-sa.exe
install -m644 dist/THIRD-PARTY-NOTICES.zip "$payload/dist/"
install -m644 LICENSE "$payload/"
install -Dm644 internal/assets/icon.png "$payload/internal/assets/icon.png"
install -D -m644 -t "$payload/packaging/arch" \
  packaging/arch/install-package.sh packaging/arch/me.xxanqw.gtasa-open-downgrader.desktop

asset=gtasa-open-downgrader-linux-x86_64.tar.gz
source="gtasa-open-downgrader-${pkgver}-linux-x86_64.tar.gz"
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -C "$work/payload" -cf - gtasa-open-downgrader \
  | gzip -n > "$work/recipe/$source"
checksum=$(sha256sum "$work/recipe/$source")
sed -e "s/@PKGVER@/$pkgver/g" -e "s/@TAG@/$tag/g" -e "s/@SHA256@/${checksum%% *}/g" \
  packaging/arch/PKGBUILD.in > "$work/recipe/PKGBUILD"

(
  cd "$work/recipe"
  export BUILDDIR="$work/build" SRCDEST="$PWD" PKGDEST="$work/packages" SRCPKGDEST="$work/packages"
  export PKGEXT=.pkg.tar.gz SRCEXT=.src.tar.gz
  # The input binary is already built. The runtime dependencies are recorded in the package.
  makepkg --nodeps --nosign
  makepkg --source --nosign
)
install -m644 "$work/recipe/$source" "$root/dist/arch/$asset"
install -m644 "$work/packages/"*.pkg.tar.gz "$work/packages/"*.src.tar.gz "$root/dist/arch/"
