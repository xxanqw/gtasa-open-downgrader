#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

channel=${1:-git}
: "${AUR_SSH_PRIVATE_KEY:?Set the Woodpecker AUR publishing secret}"
export GH_REPO=${CI_REPO:?Set CI_REPO}
export AUR_RELEASE_TAG=${CI_COMMIT_TAG:-}

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
chmod 0755 "$work"
if [[ "$channel" == git ]]; then
    fetch_options=(--tags origin)
    if [[ $(git rev-parse --is-shallow-repository) == true ]]; then
        fetch_options=(--unshallow "${fetch_options[@]}")
    fi
    git fetch "${fetch_options[@]}"
fi
bash scripts/publish-aur.sh prepare "$channel" "$work/recipe"

useradd --no-create-home package-builder
runuser -u package-builder -- env BUILDDIR=/tmp SRCDEST=/tmp PKGDEST=/tmp SRCPKGDEST=/tmp LOGDEST=/tmp \
    bash -c 'cd "$1" && makepkg --printsrcinfo' _ "$work/recipe" > "$work/generated.srcinfo"
diff -u "$work/recipe/.SRCINFO" "$work/generated.srcinfo"

umask 077
printf '%s\n' "$AUR_SSH_PRIVATE_KEY" > "$work/key"
unset AUR_SSH_PRIVATE_KEY
printf '%s\n' 'aur.archlinux.org ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEuBKrPzbawxA/k2g6NcyV5jmqwJ2s+zpgZGZ7tpLIcN' > "$work/known_hosts"
export GIT_SSH_COMMAND="ssh -F /dev/null -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=yes -o GlobalKnownHostsFile=/dev/null -o UserKnownHostsFile='$work/known_hosts' -i '$work/key'"
bash scripts/publish-aur.sh push "$channel" "$work/recipe"
