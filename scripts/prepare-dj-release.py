#!/usr/bin/env python3
"""Stage DJ 0.9.1 for Bazaar. Supply the protected signer's verified, stapled Mac ZIP."""
import argparse
import hashlib
import json
from pathlib import Path
import plistlib
import shutil
import stat
import tarfile
import tempfile
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo


VERSION = "0.9.1"
VERSION_CODE = 9001
CHANGES = [
    "Import playlists, review YouTube matches and keep listening while DJ is minimized.",
    "Separate stems, transcribe recordings and read sheet music or guitar tabs.",
    "Check your desktop version and release date in Settings.",
]

# jeethsuresh/dj desktop-build-27.1, commit bb80bd3c4060662d21ffce894df4abdb1359cc1d.
WINDOWS = "DJ-Gravitas-Windows-x64.zip"
LINUX = "DJ-Gravitas-Linux-x64.tar.gz"
MAC = "DJ-Gravitas-macOS-arm64.zip"
ORIGINAL_SHA256 = {
    WINDOWS: "4bc47d628a21c53bf65959e1faf1a5bfb3f7e0f2012f9f9097754e45ca2c56cd",
    LINUX: "f5573473695acbc2bd1a342117554abc83c0171c0035fcd7196282d6e5de52e3",
    MAC: "42545b9e84ea8121bfcc6db64830e0e1e0bbcd4ff26451018c57aa3bb2d96eb6",
}


def sha256(file):
    with file.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def check_path(name):
    if ("\\" in name or ":" in name or "\0" in name
            or any(not part or part.endswith((".", " ")) for part in name.split("/"))):
        raise ValueError(f"Unsafe archive path: {name!r}")


def check_tree(package, mac=False):
    seen = {}
    total = 0
    for member in package.infolist():
        name = member.orig_filename.removesuffix("/")
        check_path(name)
        key = name.casefold()
        if key in seen:
            raise ValueError(f"Duplicate archive path: {name}")
        seen[key] = member.is_dir()
        total += member.file_size
        if total > (2 << 30):
            raise ValueError("Expanded package exceeds Bazaar's DJ limit")
        if mac and name.split("/")[0] not in ("DJ Gravitas.app", "__MACOSX"):
            raise ValueError(f"Unexpected Mac archive root: {name}")
        kind = stat.S_IFMT(member.external_attr >> 16)
        if (kind == stat.S_IFLNK and mac and not member.is_dir()
                and name.startswith("DJ Gravitas.app/Contents/Frameworks/")):
            if member.file_size > 4096:
                raise ValueError("Oversized framework link")
            check_path(package.read(member).decode("utf-8"))
        elif kind not in (0, stat.S_IFDIR if member.is_dir() else stat.S_IFREG):
            raise ValueError(f"Unexpected archive entry type: {name}")
    for name in seen:
        while "/" in name:
            name = name.rsplit("/", 1)[0]
            if seen.get(name) is False:
                raise ValueError(f"Archive writes through a file or link: {name}")


def portable_entries(stream, windows):
    if windows:
        with ZipFile(stream) as archive:
            for member in archive.infolist():
                mode = member.external_attr >> 16
                if stat.S_IFMT(mode) not in (0, stat.S_IFDIR, stat.S_IFREG):
                    raise ValueError("Unexpected link or special file in Windows ZIP")
                if member.is_dir():
                    yield member.orig_filename.removesuffix("/"), mode, None
                else:
                    with archive.open(member) as data:
                        yield member.orig_filename, mode, data
    else:
        with tarfile.open(fileobj=stream, mode="r|gz") as archive:
            for member in archive:
                if member.isdir():
                    yield member.name, member.mode, None
                elif member.isfile():
                    with archive.extractfile(member) as data:
                        yield member.name, member.mode, data
                else:
                    raise ValueError("Unexpected link or special file in Linux tarball")


