import json
import re
import sys
from pathlib import Path


def update_readme(release):
    tag = release["tag_name"]
    if release["prerelease"] or release["draft"] or not re.fullmatch(r"v\d+\.\d+\.\d+", tag):
        raise SystemExit(f"Expected a published stable downgrader release, got {tag}")

    readme = Path("README.md")
    contents = readme.read_text(encoding="utf-8")
    stable_line = re.search(
        r"^\*\*Stable release (v\d+\.\d+\.\d+)\*\* · \[Release notes\]\([^)\n]+\)$",
        contents,
        re.MULTILINE,
    )
    if not stable_line:
        raise SystemExit("The README is missing its stable release line")
    previous_tag = stable_line[1]
    if tuple(map(int, tag[1:].split("."))) < tuple(map(int, previous_tag[1:].split("."))):
        print(f"Keeping README links for {previous_tag} over {tag}")
        return

    notes = Path(f"docs/releases/{tag}.md")
    notes_url = notes.as_posix() if notes.is_file() else release["html_url"]
    release_line = f"**Stable release {tag}** · [Release notes]({notes_url})"
    updated = contents[:stable_line.start()] + release_line + contents[stable_line.end():]

    assets = {asset["name"]: asset["browser_download_url"] for asset in release["assets"]}
    arch_pattern = r"gtasa-open-downgrader-bin-{}-\d+-x86_64\.pkg\.tar\.gz"
    arch_assets = [name for name in assets if re.fullmatch(arch_pattern.format(re.escape(tag[1:])), name)]
    if len(arch_assets) != 1:
        raise SystemExit(f"Expected one x86-64 Arch package for {tag}")

    downloads = [
        "gtasa-open-downgrader-windows.exe",
        "gtasa-open-downgrader-windows-offline.exe",
        "gtasa-open-downgrader-linux.AppImage",
        "gtasa-open-downgrader-linux-offline.AppImage",
    ]
    links = [(re.escape(name), name) for name in downloads]
    links.append((arch_pattern.format(re.escape(previous_tag[1:])), arch_assets[0]))
    for existing_asset, new_asset in links:
        if new_asset not in assets:
            raise SystemExit(f"Release {tag} is missing {new_asset}")
        updated, count = re.subn(
            rf"(?<=\]\()https://github\.com/[^/\s]+/[^/\s]+/releases/download/{re.escape(previous_tag)}/{existing_asset}(?=\))",
            lambda _: assets[new_asset],
            updated,
        )
        if count != 1:
            raise SystemExit(f"Expected one README download link for {new_asset}")

    if updated != contents:
        readme.write_text(updated, encoding="utf-8")


if __name__ == "__main__":
    update_readme(json.load(sys.stdin))
