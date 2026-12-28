"""Runs mykola-diskwatch against fake SMART reports and a fake web app."""

import contextlib
import http.server
import importlib.machinery
import importlib.util
import io
import tempfile
import threading
import unittest
import urllib.parse
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent.parent / "scripts" / "mykola-diskwatch"
loader = importlib.machinery.SourceFileLoader("diskwatch", str(SCRIPT))
diskwatch = importlib.util.module_from_spec(importlib.util.spec_from_loader("diskwatch", loader))
loader.exec_module(diskwatch)


def sata(reallocated=339, uncorrectable=327, passed=True):
    table = [{"id": i, "raw": {"value": v}} for i, v in ((5, reallocated), (187, uncorrectable), (199, 0))]
    return {"smart_status": {"passed": passed}, "ata_smart_attributes": {"table": table}}


NVME = {
    "smart_status": {"passed": True},
    "nvme_smart_health_information_log": {"critical_warning": 0, "media_errors": 0, "available_spare": 100},
}


class DiskwatchTest(unittest.TestCase):
    def setUp(self):
        self.messages, self.status = [], 200
        test = self

        class Hook(http.server.BaseHTTPRequestHandler):
            def do_POST(self):
                body = self.rfile.read(int(self.headers["Content-Length"])).decode()
                assert self.headers["Authorization"] == "Bearer t"
                if test.status == 200:
                    test.messages.append(urllib.parse.parse_qs(body)["text"][0])
                self.send_response(test.status)
                self.end_headers()

            def log_message(self, *args):
                pass

        server = http.server.HTTPServer(("127.0.0.1", 0), Hook)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        (self.folder / "header").write_text("Authorization: Bearer t\n")
        diskwatch.STATE = self.folder / "state" / "state.json"
        diskwatch.HEADER_FILE = self.folder / "header"
        diskwatch.HOOK_URL = f"http://127.0.0.1:{server.server_port}/"

    def check(self, data):
        def read(mountpoint):
            if data is None and mountpoint == "/data":
                raise RuntimeError("no disk")
            return diskwatch.parse(data if mountpoint == "/data" else NVME)

        diskwatch.read_counters = read
        with contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
            diskwatch.check()

    def test_reports_growth_once(self):
        self.check(sata())
        self.check(sata())
        self.assertEqual(self.messages, [])
        self.check(sata(reallocated=341, uncorrectable=330))
        self.check(sata(reallocated=341, uncorrectable=330))
        self.assertEqual(
            self.messages,
            ["⚠️ *Диск /data: нові помилки*: замінені блоки: 339 → 341, помилки читання: 327 → 330"],
        )

    def test_reports_failing_disk_even_on_first_run(self):
        self.check(sata(passed=False))
        self.check(sata(passed=False))
        self.assertEqual(len(self.messages), 1)
        self.assertTrue(self.messages[0].startswith("⛔ *Диск /data виходить з ладу*"))

    def test_repeats_when_the_push_fails(self):
        self.check(sata())
        self.status = 500
        self.check(sata(reallocated=400))
        self.status = 200
        self.check(sata(reallocated=400))
        self.assertIn("339 → 400", self.messages[0])

    def test_unreadable_disk(self):
        self.check(sata())
        for _ in range(diskwatch.FAILED_RUNS_LIMIT + 3):
            self.check(None)
        self.assertEqual(len(self.messages), 1)
        self.check(sata(reallocated=340))  # the old numbers were kept
        self.assertIn("339 → 340", self.messages[1])

    def test_scan(self):
        films = self.folder / "films"
        films.mkdir()
        (films / "a.mkv").write_bytes(b"x" * 1000)
        (films / "link.mkv").hardlink_to(films / "a.mkv")
        (films / "b.mkv").write_bytes(b"y")
        diskwatch.DATA = str(films)
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            diskwatch.scan()
        self.assertIn("read 2 files, 1001 bytes, damaged 0", output.getvalue())
        self.assertTrue(self.messages[0].startswith("✅ *Диск /data перевірено*"))

        original = diskwatch.read_file

        def broken(path):
            if path.endswith("b.mkv"):
                raise OSError(5, "Input/output error")
            return original(path)

        diskwatch.read_file = broken
        self.addCleanup(setattr, diskwatch, "read_file", original)
        with contextlib.redirect_stdout(io.StringIO()):
            diskwatch.scan()
        self.assertEqual(self.messages[1], "⛔ *Диск /data: пошкоджені файли*: 1\nb.mkv")


if __name__ == "__main__":
    unittest.main()
