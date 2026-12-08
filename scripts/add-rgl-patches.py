#!/usr/bin/env python3
"""Generate RGL Global patch assets, optionally extending a Steam manifest."""

import argparse
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import tempfile


EDITION = "rgl_global"
RELEASE = "rgl-global-v2-complete"
EXECUTABLES = ("gta_sa.exe", "gta-sa.exe")
MIB = 1024 * 1024


def md5(path):
    digest = hashlib.md5()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(MIB), b""):
            digest.update(chunk)
    return digest.hexdigest()


def game_files(root):
    files = {}
    for path in root.rglob("*"):
        relative = path.relative_to(root).as_posix().lower()
        top = relative.split("/", 1)[0]
        if not path.is_file() or top == "readme" or top.startswith("readme."):
            continue
        if relative in files:
            raise ValueError(f"ambiguous game file casing: {path} and {files[relative]}")
        files[relative] = path
    return files


def generate(rgl, target, patches, xdelta, base_manifest):
    manifest = {
        "version": "2.1",
        "source_version": "rgl",
        "target_version": "1.0_us",
        "source_versions": [],
        "statistics": {"total_files": 0, "identical": 0, "failed": 0},
        "files": [],
    }
    if base_manifest:
        manifest = json.loads(base_manifest.read_text(encoding="utf-8-sig"))
    entries = {entry["path"].lower(): entry for entry in manifest["files"]}
    versions = manifest["source_versions"]
    statistics = manifest["statistics"]
    manifest["release_id"] = RELEASE
    manifest["generated"] = datetime.now(timezone.utc).isoformat()

    exe = next((name for name in EXECUTABLES if (rgl / name).is_file()), None)
    target_exe = target / EXECUTABLES[0]
    if not exe:
        raise ValueError(f"{rgl} must contain gta_sa.exe or gta-sa.exe")
    exe_hash = md5(rgl / exe)
    target_hash = md5(target_exe)
    if exe_hash == target_hash or any(v["exe_hash"] == exe_hash for v in versions):
        raise ValueError(f"{rgl / exe} matches the target or an existing source edition")
    versions.append({"id": EDITION, "name": "Rockstar Games Launcher (Global)", "exe_hash": exe_hash})

    original_size = (rgl / exe).stat().st_size
    patches_size = 0
    if not base_manifest:
        shutil.copyfile(target_exe, patches / target_exe.name)
        patches_size = target_exe.stat().st_size
    entry = entries.setdefault(exe, {
        "path": exe, "action": "copy", "source_hash": exe_hash, "target_hash": target_hash,
        "payload": target_exe.name, "sources": [], "applicable_versions": [],
    })
    if not any(item["hash"] == exe_hash for item in entry["sources"]):
        entry["sources"].append({"hash": exe_hash})
    entry["applicable_versions"].append(EDITION)

    sources = game_files(rgl)
    targets = game_files(target)
    common = (sources.keys() & targets.keys()) - set(EXECUTABLES)
    if not base_manifest:
        statistics["total_files"] = len(common)
    for name in sorted(common):
        source = sources[name]
        relative = source.relative_to(rgl).as_posix()
        entry = entries.get(name)
        source_hash = md5(source)
        target_hash = entry["target_hash"] if entry else md5(targets[name])
        if source_hash != target_hash:
            if entry is None:
                entry = entries[name] = {
                    "path": relative, "action": "patch", "source_hash": source_hash,
                    "target_hash": target_hash, "sources": [], "applicable_versions": [],
                }
            if not any(item["hash"] == source_hash for item in entry["sources"]):
                patch = f"variants/{EDITION}/{relative}.xdelta"
                output = patches / patch
                output.parent.mkdir(parents=True, exist_ok=True)
                print(f"RGL Global: {relative}", flush=True)
                subprocess.run([xdelta, "-e", "-9", "-f", "-s", source, targets[name], output], check=True)
                entry["sources"].append({"hash": source_hash, "patch": patch})
                original_size += source.stat().st_size
                patches_size += output.stat().st_size
        elif not base_manifest:
            statistics["identical"] += 1
        if entry:
            entry["applicable_versions"].append(EDITION)
            if relative != entry["path"]:
                entry.setdefault("source_paths", {})[EDITION] = relative

    manifest["files"] = sorted(entries.values(), key=lambda entry: (entry["action"] != "copy", entry["path"]))
    statistics["different"] = len(entries)
    statistics["patches_generated"] = sum("patch" in source for entry in entries.values() for source in entry["sources"])
    for key, size in (("original_size_mb", original_size), ("patches_size_mb", patches_size)):
        statistics[key] = round(statistics.get(key, 0) + size / MIB, 2)

    with tempfile.TemporaryDirectory(dir=patches) as directory:
        temp = Path(directory) / "manifest.json"
        with temp.open("w", encoding="utf-8") as stream:
            json.dump(manifest, stream, indent=2)
            stream.write("\n")
        temp.replace(patches / "manifest.json")
    print(f"Generated {patches / 'manifest.json'} with {len(versions)} source edition(s) and {statistics['patches_generated']} deltas")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("rgl", type=Path)
    parser.add_argument("target", type=Path)
    parser.add_argument("patches", type=Path)
    parser.add_argument("xdelta")
    parser.add_argument("--base-manifest", type=Path)
    args = parser.parse_args()
    xdelta = str(Path(args.xdelta).resolve()) if Path(args.xdelta).is_file() else args.xdelta
    try:
        generate(args.rgl, args.target, args.patches, xdelta, args.base_manifest)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(f"RGL Global patch generation failed: {error}") from error
