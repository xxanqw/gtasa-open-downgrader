#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 3 || ( $1 != prepare && $1 != push ) || ( $2 != bin && $2 != git ) ]]; then
  echo 'Usage: bash scripts/publish-aur.sh {prepare|push} {bin|git} RECIPE_DIR' >&2
  exit 2
fi

operation=$1
channel=$2
recipe=$3
pkgbase="gtasa-open-downgrader-$channel"
root=$(cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

prepare_bin() {
  local tag version archive source checksum payload
  : "${GH_REPO:?Set GH_REPO}"
  tag=${AUR_RELEASE_TAG:-}
  if [[ -z "$tag" ]]; then
    tag=$(gh api "repos/$GH_REPO/releases/latest" --jq .tag_name)
  fi
  if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "A stable downgrader release tag is required (found $tag)." >&2
    return 1
  fi
  version=${tag#v}
  gh release download "$tag" --repo "$GH_REPO" --pattern "$pkgbase-$version-*.src.tar.gz" --dir "$work"
  local archives=("$work/$pkgbase-$version-"*.src.tar.gz)
  if [[ ${#archives[@]} != 1 || ! -f ${archives[0]} ]]; then
    echo "Expected one $pkgbase recipe archive for $tag." >&2
    return 1
  fi
  archive=${archives[0]}
  tar -xOzf "$archive" "$pkgbase/PKGBUILD" > "$recipe/PKGBUILD"
  tar -xOzf "$archive" "$pkgbase/.SRCINFO" | sed '/^#/d' > "$recipe/.SRCINFO"

  payload=gtasa-open-downgrader-linux-x86_64.tar.gz
  source="https://github.com/$GH_REPO/releases/download/$tag/$payload"
  if [[ $(awk '$1 == "pkgver" {print $3}' "$recipe/.SRCINFO") != "$version" ||
        $(awk '$1 == "source" {sub(/^.*::/, "", $3); print $3}' "$recipe/.SRCINFO") != "$source" ]]; then
    echo "The recipe metadata does not reference the $tag release payload." >&2
    return 1
  fi
  checksum=$(awk '$1 == "sha256sums" {print $3}' "$recipe/.SRCINFO")
  if [[ ! "$checksum" =~ ^[a-f0-9]{64}$ ]]; then
    echo 'The binary package recipe must pin the payload SHA-256.' >&2
    return 1
  fi
  curl --fail --show-error --silent --location --retry 3 --retry-all-errors --output "$work/$payload" "$source"
  printf '%s  %s\n' "$checksum" "$work/$payload" | sha256sum --check
}

recipe_version() {
  awk '$1 == "pkgver" {version = $3} $1 == "pkgrel" {release = $3}
       END {if (version && release) print version "-" release}' "$1"
}

if [[ "$operation" == prepare ]]; then
  mkdir -p "$recipe"
  if [[ "$channel" == bin ]]; then
    prepare_bin
  else
    install -m644 "$root/packaging/arch/$pkgbase/"{PKGBUILD,.SRCINFO} "$recipe/"
    ln -s "$root" "$work/gtasa-open-downgrader"
    version=$(
      srcdir=$work
      source "$recipe/PKGBUILD"
      pkgver
    )
    if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.r[0-9]+\.g[0-9a-f]{7,}$ ]]; then
      echo "Invalid development package version: $version" >&2
      exit 1
    fi
    sed -i "s/^pkgver=.*/pkgver=$version/" "$recipe/PKGBUILD"
    sed -i "s/^\([[:space:]]*pkgver = \).*/\1$version/" "$recipe/.SRCINFO"
  fi
  install -m644 "$root/LICENSE" "$recipe/"
  exit 0
fi

if ! grep -Fxq "pkgbase = $pkgbase" "$recipe/.SRCINFO"; then
  echo "The recipe does not describe $pkgbase." >&2
  exit 1
fi
checkout="$work/checkout"
git -c init.defaultBranch=master clone "ssh://aur@aur.archlinux.org/$pkgbase.git" "$checkout"
if [[ -f "$checkout/.SRCINFO" ]]; then
  current=$(recipe_version "$checkout/.SRCINFO")
  candidate=$(recipe_version "$recipe/.SRCINFO")
  if [[ -n "$current" && $(printf '%s\n' "$current" "$candidate" | sort -V | tail -n 1) != "$candidate" ]]; then
    echo "Keeping newer AUR version $current over $candidate."
    exit 0
  fi
fi
install -m644 "$recipe/"{PKGBUILD,.SRCINFO,LICENSE} "$checkout/"
git -C "$checkout" add -- PKGBUILD .SRCINFO LICENSE
if git -C "$checkout" diff --cached --quiet; then
  echo "$pkgbase is already up to date."
  exit 0
fi
git -C "$checkout" -c user.name='github-actions[bot]' \
  -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
  commit -m "Update $pkgbase packaging"
git -C "$checkout" push origin HEAD:refs/heads/master
