#!/usr/bin/env python3
"""Run native Wayland tests without connecting to any inherited display/session."""

import argparse
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import tempfile
import time


def stop(process):
    # Kill the group even if its leader has exited (D-Bus/Sway/test descendants).
    try:
        os.killpg(process.pid, signal.SIGTERM)
    except ProcessLookupError:
        pass
    try:
        process.wait(timeout=3)
    except subprocess.TimeoutExpired:
        pass
    try:
        os.killpg(process.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    process.wait(timeout=3)


def interrupted(signum, _frame):
    raise SystemExit(128 + signum)


def run():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--json", action="store_true",
                        help="emit go test JSON on stdout and harness status on stderr")
    args = parser.parse_args()
    status = sys.stderr if args.json else sys.stdout
    for tool in ("sway", "swaymsg", "dbus-run-session", "wtype", "grim", "go"):
        if shutil.which(tool) is None:
            raise RuntimeError(f"missing dependency: {tool}")
    if os.geteuid() == 0:
        raise RuntimeError("run as a non-root user; Sway refuses privileged startup")
    root = Path(__file__).resolve().parents[2]
    signal.signal(signal.SIGTERM, interrupted)
    signal.signal(signal.SIGINT, interrupted)
    with tempfile.TemporaryDirectory(prefix="goact-wayland-", dir="/tmp") as temporary:
        private = Path(temporary)
        runtime = private / "runtime"
        runtime.mkdir(mode=0o700)
        env = os.environ.copy()
        for name in ("DISPLAY", "XAUTHORITY", "WAYLAND_DISPLAY", "WAYLAND_SOCKET",
                     "SWAYSOCK", "I3SOCK", "WAYLAND_DEBUG", "DBUS_SESSION_BUS_ADDRESS",
                     "DBUS_SESSION_BUS_PID", "DBUS_SESSION_BUS_WINDOWID"):
            env.pop(name, None)
        env.update(XDG_RUNTIME_DIR=str(runtime), TMPDIR=temporary,
                   XDG_CONFIG_HOME=str(private / "config"),
                   XDG_CACHE_HOME=str(private / "cache"),
                   WLR_BACKENDS="headless", WLR_HEADLESS_OUTPUTS="1",
                   WLR_RENDERER="pixman", WLR_LIBINPUT_NO_DEVICES="1",
                   LIBGL_ALWAYS_SOFTWARE="1", CGO_ENABLED="1",
                   GOACT_HEADLESS_SWAY="1")
        config = private / "sway.conf"
        config.write_text("xwayland disable\n"
                          "output HEADLESS-1 mode 800x600\n"
                          "output * bg #000000 solid_color\n"
                          "seat seat0 fallback true\n"
                          "seat seat0 hide_cursor 0\n")
        with (private / "sway.log").open("w+") as log:
            print(subprocess.check_output(["sway", "--version"], text=True, timeout=5).strip(),
                  file=status, flush=True)
            sway = subprocess.Popen(
                ["dbus-run-session", "--", "sway", "--unsupported-gpu", "-d", "-c", str(config)],
                env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
            result = 1
            try:
                deadline = time.monotonic() + 15
                while True:
                    if sway.poll() is not None:
                        raise RuntimeError(f"Sway exited during startup: {sway.returncode}")
                    sockets = list(runtime.glob("sway-ipc.*.sock"))
                    displays = [p for p in runtime.glob("wayland-*") if p.is_socket()]
                    if len(sockets) == 1 and len(displays) == 1:
                        env.update(SWAYSOCK=str(sockets[0]), WAYLAND_DISPLAY=displays[0].name)
                        ready = subprocess.run(["swaymsg", "-r", "-t", "get_outputs"],
                                               env=env, capture_output=True, text=True, timeout=2)
                        if ready.returncode == 0:
                            outputs = json.loads(ready.stdout)
                            if any(o["name"] == "HEADLESS-1" and o["active"] for o in outputs):
                                print("Ready: private HEADLESS-1, pixman, Xwayland disabled, DISPLAY unset",
                                      file=status, flush=True)
                                break
                    if time.monotonic() >= deadline:
                        raise RuntimeError("Sway readiness timed out after 15 seconds")
                    time.sleep(0.05)
                base = ["go", "test", "-race", "-count=1", "-timeout", "1m",
                        "-tags", "integration,wayland"]
                package = "./test/wayland/..."
                listing = subprocess.check_output(base + ["-list", "^Test", package],
                                                  cwd=root, env=env, text=True, timeout=60)
                names = [line for line in listing.splitlines() if line.startswith("Test")]
                if not names:
                    raise RuntimeError("no native Wayland tests discovered")
                # Keep the one-minute limit per top-level test rather than sharing
                # it between the exhaustive launcher scenario and lifecycle tests.
                for name in names:
                    command = base + ["-json" if args.json else "-v",
                                      "-run", "^" + name + "$", package]
                    print("Running: " + " ".join(command), file=status, flush=True)
                    tests = subprocess.Popen(command, cwd=root, env=env, start_new_session=True)
                    try:
                        result = tests.wait(timeout=150)
                    finally:
                        stop(tests)
                    if result != 0:
                        return result
                if sway.poll() is not None:
                    raise RuntimeError("Sway exited before tests completed")
                return result
            finally:
                stop(sway)
                if result != 0:
                    log.seek(0)
                    print("--- private Sway log ---", file=sys.stderr)
                    print(log.read(), file=sys.stderr)


if __name__ == "__main__":
    try:
        sys.exit(run())
    except (RuntimeError, subprocess.TimeoutExpired, OSError, ValueError) as error:
        print(f"test/wayland: {error}", file=sys.stderr)
        sys.exit(1)
