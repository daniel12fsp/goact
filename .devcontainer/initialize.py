#!/usr/bin/env python3
"""Generate optional display mounts on the host before Compose is evaluated."""

import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys


def bind(source, target):
    return {
        "type": "bind",
        "source": str(source),
        "target": target,
        "read_only": True,
        "bind": {"create_host_path": False},
    }


def prepare(directory, environ):
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    directory.chmod(0o700)
    environment = {"DISPLAY": "", "WAYLAND_DISPLAY": "", "XAUTHORITY": ""}
    volumes = []

    display = environ.get("DISPLAY", "")
    if display:
        match = re.fullmatch(r"(?:unix/)?:(\d+)(?:\.\d+)?", display)
        if not match:
            raise ValueError("only local Unix X11 displays are supported (e.g. :0)")
        socket = Path("/tmp/.X11-unix") / ("X" + match[1])
        if not socket.is_socket():
            raise ValueError(f"X11 socket not found: {socket}")
        volumes.append(bind(socket, str(socket)))
        environment["DISPLAY"] = ":" + match[1]

        authority = directory / "Xauthority"
        authority.unlink(missing_ok=True)
        authority.touch(mode=0o600)
        # FamilyWild cookies work despite the container's different hostname.
        if shutil.which("xauth"):
            result = subprocess.run(
                ["xauth", "nlist", display], check=True, capture_output=True
            )
            cookies = b"\n".join(b"ffff" + line[4:] for line in result.stdout.splitlines())
            if cookies:
                subprocess.run(
                    ["xauth", "-f", str(authority), "nmerge", "-"],
                    input=cookies + b"\n", check=True, capture_output=True,
                )
            else:
                print("devcontainer: no X11 cookie found; authenticated X11 may fail", file=sys.stderr)
        else:
            raise ValueError("install xauth on the host to forward X11 credentials")
        volumes.append(bind(authority, "/home/vscode/.Xauthority"))
        environment["XAUTHORITY"] = "/home/vscode/.Xauthority"

    wayland = environ.get("WAYLAND_DISPLAY", "")
    if wayland:
        socket = Path(wayland)
        if not socket.is_absolute():
            runtime = environ.get("XDG_RUNTIME_DIR")
            if not runtime:
                raise ValueError("XDG_RUNTIME_DIR is required for a relative WAYLAND_DISPLAY")
            socket = Path(runtime) / socket
        if not socket.is_socket():
            raise ValueError(f"Wayland socket not found: {socket}")
        volumes.append(bind(socket, "/home/vscode/.runtime/wayland-0"))
        environment["WAYLAND_DISPLAY"] = "wayland-0"

    # Compose interpolates dollar signs even in JSON values.
    config = {"services": {"dev": {"environment": environment, "volumes": volumes}}}
    text = json.dumps(config, indent=2).replace("$", "$$")
    (directory / "display.json").write_text(text + "\n")


if __name__ == "__main__":
    try:
        prepare(Path(__file__).resolve().parent / ".local", os.environ)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(f"devcontainer: display setup failed: {error}")
