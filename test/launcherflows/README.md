# Search Tower native user-flow tests

The shared suite runs four scenarios on X11 and Wayland, each with 20 entries
**per mode**:

- Typing filters to the expected application; an unmatched suffix removes all
  results; Backspace restores the match.
- Escape closes the surface and exits without launching anything.
- Tab switches desktop → PATH → desktop, retaining the query and returning
  distinct results from each source.
- Enter executes the selected harmless fixture exactly once, closes the surface,
  and exits successfully.

Each scenario/dataset gets a fresh subprocess hosting the production Search
Tower runtime, components, renderer, backend, close handler, and tab sources.
This is runtime integration coverage, not a test of `cmd/main.go` argument
parsing or on-disk desktop-entry discovery. Desktop entries are deterministic
in-memory fixtures; PATH contains real isolated executable entries. History is
empty. No host applications are launched. Workers are bounded and reaped even
on assertion failures.

Input comes from XTEST on X11 and `wtype` on a private headless Sway compositor.
No framework automation/controller input shortcuts are used. State reporting is
read-only and acknowledged after rendering. Closure is checked with native X11
window lookup or Wayland compositor screencopy, as well as worker process exit.

## Running

Run each X11 scenario separately to retain the one-minute limit per invocation:

```bash
for scenario in Filter Escape Tab Enter; do
  xvfb-run -a go test -race -count=1 -timeout 1m -tags integration \
    -run "^TestSearchTowerX11${scenario}$" -v ./test/integration || exit 1
done
python3 test/wayland/run.py
```

The Wayland runner requires Sway, swaymsg, wtype, grim, and dbus-run-session,
creates its own private compositor, and fails if dependencies are unavailable.
Do not run native input tests against a desktop session. Both suites are included
in `./scripts/verify.sh`.

## Measurements

Every combination logs fixture-generation time, startup excluding fixtures,
scenario duration, and input-to-exit duration. Filtering logs complete-query
latency and each input-to-render acknowledgment; repeated input reports median,
p95, and maximum. Enter also reports input-to-command-marker latency.

Times include native input injection, filtering, rendering, and observation IPC,
not compositor presentation latency. Wayland injection includes a 100ms virtual
keyboard/keymap settle delay. Race-instrumented subprocess exit includes Go's
race-runtime exit delay. Marker timing uses filesystem wall-clock timestamps;
other elapsed timings use Go's monotonic clock. These are diagnostic samples,
not statistically rigorous benchmarks or machine-independent performance gates.
Correctness has bounded deadlines; no guessed millisecond budget is enforced.
