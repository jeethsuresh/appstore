#!/usr/bin/env python3
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import plistlib
import stat
import tarfile
import tempfile
import unittest
from unittest.mock import patch
from zipfile import ZipFile, ZipInfo


spec = importlib.util.spec_from_file_location("dj_release", Path(__file__).with_name("prepare-dj-release.py"))
dj = importlib.util.module_from_spec(spec)
spec.loader.exec_module(dj)


def add(archive, name, content, mode=stat.S_IFREG | 0o644):
    item = ZipInfo(name)
    item.external_attr = mode << 16
    archive.writestr(item, content)


class PrepareDJTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.source = Path(directory.name)
        self.output = self.source / "output"
        self.mac = self.source / dj.MAC
        self.win = self.source / dj.WINDOWS
        self.linux = self.source / dj.LINUX
        self.make_mac()
        pins = patch.dict(dj.ORIGINAL_SHA256)
        pins.start()
        self.addCleanup(pins.stop)
        with ZipFile(self.win, "w") as archive:
            prefix = "DJ Gravitas-win32-x64/"
            archive.writestr(prefix, b"")
            add(archive, prefix + "DJ Gravitas.exe", b"windows", stat.S_IFREG | 0o777)
            add(archive, prefix + "resources/.tools/node.exe", b"node", stat.S_IFREG | 0o777)
        with tarfile.open(self.linux, "w:gz") as archive:
            for path, mode in (("DJ Gravitas", 0o755), ("resources/.tools/uv", 0o755), ("license", 0o644)):
                item = tarfile.TarInfo("DJ Gravitas-linux-x64/" + path)
                item.mode, item.size = mode, len(path)
                archive.addfile(item, io.BytesIO(path.encode()))
        for path in self.win, self.linux:
            dj.ORIGINAL_SHA256[path.name] = dj.sha256(path)

    def make_mac(self, version="0.9.1", stapled=True):
        root = "DJ Gravitas.app/Contents/"
        with ZipFile(self.mac, "w") as archive:
            add(archive, root + "Info.plist", plistlib.dumps({
                "CFBundleIdentifier": "cool.gravitas.dj.studio", "CFBundleExecutable": "DJ Gravitas",
                "CFBundleShortVersionString": version,
            }))
            add(archive, root + "MacOS/DJ Gravitas", b"\xcf\xfa\xed\xfe\x0c\x00\x00\x01", stat.S_IFREG | 0o755)
            add(archive, root + "_CodeSignature/CodeResources", b"signature")
            if stapled:
                add(archive, root + "CodeResources", b"staple")
            add(archive, root + "Frameworks/Test.framework/Versions/Current", b"A", stat.S_IFLNK | 0o755)
            add(archive, root + "Frameworks/Test.framework/Versions/A/test", b"framework")

    def test_manifest_and_reproducible_installable_archives(self):
        dj.prepare(self.source, self.output)
        data = json.loads((self.output / "desktop-release.json").read_text())
        self.assertEqual((data["schemaVersion"], data["version"], data["versionCode"]), (1, "0.9.1", 9001))
        self.assertTrue(data["changes"])
        self.assertEqual([(a["platform"], a["arch"], a["entry"], a["file"]) for a in data["artifacts"]], [
            ("macos", "arm64", "DJ Gravitas.app", "DJGravitas-0.9.1-mac-arm64.zip"),
            ("windows", "x64", "DJ Gravitas.exe", "DJGravitas-0.9.1-win-x64.zip"),
            ("linux", "x64", "DJ Gravitas", "DJGravitas-0.9.1-linux-x64.zip"),
        ])
        for asset in data["artifacts"]:
            payload = (self.output / asset["file"]).read_bytes()
            self.assertEqual((len(payload), hashlib.sha256(payload).hexdigest()), (asset["size"], asset["sha256"]))
            with ZipFile(io.BytesIO(payload)) as archive:
                if asset["platform"] == "macos":
                    self.assertEqual(payload, self.mac.read_bytes())
                elif asset["platform"] == "windows":
                    self.assertEqual(archive.read(asset["entry"]), b"windows")
                    self.assertEqual(archive.read("resources/.tools/node.exe"), b"node")
                else:
                    for path in ("DJ Gravitas", "resources/.tools/uv", "license"):
                        self.assertEqual(archive.read(path), path.encode())
                        self.assertEqual(archive.getinfo(path).external_attr >> 16 & 0o777,
                                         0o644 if path == "license" else 0o755)
        second = self.source / "again"
        dj.prepare(self.source, second)
        for file in self.output.iterdir():
            self.assertEqual(file.read_bytes(), (second / file.name).read_bytes())

    def test_modified_sources_are_rejected_without_partial_release(self):
        for file in self.win, self.linux:
            original = file.read_bytes()
            file.write_bytes(original + b"changed")
            with self.subTest(file=file.name), self.assertRaisesRegex(ValueError, "SHA-256"):
                dj.prepare(self.source, self.output)
            self.assertFalse(any(self.output.iterdir()))
            file.write_bytes(original)

    def test_wrong_mac_version_and_unstapled_or_original_inputs_fail(self):
        with patch.dict(dj.ORIGINAL_SHA256, {dj.MAC: dj.sha256(self.mac)}):
            with self.assertRaisesRegex(ValueError, "notarized"):
                dj.check_mac(self.mac)
        self.make_mac(stapled=False)
        with self.assertRaisesRegex(ValueError, "stapled"):
            dj.check_mac(self.mac)
        self.make_mac(version="0.9.0")
        with self.assertRaisesRegex(ValueError, "identity or version"):
            dj.check_mac(self.mac)

    def test_unsafe_and_colliding_entries_fail(self):
        root = "DJ Gravitas-win32-x64/"
        for path in ("other/file", root + "../escape", root + "C:/escape", root + "/absolute",
                     root + "a\\b", root + "dj gravitas.EXE", root + "DJ Gravitas.exe/child"):
            with ZipFile(self.win, "w") as archive:
                add(archive, root + "DJ Gravitas.exe", b"windows", stat.S_IFREG | 0o755)
                add(archive, path, b"extra")
            dj.ORIGINAL_SHA256[dj.WINDOWS] = dj.sha256(self.win)
            with self.subTest(path=path), self.assertRaisesRegex(ValueError, "root|Unsafe|Duplicate|through"):
                dj.prepare(self.source, self.output)
        with ZipFile(self.mac, "a") as archive:
            add(archive, "DJ Gravitas.app/Contents/Frameworks/escape", b"../outside", stat.S_IFLNK | 0o755)
        with self.assertRaisesRegex(ValueError, "Unsafe"):
            dj.check_mac(self.mac)

    def test_linux_links_and_special_files_fail(self):
        for kind in (tarfile.SYMTYPE, tarfile.LNKTYPE, tarfile.FIFOTYPE):
            with tarfile.open(self.linux, "w:gz") as archive:
                item = tarfile.TarInfo("DJ Gravitas-linux-x64/DJ Gravitas")
                item.type, item.linkname = kind, "../escape"
                archive.addfile(item)
            dj.ORIGINAL_SHA256[dj.LINUX] = dj.sha256(self.linux)
            with self.subTest(kind=kind), self.assertRaisesRegex(ValueError, "link or special file"):
                dj.prepare(self.source, self.output)
            self.assertFalse(any(self.output.iterdir()))


if __name__ == "__main__":
    unittest.main()
