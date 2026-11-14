"""Host-side tests; no Docker daemon or graphical session required."""

import json
from pathlib import Path
import socket
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import initialize


class DisplaySetupTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.output = self.root / "generated"

    def config(self):
        return json.loads((self.output / "display.json").read_text())["services"]["dev"]

    def wayland_socket(self):
        path = self.root / "wayland-1"
        server = socket.socket(socket.AF_UNIX)
        self.addCleanup(server.close)
        server.bind(str(path))
        return path

    def test_headless(self):
        initialize.prepare(self.output, {})
        config = self.config()
        self.assertEqual(config["volumes"], [])
        self.assertEqual(config["environment"]["DISPLAY"], "")
        self.assertEqual(config["environment"]["WAYLAND_DISPLAY"], "")
        self.assertEqual(self.output.stat().st_mode & 0o777, 0o700)

    def test_relative_wayland(self):
        path = self.wayland_socket()
        initialize.prepare(self.output, {
            "WAYLAND_DISPLAY": path.name, "XDG_RUNTIME_DIR": str(self.root),
        })
        config = self.config()
        self.assertEqual(config["environment"]["WAYLAND_DISPLAY"], "wayland-0")
        mount, = config["volumes"]
        self.assertEqual(mount["source"], str(path))
        self.assertEqual(mount["target"], "/home/vscode/.runtime/wayland-0")
        self.assertTrue(mount["read_only"])
        self.assertFalse(mount["bind"]["create_host_path"])

    def test_absolute_wayland(self):
        path = self.wayland_socket()
        initialize.prepare(self.output, {"WAYLAND_DISPLAY": str(path)})
        self.assertEqual(self.config()["volumes"][0]["source"], str(path))

    def test_missing_runtime(self):
        with self.assertRaisesRegex(ValueError, "XDG_RUNTIME_DIR"):
            initialize.prepare(self.output, {"WAYLAND_DISPLAY": "wayland-0"})

    def test_missing_wayland_socket(self):
        with self.assertRaisesRegex(ValueError, "Wayland socket not found"):
            initialize.prepare(self.output, {"WAYLAND_DISPLAY": str(self.root / "missing")})

    def test_remote_x11_rejected(self):
        with self.assertRaisesRegex(ValueError, "only local Unix"):
            initialize.prepare(self.output, {"DISPLAY": "localhost:10.0"})

    def test_missing_x11_socket(self):
        with patch.object(Path, "is_socket", return_value=False):
            with self.assertRaisesRegex(ValueError, "X11 socket not found"):
                initialize.prepare(self.output, {"DISPLAY": ":42"})

    def test_x11_cookies_and_both_displays(self):
        wayland = self.wayland_socket()
        cookie = b"0100 0004 686f7374 0001 30 0012 4d49542d4d414749432d434f4f4b49452d31 0001 00"
        with patch.object(Path, "is_socket", return_value=True), \
                patch("initialize.shutil.which", return_value="/usr/bin/xauth"), \
                patch("initialize.subprocess.run") as run:
            run.return_value = subprocess.CompletedProcess([], 0, cookie + b"\n", b"")
            initialize.prepare(self.output, {
                "DISPLAY": "unix/:42.0", "WAYLAND_DISPLAY": str(wayland),
            })
        config = self.config()
        self.assertEqual(config["environment"]["DISPLAY"], ":42")
        self.assertEqual(len(config["volumes"]), 3)
        self.assertEqual(config["volumes"][0]["source"], "/tmp/.X11-unix/X42")
        self.assertEqual(run.call_args.kwargs["input"], b"ffff" + cookie[4:] + b"\n")
        self.assertEqual((self.output / "Xauthority").stat().st_mode & 0o777, 0o600)

    def test_xauth_required(self):
        with patch.object(Path, "is_socket", return_value=True), \
                patch("initialize.shutil.which", return_value=None):
            with self.assertRaisesRegex(ValueError, "install xauth"):
                initialize.prepare(self.output, {"DISPLAY": ":42"})

    def test_old_mounts_cleared(self):
        path = self.wayland_socket()
        initialize.prepare(self.output, {"WAYLAND_DISPLAY": str(path)})
        initialize.prepare(self.output, {})
        self.assertEqual(self.config()["volumes"], [])

    def test_compose_dollars_escaped(self):
        directory = self.root / "$session"
        directory.mkdir()
        path = directory / "wayland-0"
        server = socket.socket(socket.AF_UNIX)
        self.addCleanup(server.close)
        server.bind(str(path))
        initialize.prepare(self.output, {"WAYLAND_DISPLAY": str(path)})
        self.assertIn("$$session", self.config()["volumes"][0]["source"])


if __name__ == "__main__":
    unittest.main()
