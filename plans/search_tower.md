# Search Tower: fast startup with cached entries

## Goal

Show an interactive launcher quickly on Wayland and X11 using a persistent application/command cache. Refresh entries in the background without blocking typing or losing the current query and selection.

## Implementation status

Implemented in the Search Tower executable:

- Cache-first runtime with SQLite at the requested path; missing or failed reads start with an empty results list, without synchronous discovery.
- Pure-Go SQLite driver; one versioned, environment-fingerprinted row stores the canonical desktop/PATH snapshot as JSON. A single atomic UPSERT replaces a generation. Normalized per-entry tables are unnecessary for the current full-snapshot/in-memory-search design.
- Startup cache reads use a 50 ms context deadline; SQLite lock waits are limited to 25 ms. Persistence runs in the background with a 250 ms deadline. Filesystem system calls themselves are not made interruptible by those deadlines.
- One cancellable refresh worker scans configured sources after initial component registration, publishes before persistence, and is joined on shutdown. Failed scans retain the existing snapshot.
- Sources, active mode, and usage history are held in Flux; immutable source replacement triggers redraw and preserves query/selected identity. Query-specific match spans are excluded from persistence.
- Visible-icon requests return fallback images immediately. A single cancellable worker with a bounded, deduplicated queue resolves artwork and publishes redraw requests; missing results are cached for the process lifetime.
- Background discovery follows NixOS application-root symlinks and executable symlinks. Existing icon traversal retains symlink-cycle protection and now supports cancellation.
- Startup logs report cache/history/preparation timing and the initial provider/draw/surface-update phases, surface show, and event-processing start. `-fallback-icons` isolates theme lookup.
- Regression coverage includes SQLite round trips, fingerprint/schema mismatch, corrupt data, lock contention, rollback/read isolation, cache misses, refresh failures, cancellation, selection preservation, and bounded icon work. Native X11 and headless Sway scenarios exercise real keyboard delivery while discovery and icon resolution remain blocked.

Remaining measurement/optional follow-ups: reproduce on the reported NixOS machine and compare cold/warm median/p95 against the original build; add compositor-presentation/input-arrival timestamps if deeper backend profiling is needed; index icon paths only if background lookup cost warrants it. No measured speedup on the user's machine is claimed. Corrupt SQLite files are logged and bypassed, not automatically deleted; remove the cache while the app is closed to rebuild it. History remains in its existing file.

## Baseline findings (before implementation)

- `apps/search_tower/cmd/main.go` calls `BuildSources` before `apputil.Launch`, so discovery blocks window creation.
- `apps/search_tower/sources.go` loads desktop entries synchronously, even when no desktop tab is configured.
- `apps/search_tower/tabs/desktop.go` recursively walks application directories and parses desktop files on every launch.
- `apps/search_tower/tabs/path.go` scans PATH directories and inspects file metadata during source construction, including for an initially inactive tab.
- `apps/search_tower/icons.component.go` caches decoded icons only in memory. Initial icon resolution is synchronous; an entry cache alone may not fix first-frame delays.
- These discovery paths are shared by both display backends. A Wayland-specific root cause is not yet established.

## Observed startup log (NixOS / Wayland, 2026-11-26)

| Event | Local timestamp | Elapsed from first supplied log |
| --- | --- | --- |
| Fonts found | 09:27:04.054546848 | 0 ms |
| Configured DejaVu Sans missing; fallback selected | 09:27:04.054659223–04.054677242 | ~0.11–0.13 ms |
| Creating bar surface | 09:27:04.054977349 | ~0.43 ms |
| Wayland surface created | 09:27:04.056528313 | ~1.98 ms |
| Component registration starts | 09:27:07.645122540 | ~3590.58 ms |
| Component registration completes | 09:27:07.645181696 | ~3590.63 ms |

The dominant observed gap is **3588.59 ms between surface creation and component registration**. Surface creation between its two log markers takes about 1.55 ms; registration itself takes about 0.06 ms. These wall-clock deltas locate a gap, not its precise cause or total process startup time.

Code inspection narrows the investigation:

- `toolkit/ui/framework_runtime.go`: `Run` calls `RenderFrame` before component registration, `surface.Show`, and the backend event loop. A slow initial render therefore postpones both showing the window and handling input. The measured gap also includes any remaining initialization after the surface-created log; instrument rather than attributing its entirety to rendering.
- Desktop/PATH discovery occurs before `apputil.Launch`, so it cannot explain this post-surface gap in the inspected startup flow. Its cost is unmeasured by the supplied log and may add further latency before the first line.
- `toolkit/tray/sni/resolver.component.go`: icon fallback recursively walks icon roots and follows symlinks, including NixOS profile links. Combined with synchronous per-icon resolution and a process-local cache, this is a concrete first-render suspect, not yet a confirmed bottleneck.
- The missing-font warning is followed by fallback selection in about 0.02 ms. It does not explain the observed gap; font discovery before the first line and later text layout/rasterization remain unmeasured.
- A created surface is not proof of a mapped/presented window. The log contains no first-presentation or input-ready marker and no comparable X11 run.