def repack(source, destination):
    windows = source.name == WINDOWS
    root = "DJ Gravitas-win32-x64" if windows else "DJ Gravitas-linux-x64"
    entry = "DJ Gravitas.exe" if windows else "DJ Gravitas"
    with source.open("rb") as stream:
        if hashlib.file_digest(stream, "sha256").hexdigest() != ORIGINAL_SHA256[source.name]:
            raise ValueError(f"SHA-256 mismatch for {source.name}")
        stream.seek(0)
        # Never extract to disk. Preserve the pinned order and use ZipInfo's fixed timestamp.
        with ZipFile(destination, "x") as package:
            for name, mode, data in portable_entries(stream, windows):
                if name == root and data is None:
                    continue
                if not name.startswith(root + "/"):
                    raise ValueError(f"Unexpected archive root: {name}")
                path = name[len(root) + 1:]
                check_path(path)
                info = ZipInfo(path + ("/" if data is None else ""))
                info.create_system = 3
                if data is None:
                    info.external_attr = ((stat.S_IFDIR | 0o755) << 16) | 0x10
                    package.writestr(info, b"")
                else:
                    info.external_attr = (stat.S_IFREG | 0o644 | (mode & 0o111)) << 16
                    info.compress_type = ZIP_DEFLATED
                    with package.open(info, "w") as output:
                        shutil.copyfileobj(data, output, 1024 * 1024)
            check_tree(package)
            if entry not in package.namelist() or not (package.getinfo(entry).external_attr >> 16 & 0o111):
                raise ValueError(f"Missing executable: {entry}")


def check_mac(file):
    # The protected workflow verifies Developer ID, Gatekeeper and notarization.
    # Catch a mix-up with the original ad hoc package before it enters the manifest.
    if sha256(file) == ORIGINAL_SHA256[MAC]:
        raise ValueError("Use the notarized Mac archive from the protected signing workflow")
    root = "DJ Gravitas.app/Contents/"
    with ZipFile(file) as package:
        check_tree(package, mac=True)
        for name in ("Info.plist", "MacOS/DJ Gravitas", "_CodeSignature/CodeResources", "CodeResources"):
            if root + name not in package.namelist() or not package.getinfo(root + name).file_size:
                raise ValueError(f"Missing signed and stapled app component: {name}")
        plist = plistlib.loads(package.read(root + "Info.plist"))
        if (plist.get("CFBundleIdentifier") != "cool.gravitas.dj.studio"
                or plist.get("CFBundleShortVersionString") != VERSION
                or plist.get("CFBundleExecutable") != "DJ Gravitas"):
            raise ValueError("Unexpected DJ Mac app identity or version")
        binary = package.getinfo(root + "MacOS/DJ Gravitas")
        with package.open(binary) as executable:
            if not (binary.external_attr >> 16 & 0o111) or executable.read(8) != b"\xcf\xfa\xed\xfe\x0c\x00\x00\x01":
                raise ValueError("Expected an executable arm64 Mach-O")


def prepare(source, output):
    output.mkdir(parents=True, exist_ok=True)
    if any(output.iterdir()):
        raise ValueError("Choose an empty output directory")
    manifest = dict(schemaVersion=1, version=VERSION, versionCode=VERSION_CODE, changes=CHANGES, artifacts=[])
    with tempfile.TemporaryDirectory(dir=output) as temporary:
        stage = Path(temporary)
        for name, platform, target, arch, entry in (
            (MAC, "macos", "mac", "arm64", "DJ Gravitas.app"),
            (WINDOWS, "windows", "win", "x64", "DJ Gravitas.exe"),
            (LINUX, "linux", "linux", "x64", "DJ Gravitas"),
        ):
            package = stage / f"DJGravitas-{VERSION}-{target}-{arch}.zip"
            if name == MAC:
                shutil.copyfile(source / name, package)
                check_mac(package)
            else:
                repack(source / name, package)
            if package.stat().st_size > (384 << 20):
                raise ValueError("Archive exceeds Bazaar's DJ limit")
            manifest["artifacts"].append(dict(platform=platform, arch=arch, entry=entry,
                                              file=package.name, sha256=sha256(package), size=package.stat().st_size))
        for package in list(stage.iterdir()):
            package.rename(output / package.name)
    (output / "desktop-release.json").write_bytes((json.dumps(manifest, indent=2) + "\n").encode())


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    prepare(args.source, args.output)
