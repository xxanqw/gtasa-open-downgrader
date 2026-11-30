#!/usr/bin/env bash
set -euo pipefail

pkgdir=$1
pkgname=$2
appdir="$pkgdir/usr/lib/gtasa-open-downgrader"
appid=me.xxanqw.gtasa-open-downgrader

install -Dm755 dist/gtasa-open-downgrader-linux "$appdir/gtasa-open-downgrader"
install -Dm755 dist/gta-sa.exe "$appdir/gta-sa.exe"
install -Dm644 /dev/null "$appdir/.gtasa-open-downgrader-pacman"
install -d "$pkgdir/usr/bin"
ln -s ../lib/gtasa-open-downgrader/gtasa-open-downgrader "$pkgdir/usr/bin/gtasa-open-downgrader"

install -Dm644 "packaging/arch/$appid.desktop" "$pkgdir/usr/share/applications/$appid.desktop"
install -Dm644 internal/assets/icon.png "$pkgdir/usr/share/icons/hicolor/256x256/apps/$appid.png"
install -Dm644 LICENSE "$pkgdir/usr/share/licenses/$pkgname/LICENSE"
install -Dm644 dist/THIRD-PARTY-NOTICES.zip "$pkgdir/usr/share/licenses/$pkgname/THIRD-PARTY-NOTICES.zip"