**Priority update:** instrument and fix the post-surface/initial-frame stall first. Keep SQLite entry caching as a separate improvement for pre-launch discovery; do not present it as the demonstrated fix for these 3.59 seconds.

## 1. Measure before changing behavior

Record monotonic timings for history load, desktop discovery, PATH discovery, cache read, backend initialization, initial icon resolution, first presented frame, and first accepted input. Initialize diagnostic logging early enough to capture pre-launch work.

Add start/end spans around runtime construction after surface creation, initial `RenderFrame`, tree building/layout, text measurement, icon lookup/decode, drawing/submission, component registration, `surface.Show`, event-loop readiness, and actual first presentation where supported. Record per-icon duration, root traversal counts, and cache hit/miss counts without logging every visited file. Use monotonic durations and correlate one startup/run identifier.

Run a diagnostic comparison with icon resolution replaced by immediate fallback images, then compare normal icons with text-only rendering if needed. This isolates icon I/O/decode from layout/text/backend work; it is a measurement switch, not a permanent removal of icons. Capture a CPU profile and execution trace if spans leave the stall unexplained; wall-time spans are essential because filesystem/compositor waits may not dominate CPU samples.

Compare X11 and Wayland with the same environment and dataset: empty application cache, warm application cache, and repeated launches. Report median and p95 across multiple runs; distinguish application-cache state from OS filesystem-cache state. Measure first presentation rather than merely returning from `Launch`.

Initial target: warm-cache first interactive frame below 150 ms on a documented reference machine, or at least a 50% reduction from baseline. Treat this as a measured target, not a guarantee.

## 2. Persistent SQLite snapshot

Introduce an app-owned repository interface, injected into the runtime/index loader. Keep SQLite and discovery policy in `apps/search_tower`; toolkit consumes only generic interfaces and must not import app packages. Inject scanner, clock, cache location, and repository dependencies for deterministic tests; introduce no package-level runtime state.

Store the database at `$XDG_CACHE_HOME/.config/search_tower/index.sqlite3`. If `XDG_CACHE_HOME` is unset or empty, use `$HOME/.cache/.config/search_tower/index.sqlite3`. Create the parent directories as needed. Use a maintained Go-compatible driver after checking build, licensing, and dependency implications for both backends.

Suggested schema:

- `metadata`: schema version, discovery-environment fingerprint, snapshot generation, last successful refresh.
- `desktop_entries`: stable source identity, source path, parsed name/generic name, executable, icon name, keywords, categories, and source metadata.
- `path_entries`: command name, resolved path, PATH precedence, and executable metadata.

Persist canonical discovery data, not query-specific matches or decoded images. Keep existing fuzzy matching and history ranking in memory. Do not replace launcher matching with SQLite FTS: it would change punctuation, metadata-field matching, and highlighting semantics.

Fingerprint all discovery inputs: ordered PATH, effective XDG data roots, home, and any locale or desktop-session settings used by parsing/filtering. Incompatible fingerprints or schemas must not serve an unrelated snapshot.

Use transactional snapshot replacement so readers never observe half a refresh. Bound database lock waits; another launcher instance must not stall window creation. Handle missing, corrupt, unsupported, locked, or unwritable databases with contextual logs and an in-memory fallback. Cache failures must not prevent launching.

Keep usage history in its current format initially. Moving history into SQLite is a separate migration, not required for startup improvements.

## 3. Cache-first startup and background refresh

1. Read a compatible snapshot without scanning desktop or PATH directories on the startup path.
2. Construct sources from cached values; refactor PATH construction so it can accept preloaded entries without scanning.
3. Open the window immediately. On a cache miss, show an empty/loading state rather than waiting for discovery.
4. Start one context-bound refresh worker after UI readiness. Scan only configured source types; publish partial desktop/PATH readiness separately if useful.
5. Build immutable replacement snapshots off the UI thread, persist successful snapshots, and publish through Flux actions on the runtime's supported update path.
6. Reapply the active query and history ranking. Preserve the active tab and selected stable identity; if the selected item disappeared, clamp selection safely.
7. On refresh failure retain the last usable snapshot and log the failing source. Never replace good cached data with an empty result caused by an unreadable directory. Distinguish legitimate removals from discovery failures.
8. Cancel and join workers on shutdown; do not let background work keep the launcher process alive. A launch closed before refresh completes may simply refresh again next time.

