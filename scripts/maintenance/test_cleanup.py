import datetime as dt
import hashlib
import io
import json
import os
import runpy
import tarfile
import tempfile
import time
import unittest
from pathlib import Path


class Retention(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        root = Path(self.tmp.name).resolve()
        g = self.g = runpy.run_path(str(Path(__file__).with_name("evolution-go-cleanup")))[
            "select"
        ].__globals__
        self.old, self.new = [root / f"evolution-go-0.7.3-cesar.{x}-20261227" for x in (19, 20)]
        for p in (self.old, self.new):
            (p / "backup").mkdir(parents=True)
            for n in g["MARKERS"] | {"backup/restore-ok", "backup/evogo_auth.dump"}:
                (p / n).write_text("fixture")
            ts = time.time() - (900 if p == self.old else 600)
            for n in ("after.sha256", "deployed"):
                os.utime(p / n, (ts, ts))
        (self.new / "lab/evo").mkdir(parents=True)
        (self.new / "lab/evo/test").touch()
        (self.new / "lab/probe").touch()
        (root / "other").mkdir()
        (root / "other/backup").touch()
        self.verify = g["verify"]
        g.update(
            OWNER_UID=os.getuid(),
            check_locations=lambda plan: None,
            BASE=root,
            DONE=root / "state",
            runtime=lambda p: ("test",),
            verify=lambda p: {},
            fingerprint=lambda p: "test",
            clean_images=lambda *args: 0,
            check_sessions=lambda b: None,
            docker=lambda *args: "",
            opened=lambda: set(),
        )

    def run_clean(self):
        self.g["clean_release"](True, True)

    def test_retain(self):
        self.g["clean_release"](False)
        self.assertTrue((self.old / "backup").exists())
        self.run_clean()
        self.run_clean()
        self.assertFalse((self.old / "backup").exists())
        self.assertTrue((self.new / "backup/evogo_auth.dump").exists())
        self.assertFalse((self.new / "lab/evo").exists())
        self.assertTrue((self.new / "lab/probe").exists())
        self.assertTrue((self.new.parent / "other/backup").exists())

    def test_partial(self):
        (self.new / "backup/restore-ok").unlink()
        self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_wait(self):
        (self.new / "after.sha256").touch()
        self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_session_failure(self):
        self.g["check_sessions"] = lambda b: self.g["require"](False)
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_busy(self):
        self.g["opened"] = lambda: {self.g["stamp"](self.old / "backup/evogo_auth.dump")[:2]}
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_reader_started_after_preflight(self):
        dump = self.old / "backup/evogo_auth.dump"

        def start_reader(*args):
            self.g["opened"] = lambda: {self.g["stamp"](dump)[:2]}
            return 0

        self.g["clean_images"] = start_reader
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue(dump.exists())
        self.assertFalse(self.g["DONE"].exists())

    def test_mount_added_after_preflight(self):
        backup = self.old / "backup"

        def check_mounts(plan):
            self.g["require"](backup not in plan)

        def mount_backup(*args):
            self.g["check_locations"] = check_mounts
            return 0

        self.g["clean_images"] = mount_backup
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue(backup.exists())

    def test_link(self):
        (self.new / "lab/evo/link").symlink_to(self.new / "backup")
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_unknown(self):
        (self.old / "backup/other").touch()
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue((self.old / "backup/other").exists())

    def test_corrupt(self):
        b = self.new / "backup"
        (b / "SHA256SUMS").write_text(
            hashlib.sha256(b"fixture").hexdigest() + "  evogo_auth.dump\n"
        )
        (b / "evogo_auth.dump").write_text("corrupt")
        self.g["verify"] = lambda p: self.g["verify_manifest"](p / "backup", {"evogo_auth.dump"})
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_new_deployment_during_cleanup(self):
        def start_next(*args):
            (self.new.parent / "evolution-go-0.7.3-cesar.21-20261227").mkdir()
            return 0

        self.g["clean_images"] = start_next
        with self.assertRaises(ValueError):
            self.run_clean()
        self.assertTrue((self.old / "backup").exists())

    def test_restore_evidence(self):
        g, p = self.g, self.new
        b = p / "backup"
        g["CONFIG"] = p
        g["verify"] = self.verify

        def archive(path, files):
            with tarfile.open(path, "w:gz") as tar:
                for name, data in files.items():
                    entry = tarfile.TarInfo(name)
                    entry.size = len(data)
                    tar.addfile(entry, io.BytesIO(data))

        def manifest(path, names):
            path.write_text(
                "".join(
                    hashlib.sha256((path.parent / n).read_bytes()).hexdigest() + "  " + n + "\n"
                    for n in names
                )
            )

        digest = "sha256:" + "1" * 64
        previous = g["REPO"] + "@" + digest
        (b / "previous").write_text(previous)
        (b / "oldid").write_text(digest)
        for n in ("evogo_users.dump", "globals.sql"):
            (b / n).write_text("fixture")
        config = {".env": previous.encode(), "docker-compose.yml": b"fixture"}
        archive(b / "config.tar.gz", {**config, "docker/examples/init-db.sql": b"", "_data": b""})
        blob = "blobs/sha256/" + hashlib.sha256(b"fixture").hexdigest()
        archive(
            b / "previous-image.tar.gz",
            {
                blob: b"fixture",
                "index.json": json.dumps({"manifests": [{"digest": digest}]}).encode(),
                "manifest.json": json.dumps([{"Layers": [blob], "Config": blob}]).encode(),
            },
        )
        manifest(b / "SHA256SUMS", g["FILES"])
        key = "00000000-0000-4000-8000-000000000001"
        (p / "baseline.json").write_text(json.dumps({key: [True, True]}))
        (b / "restored-status").write_text(key + "|t")
        (b / "user-stats").write_text("1|1")
        (b / "auth-stats").write_text("1\n7")
        (b / "restore-ok").touch()
        (p / "started").write_text(dt.datetime.fromtimestamp(100, dt.UTC).isoformat())
        (p / "deployed").touch()
        config[".env"] = b"fixture"
        for n, data in config.items():
            (p / n).write_bytes(data)
        archive(p / "verified-config.tar.gz", config)
        files = ["index.json", "binary.sha256", "verified-bin.log", "v0.7.3-cesar.20.json"]
        for n in files:
            (p / n).write_text("fixture")
        manifest(p / "after.sha256", files + ["tag", "revision", "verified-config.tar.gz"])
        for f in b.iterdir():
            os.utime(f, (90, 90))
        os.utime(p / "deployed", (110, 110))
        os.utime(p / "after.sha256", (120, 120))
        self.assertEqual(self.verify(p), {key: [True, True]})
        (p / ".env").write_text("changed")
        with self.assertRaises(ValueError):
            self.verify(p)

    def test_images(self):
        g = self.g
        ref = g["REPO"] + "@sha256:" + "0" * 64
        img = {
            "Config": {
                "Labels": {
                    "org.opencontainers.image.source": g["SOURCE"],
                    "org.opencontainers.image.version": "0.7.3-cesar.19",
                    "org.opencontainers.image.revision": "a" * 40,
                }
            },
            "Id": "old",
            "RepoDigests": [ref],
            "RepoTags": [ref],
        }
        self.assertEqual(g["old_refs"](img, (0, 7, 3, 20), "new"), [ref])
        self.assertFalse(g["old_refs"](img, (0, 7, 3, 20), "old"))
        self.assertFalse(g["old_refs"](img, (0, 7, 3, 18), "new"))
        img["RepoTags"].append("custom")
        self.assertFalse(g["old_refs"](img, (0, 7, 3, 20), "new"))


if __name__ == "__main__":
    unittest.main()
