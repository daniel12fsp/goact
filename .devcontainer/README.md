# Linux GUI development container

## Start

Requires a **native Linux Docker Engine**, Docker Compose v2, a Dev Containers
client, and Python 3 on the host. For X11 (including XWayland), install `xauth`
on the host. Run the client from your graphical session so it inherits `DISPLAY`,
`XAUTHORITY` (if set), `WAYLAND_DISPLAY`, and `XDG_RUNTIME_DIR`.

Open this repository with your client's **Reopen in Container** action. The host
initialization script generates ignored `.local/display.json` and an X11 cookie
file before Compose starts. Rebuild/reopen after switching desktop sessions or
restarting your display server: socket bind mounts and credentials need refreshing.

- **X11:** forwards the current `/tmp/.X11-unix/X…` socket and a private copy of
  that display's authentication cookies. Local displays such as `:0` and `:1.0`
  are supported; SSH/TCP displays are not.
- **Wayland:** forwards only the current compositor socket, not the entire host
  runtime directory. Both relative and absolute `WAYLAND_DISPLAY` paths work.
- **Headless:** with both display variables unset, no display sockets are mounted.
  Xvfb and an isolated headless Sway harness are available for integration tests.

The container runs as a non-root user; Dev Containers synchronizes its UID with
the Linux host so Wayland's per-user socket permissions work. Rootless/user-remapped
Docker may require additional UID mapping configuration. Docker Desktop, remote
Docker daemons, macOS, Windows, and WSLg are not covered by this configuration.

## Use

```sh
go run ./apps/demo
xdpyinfo        # X11 connection check
wayland-info   # Wayland connection check
./scripts/verify.sh
```

The image includes Go 1.26.2 (matching `go.work`), the C build toolchain, fonts,
X11/Wayland development libraries and diagnostic tools, and Xvfb. The verifier
also requires a `golangci-lint` installation compatible with the repository's
v1 configuration and Go version; this image does not select or migrate that linter.

The native Wayland displayer is opt-in (`wayland && !x11`, with cgo).
`wayland.NewBackend()` exposes the display interface; application composition and
registration remain the caller’s responsibility. Existing X11 application paths
still require XWayland and `DISPLAY`. Forwarding a socket does not select a backend.

### Pi coding agent

The image includes Node.js 24 and the `pi` CLI from
`@earendil-works/pi-coding-agent` (pinned to version 1.5.2). Rebuild the devcontainer
after pulling this change, then launch it from the workspace:

```sh
pi --version
pi
```

Use `/login` inside Pi to authenticate with a supported provider, or set your
provider's API key in the container environment at runtime. Provider requests may
send repository content to that provider and incur usage charges. No credentials
are baked into the image or mounted from the host. Pi stores user configuration,
sessions, and login credentials under `/home/vscode/.pi`; this directory is not
persisted across container replacement. The repository's `.pi/settings.json`
remains available through the workspace mount.

The Docker build argument `PI_VERSION` controls the installed release. The image
build runs `pi --version` as the non-root `vscode` user to check the installation.

### Headless native Wayland tests

```sh
python3 test/wayland/run.py
```

This uses the image’s Sway, D-Bus daemon/session runner, `wtype`, `grim`, Python 3,
and software-rendering dependencies. It starts its own bounded headless/pixman
Sway and D-Bus session, disables Xwayland, unsets `DISPLAY`, and uses private
runtime/temp directories. No host sockets or `.local/` files are changed.
Tests cover panel/normal-role lifecycle, actual rendered pixels, and native
keyboard delivery. Pointer subtests explicitly skip when the headless seat has
no pointer capability. See [`test/wayland/README.md`](../test/wayland/README.md)
for bounds, the Debian Sway 1.7 behavior validated, and exact test flags.
This harness is separate from the existing Xvfb integration tests; verifier
integration is left to the parent change.

Host setup regression tests can be run without building the image:

```sh
python3 -m unittest discover -s .devcontainer -p 'test_*.py' -v
```

## Security and troubleshooting

No privileged container, host networking, or `xhost +` is used. Display access is
still powerful: X11 clients can observe/interact with the desktop. Only open
trusted code in this container. `.local/` contains private cookies; do not commit
or share it. The Docker build context excludes these generated files. Remove
`.local/` when no longer needed.

For an X11 authentication failure, check `xauth nlist "$DISPLAY"` on the host.
If your desktop uses a non-default cookie file, export `XAUTHORITY` before starting
the Dev Containers client. Do not disable X server access controls.

For a Wayland permission failure, compare `id -u` inside/outside the container and
check host socket ownership. No GPU devices, session D-Bus, audio sockets, or
window-manager IPC sockets are forwarded. Rendering uses software where needed;
features depending on those services require separate, explicit configuration.