Do not mutate controller/source UI state directly from worker goroutines. Route replacement state through `flux.Store`, including the currently controller-held state needed for safe updates. Keep launching tied to the selected immutable item, and handle stale or removed executables safely without invoking a shell.

Start with a complete background rescan per invocation. Optimize incrementally only if measurements justify it: directory modification times alone cannot detect edits to existing desktop-file contents or executable permission changes.

## 4. Initial-frame stall: priority investigation and conditional fix

Given the supplied log, investigate this before implementing SQLite. If profiling shows icon resolution dominates first presentation, display fallback icons immediately and resolve only visible icons in a bounded, context-bound worker. A deliberately blocked icon resolver must not delay showing the fallback frame or accepting input. Publish readiness via the store and request redraw through the runtime. Cache icon-path lookups and negative results per provider; consider persistent path mappings only with theme/root invalidation. Do not persist backend resources.

Avoid recursively walking the same icon trees separately for each visible icon: build a reusable per-provider lookup index off the critical path if measurements justify it. Deduplicate requests, bound the queue, and preserve NixOS symlink traversal/cycle protection and theme precedence. Invalidate persistent icon mappings when effective roots, theme, or resolved NixOS profile targets change; distinguish an unknown lookup from a cached miss.

If icons are not responsible, use the measured spans to investigate text/layout, drawing/submission, or remaining runtime initialization. Do not move backend operations to arbitrary workers or reorder registration/show/event processing without checking backend lifecycle and thread-affinity requirements.

If startup remains slower specifically on Wayland, profile backend connection, output discovery, surface configuration, font initialization, and first presentation separately. Do not assume SQLite fixes compositor/backend latency.

## 5. Implementation order

1. Instrument the observed 3.59-second post-surface gap and unmeasured pre-launch work; reproduce on NixOS and compare X11.
2. Run fallback-icon isolation and profile the initial frame. Fix the measured bottleneck first; implement asynchronous icon loading if confirmed, with input-readiness regression tests.
3. Re-measure first presentation/input readiness before adding storage dependencies.
4. Implement repository interface, SQLite snapshots, schema/fingerprint validation, and fault tests for the separate discovery-cache improvement.
5. Add snapshot-based source constructors, Flux-backed replacement, background refresh lifecycle, and cache-first entry-point wiring; remove unconditional/inactive-source scans.
6. Benchmark cold/warm startup on both backends, report each change's contribution separately, and document remaining stalls.

## 6. Regression coverage and acceptance

- A blocked/slow icon resolver does not delay fallback first presentation, query focus, or actual backend keyboard input; icon completion redraws without resetting query/selection.
- Test deduplicated icon work, bounded concurrency, shutdown cancellation, negative-cache behavior, and NixOS symlink cycles/profile-target changes.
- Report the surface-created → initial-frame-complete → shown/presented → input-ready intervals before and after the fix; disappearance of the observed registration gap alone is not proof of interactivity.
- Warm startup renders cached items while a deliberately blocked scanner remains blocked; first input works before refresh finishes.
- Cache-miss startup is responsive and receives items after discovery completes.
- Refresh adds/removes/updates applications and PATH commands while preserving query, tab, history ordering, highlighting, and stable selection.
- Preserve desktop metadata field isolation and literal punctuation matching.
- Test changed environment fingerprints, schema mismatches, corrupt/locked/read-only databases, concurrent readers/writers, atomic rollback, partial discovery errors, and legitimate empty results.
- Test executable disappearance, permission changes, and PATH precedence changes.
- Test cancellation during discovery, database writes, and shutdown; no worker leaks or races.
- Test actual backend keyboard delivery during refresh, not only controller method calls. Exercise both X11 and Wayland where backend test infrastructure permits; report unavailable compositor tests explicitly.
- Ensure snapshot-hit startup does not invoke discovery and creates no inactive-source scanner work.
- Maintain or improve coverage; total coverage must remain at least 95%, with the configured verifier threshold enforced.

Run focused Go tests with `-race -count=1 -timeout 1m`. Before completing implementation run `gofmt -s -w .` and `./scripts/verify.sh`; completion requires exit 0. The original plan below records the intended investigation; implementation status above distinguishes shipped behavior from remaining measurements. Verification outcomes must be reported separately, without treating frame submission/show as proof of compositor presentation.
