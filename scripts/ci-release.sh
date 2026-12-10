#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

operation=${1:?Use build, arch, checksums, or publish}
tag=${CI_COMMIT_TAG:-${RELEASE_TEST_TAG:-}}
launcher_version=$(tr -d '\r\n' < internal/launcherversion/VERSION)
if [[ ! "$launcher_version" =~ ^[1-9][0-9]{0,19}$ ]]; then
    echo 'Invalid launcher VERSION file.' >&2
    exit 1
fi

prerelease=false
latest=false
if [[ "$tag" == "launcher-$launcher_version" ]]; then
    title="Steam launcher $launcher_version"
    assets=(gta-sa.exe THIRD-PARTY-NOTICES.zip)
elif [[ "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$ ]]; then
    title="GTA SA Open Downgrader $tag"
    if [[ "$tag" == *-* ]]; then prerelease=true; else latest=true; fi
    assets=(
        gtasa-open-downgrader-linux.AppImage
        gtasa-open-downgrader-linux-offline.AppImage
        AppImage-runtime-source.tar.gz
        gtasa-open-downgrader-linux-x86_64.tar.gz
        gtasa-open-downgrader-windows.exe
        gtasa-open-downgrader-windows-offline.exe
        gtasa-open-downgrader-windows-scoop.zip
        THIRD-PARTY-NOTICES.zip
    )
else
    echo 'Use vX.Y.Z[-rc.N] or the launcher-N tag matching internal/launcherversion/VERSION. For manual builds set RELEASE_TEST_TAG.' >&2
    exit 1
fi

export VERSION="$tag" LAUNCHER_VERSION="$launcher_version"

release_assets() {
    if [[ "$tag" == v* ]]; then
        local package=(gtasa-open-downgrader-bin-*.pkg.tar.gz)
        local source=(gtasa-open-downgrader-bin-*.src.tar.gz)
        if [[ ${#package[@]} != 1 || ${#source[@]} != 1 || ! -s ${package[0]} || ! -s ${source[0]} ]]; then
            echo 'Expected one Arch package and one AUR source archive.' >&2
            return 1
        fi
        assets+=("${package[0]}" "${source[0]}")
    fi
    local file
    for file in "${assets[@]}"; do
        if [[ ! -s "$file" ]]; then
            printf 'Missing release asset %s\n' "$file" >&2
            return 1
        fi
    done
}

build() {
    export PATH="$PWD/build/.ci/go/bin:$PATH"
    if [[ "$tag" == launcher-* ]]; then
        bash scripts/build-launcher.sh
        return
    fi

    test -z "$(gofmt -l cmd internal)"
    go test -race ./...
    go vet ./...
    bash scripts/test-patch-generator.sh
    go run ./cmd/patch-assets

    bash scripts/build.sh online
    bash scripts/build.sh offline
    export GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc WINDRES=x86_64-w64-mingw32-windres
    bash scripts/build.sh online
    bash scripts/build.sh offline
    unset GOOS GOARCH CC WINDRES
    python3 -m zipfile -c dist/gtasa-open-downgrader-windows-scoop.zip \
        dist/gtasa-open-downgrader-windows.exe dist/gta-sa.exe dist/THIRD-PARTY-NOTICES.zip LICENSE

    local appimagetool="$PWD/build/.ci/appimagetool"
    curl --fail --location --retry 3 -o "$appimagetool" \
        https://github.com/AppImage/appimagetool/releases/download/1.9.1/appimagetool-x86_64.AppImage
    printf 'ed4ce84f0d9caff66f50bcca6ff6f35aae54ce8135408b3fa33abfc3cb384eb0  %s\n' "$appimagetool" | sha256sum --check
    chmod +x "$appimagetool"
    bash scripts/package-appimage-runtime.sh dist
    export APPIMAGETOOL="$appimagetool" APPIMAGE_RUNTIME="$PWD/dist/runtime-x86_64"
    bash scripts/appimage.sh online
    bash scripts/appimage.sh offline
}

publish() {
    : "${GH_TOKEN:?Set the Woodpecker GitHub publishing secret}"
    export GH_REPO=${CI_REPO:?Set CI_REPO}
    if [[ ${CI_PIPELINE_EVENT:-} != tag || -z ${CI_COMMIT_TAG:-} ]]; then
        echo 'Publishing requires a tag event.' >&2
        return 1
    fi

    local work cleanup notes="docs/releases/$tag.md"
    work=$(mktemp -d)
    printf -v cleanup 'rm -rf -- %q' "$work"
    trap "$cleanup" EXIT
    (
        cd dist
        release_assets
        sha256sum --check SHA256SUMS
        printf '%s\n' "${assets[@]}" SHA256SUMS | LC_ALL=C sort > "$work/expected"
    )

    if ! gh release view "$tag" --json isDraft,assets > "$work/release.json"; then
        local options=(--verify-tag --draft --title "$title" --prerelease="$prerelease" --latest=false)
        if [[ -f "$notes" ]]; then
            options+=(--notes-file "$notes")
        else
            options+=(--generate-notes)
            if [[ "$tag" == launcher-* ]]; then
                options+=(--notes "Standalone Windows/Proton Steam launcher $launcher_version. Install or update through Multiplayer → Steam launcher → Check updates in the downgrader.")
            fi
        fi
        gh release create "$tag" "${options[@]}"
        gh release view "$tag" --json isDraft,assets > "$work/release.json"
    fi
    if jq -e '.isDraft' "$work/release.json" >/dev/null; then
        local name url digest checksum
        jq -r '.assets[] | [.name, .apiUrl] | @tsv' "$work/release.json" > "$work/present"
        while IFS=$'\t' read -r name url; do
            if ! grep -Fxq -- "$name" "$work/expected"; then
                printf 'Unexpected asset %s in the draft for %s.\n' "$name" "$tag" >&2
                return 1
            fi
            checksum=$(sha256sum -- "dist/$name")
            digest=$(gh api "${url#https://api.github.com/}" --jq .digest)
            if [[ "$digest" != "sha256:${checksum%% *}" ]]; then
                printf 'Existing draft asset %s differs from this build.\n' "$name" >&2
                return 1
            fi
        done < "$work/present"
        cut -f1 "$work/present" | LC_ALL=C sort > "$work/actual"
        local -a output
        mapfile -t output < <(comm -23 "$work/expected" "$work/actual")
        if ((${#output[@]})); then
            (cd dist && gh release upload "$tag" "${output[@]}")
        fi
        gh release view "$tag" --json assets > "$work/assets.json"
        jq -r '.assets[].name' "$work/assets.json" | LC_ALL=C sort > "$work/actual"
        diff -u "$work/expected" "$work/actual"
        gh release edit "$tag" --draft=false --prerelease="$prerelease" --latest="$latest"
    else
        jq -r '.assets[].name' "$work/release.json" | LC_ALL=C sort > "$work/actual"
        diff -u "$work/expected" "$work/actual"
        printf 'Release %s is already published.\n' "$tag"
    fi
    if [[ "$latest" == true ]]; then
        git config user.name 'Woodpecker CI'
        git config user.email 'ci@xxanqw.me'
        for attempt in 1 2 3; do
            git fetch --no-tags origin main
            git switch --detach FETCH_HEAD
            gh api "repos/$GH_REPO/releases/latest" | python3 scripts/update-readme-downloads.py
            if git diff --quiet -- README.md; then return; fi
            git add -- README.md
            git commit -m 'Update README downloads for the latest stable release'
            if git -c 'credential.https://github.com.helper=!gh auth git-credential' push origin HEAD:refs/heads/main; then
                return
            fi
            printf 'README push failed on attempt %s.\n' "$attempt" >&2
        done
        return 1
    fi
}

case "$operation" in
    build) build ;;
    arch)
        if [[ "$tag" == v* ]]; then
            useradd --no-create-home package-builder
            install -d -o package-builder build dist/arch
            runuser -u package-builder -- bash scripts/arch-package.sh "$tag"
            mv dist/arch/*.tar.gz dist/
        fi ;;
    checksums)
        cd dist
        release_assets
        sha256sum "${assets[@]}" > SHA256SUMS
        sha256sum --check SHA256SUMS ;;
    publish) publish ;;
    *) printf 'Unknown release operation %s\n' "$operation" >&2; exit 2 ;;
esac
