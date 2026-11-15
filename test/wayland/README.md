# Isolated native Wayland smoke tests

From the repository root, as a **non-root** user:

```sh
python3 test/wayland/run.py
```

The devcontainer image installs the dependencies. On Debian Bookworm, an existing
container can be provisioned with:

```sh
sudo apt-get update
sudo apt-get install -y --no-install-recommends sway wtype grim dbus-daemon libgl1-mesa-dri
```

Go, Python 3, a C compiler, pkg-config, libwayland-dev, and libxkbcommon-dev are
also required and are already in the devcontainer image. No additional Go module
or dependency is introduced. This suite is separate from `test/integration`.

## Verifier integration and JSON output

Run the Wayland verifier step independently with:

```sh
./scripts/verify.sh integration_wayland
```

In the full verifier, `RUN_INTEGRATION` defaults to `true` and enables integration
checks, including Wayland. `RUN_WAYLAND` also defaults to `true`;
`RUN_WAYLAND=false` disables only the Wayland step, leaving other integration
checks enabled. `RUN_INTEGRATION=false` disables integration checks altogether.
The Wayland-only step does not use or require Xvfb: it starts its own headless
Sway compositor.

The full verifier invokes the harness with `--json`. This mode is also available
standalone:

```sh
python3 test/wayland/run.py --json
```

It replaces Go's `-v` flag with `-json`, keeping stdout exclusively for Go test
JSON. Harness status messages, errors, and failure compositor logs go to stderr.
Without `--json`, the harness retains verbose Go test output and status messages
on stdout. Use `python3 test/wayland/run.py --help` for CLI usage.

## Isolation and bounds

The harness creates a private temporary tree under `/tmp`, including a 0700
`XDG_RUNTIME_DIR`, config, cache, compositor log, and test temporary files. It
clears inherited display, Wayland FD, Sway IPC, Xauthority, and session D-Bus
variables. It never modifies or probes a host display socket, generated
`.devcontainer/.local` files, or host access controls.

Sway runs with an explicit minimal config, `xwayland disable`, `DISPLAY` unset,
`WLR_BACKENDS=headless`, one 800×600 output, and `WLR_RENDERER=pixman`. D-Bus is a
new `dbus-run-session` session, not the host session. Mesa software rendering is
also forced; no GPU, input device, `/dev/uinput`, privileged container, or host
session service is required. `--unsupported-gpu` bypasses Sway 1.7's startup
rejection of NVIDIA kernel modules, even when only headless/pixman is requested;
it does not enable GPU rendering.

The `sway --version` probe has a five-second timeout. Readiness requires both
new private sockets and an active `HEADLESS-1` reported by private Sway IPC within
15 seconds. IPC/input/screencopy commands have
three-second deadlines. The test invocation is:

```sh
go test -race -count=1 -timeout 1m -tags integration,wayland -v ./test/wayland/...
```

The harness additionally limits the whole Go invocation (including compilation)
to 150 seconds. It terminates and then kills its own process groups on success,
failure, timeout, SIGINT, or SIGTERM, then deletes the private tree. Failure prints
the compositor log before deletion. A forced SIGKILL cannot be cleaned up by any
in-process signal handler. Run via the harness: direct Go invocation skips unless
its explicit opt-in environment marker is present.

## What is checked

Tests consume `display.Backend` through `wayland.NewBackend()` and require
`integration && wayland && !x11 && cgo`:

- Init, initial configure, SHM update/presentation, resize, invalidate, hide,
  remap, surface destruction, idempotent close, backend close and re-init.
- Top and bottom full-width panel roles: correct configured width and workspace
  exclusion, with reservation removed on surface destruction.
- Normal role: centered layer-shell overlay, not an xdg toplevel, without
  workspace exclusion.
- Actual output pixels via `grim`/wlroots screencopy: visible frame color at the
  expected position, black background while hidden/closed, frame restored on
  remap. The screenshot stays in memory.
- Native key delivery using `wtype`'s supported virtual-keyboard protocol before
  and after normal-role remap.
- Pointer delivery using supported Sway IPC cursor commands **only if** the seat
  advertises pointer capability; otherwise that subtest explicitly skips.

Validated on Debian 12 with Sway **1.7**, wlroots **0.15.1**, wayland-client
**1.21.0**, and xkbcommon **1.5.0**. This compositor retains panel exclusive-zone
workspace geometry while the layer is unmapped. Therefore hide is verified with
screencopy rather than assuming reservation release. The stock headless seat
advertises no pointer device, so pointer tests skip: `wtype` supplies only a
keyboard, and IPC cursor commands do not create a `wl_pointer` capability. No
pointer success is claimed without a supported virtual-pointer device/tool.

The backend currently logs expected event-loop deadline cancellation at ERROR
level; those messages accompany successful bounded pump checks and do not
indicate a failed assertion.
