# Product Requirements Document: Fyne Display Backend Integration

---

## Document Header

**Product/Feature Name:** Fyne Display Backend Integration
**Status:** Draft
**Author:** Project Team
**Stakeholders:** my_bar maintainers, Contributors
**Date Created:** 2026-04-10
**Last Updated:** 2026-04-10
**Version:** 1.0

---

## Executive Summary

**One-liner:** Replace X11/Wayland-specific display backends with Fyne GUI toolkit for cross-platform support and simplified build process.

**Overview:** my_bar currently relies on custom X11 and Wayland backends with direct X11 window management and XEmbed protocol for system tray icons. This creates significant maintenance overhead, build complexity (cgo dependencies), and limits platform portability. By migrating to Fyne, we gain a cross-platform GUI abstraction layer that handles window management, rendering, and event processing across Linux, macOS, and Windows.

**Quick Facts:**
- **Target Users:** Developers building and deploying my_bar
- **Problem Solved:** Platform-specific code maintenance burden, complex build dependencies
- **Key Metric:** Reduction in platform-specific code lines, build time improvement
- **Target Launch:** 4 weeks from start

---

## Problem Statement

### The Problem

my_bar's display layer consists of two custom backends: X11 (`internal/display/x11.go`) and Wayland (`internal/display/wayland.go`). These backends require:
- Platform-specific X11 window management via `github.com/jezek/xgb` library
- Custom rendering pipeline converting `RenderTree` to pixel buffers
- Manual X11 strut property management for dock/panel mode
- XEmbed protocol implementation for system tray icons (`internal/display/tray/`)

This architecture creates several pain points:
1. **Linux-only support** - No path to Windows or macOS deployment
2. **Complex build requirements** - cgo, X11 development headers, platform-specific libraries
3. **Maintenance overhead** - ~2000+ lines of X11-specific code to maintain
4. **Fragile X11 integration** - XEmbed protocol edge cases, selection ownership races

### Current State

**Display Architecture:**
```
internal/display/
├── backend.go        # DisplayBackend interface
├── x11.go            # X11-specific implementation (~800 lines)
├── wayland.go        # Wayland-specific implementation (~400 lines)
└── tray/
    ├── x11_tray.go   # XEmbed protocol implementation (~600 lines)
    ├── icon.go       # Tray icon management
    └── protocol.go   # X11 atoms, selection handling
```

**Module Dependencies on X11:**
- `traybar` module requires `xproto.Window` and X11 connection
- `BarSurface.Update()` passes `*image.RGBA` buffer rendered by custom pango/font handling
- Click handling requires manual coordinate mapping

**Build Complexity:**
- Requires `libx11-dev`, `libxrandr-dev` on Linux
- Requires cgo compilation
- `go.mod` includes `github.com/jezek/xgb` dependency

### Impact

**Developer Impact:**
- Build failures on systems without X11 development libraries
- No cross-compilation support for other platforms
- Significant code review burden for X11-specific changes

**Maintenance Impact:**
- X11 backend has accumulated workarounds for WM-specific bugs
- XEmbed implementation requires periodic fixes for new tray icon implementations
- Testing requires X11 display environment

### Why Now?

1. **Fyne maturity** - Fyne v2 has stable desktop support including dock/panel window types
2. **Codebase readiness** - Clean `DisplayBackend` and `BarSurface` interfaces allow incremental migration
3. **Simplification opportunity** - Remove X11 tray code entirely, reducing scope
4. **Future extensibility** - Fyne enables potential macOS/Windows builds

---

## Goals & Objectives

### Business Goals

1. **Cross-Platform Foundation:** Enable future my_bar deployments on macOS and Windows by abstracting platform-specific display code
2. **Reduced Maintenance Burden:** Remove X11-specific code paths, reducing lines of code to maintain by ~30%
3. **Simplified Build Process:** Eliminate cgo and X11 library dependencies for core bar functionality

### User Goals

1. **Simpler Builds:** Developers can build my_bar with `go build` without installing X11 development headers
2. **Consistent Behavior:** Window positioning and rendering behave consistently without WM-specific workarounds
3. **Easier Installation:** Reduce package dependencies for distribution

### Non-Goals

1. **Automatic cross-platform builds** - This PRD focuses on backend replacement; platform ports are follow-up work
2. **Feature additions** - No new module capabilities beyond what exists today
3. **Performance optimization** - Maintain current render/update cycle, not optimize frame rates
4. **Wayland-native tray** - System tray icons removed from scope (see Out of Scope)

---

## User Personas

### Primary Persona: my_bar Developer

**Demographics:**
- Role: Software developer, Linux desktop user
- Tech savviness: High
- Environment: Arch Linux, NixOS, or other Linux distributions

**Behaviors:**
- Builds my_bar from source for customization
- Runs my_bar as part of their daily desktop environment
- May contribute patches or modules

**Needs & Motivations:**
- Quick build cycle with minimal dependencies
- Clear documentation for display configuration
- Stable bar behavior across window manager changes

**Pain Points:**
- "Had to install libx11-dev just to compile"
- "Build fails in CI without Xvfb setup"
- "Can't test on macOS laptop without VM"

**Quote:** _"I just want to build and run the bar without wrestling with X11 headers."_

### Secondary Persona: Distribution Packager

**Demographics:**
- Role: Linux distribution maintainer
- Tech savviness: High
- Focus: Package dependencies and build reproducibility

**Behaviors:**
- Creates distribution packages (Arch AUR, Nix derivation, Debian package)
- Runs automated builds in clean chroots/containers
- Tests install/upgrade scenarios

**Needs & Motivations:**
- Minimal runtime dependencies
- Reproducible builds across environments
- Clear dependency specification in go.mod

**Pain Points:**
- cgo builds complicate cross-compilation
- X11 development headers required at build time
- Version drift between X11 libraries causes subtle bugs

---

## User Stories & Requirements

### Epic: Display Backend Migration

#### Must-Have Stories (P0)

##### Story 1: Fyne Backend Implementation

**User Story:**
```
As a my_bar developer,
I want a Fyne-based display backend,
So that I can build and run my_bar without X11-specific dependencies.
```

**Acceptance Criteria:**
- [ ] Given Fyne is added as dependency, when `go build` runs, then compilation succeeds without cgo
- [ ] Given `display = "fyne"` in config, when my_bar starts, then a dock-type window appears with configured height
- [ ] Given bar is positioned top/bottom/left/right, when Fyne backend initializes, then window appears at correct screen edge
- [ ] Given modules output `RenderTree`, when `Update()` is called, then visual output matches X11 backend output

**Priority:** Must Have (P0)
**Effort:** L
**Dependencies:** None

---

##### Story 2: Module Rendering with Fyne

**User Story:**
```
As a my_bar developer,
I want RenderTree converted to Fyne canvas objects,
So that modules continue to display correctly after migration.
```

**Acceptance Criteria:**
- [ ] Given `NodeText` in RenderTree, when rendered via Fyne, then text appears with correct font/color from config
- [ ] Given `NodeIcon` in RenderTree, when rendered via Fyne, then icon appears with correct size/alignment
- [ ] Given `NodeContainer` with children, when rendered via Fyne, then layout matches flexbox-like positioning
- [ ] Given `NodeProgress` in RenderTree, when rendered via Fyne, then progress bar displays correctly

**Priority:** Must Have (P0)
**Effort:** M
**Dependencies:** Story 1

---

##### Story 3: Click Event Handling

**User Story:**
```
As a my_bar user,
I want to click on module elements,
So that I can interact with widgets like workspace switcher and volume control.
```

**Acceptance Criteria:**
- [ ] Given RenderTree with `Action` on node, when clicked, then `ClickHandler` receives correct x/y coordinates
- [ ] Given multiple clickable regions, when clicking at position (x,y), then correct region's action triggers
- [ ] Given widget with toggle action, when clicked twice, then state toggles between on/off

**Priority:** Must Have (P0)
**Effort:** M
**Dependencies:** Story 2

---

##### Story 4: X11 Strut Compatibility

**User Story:**
```
As a my_bar user on Linux,
I want the bar to reserve screen space,
So that maximized windows don't overlap with my bar.
```

**Acceptance Criteria:**
- [ ] Given Linux with X11, when bar window created, then `_NET_WM_WINDOW_TYPE_DOCK` property is set
- [ ] Given bar positioned at top, when strut property set, then maximized windows avoid bar region
- [ ] Given bar positioned at bottom, when strut property set, then maximized windows avoid bar region

**Priority:** Must Have (P0)
**Effort:** M
**Dependencies:** Story 1
**Notes:** Requires cgo for X11 calls even with Fyne backend; Linux-only feature

---

##### Story 5: Traybar Module Removal

**User Story:**
```
As a my_bar maintainer,
I want X11 tray code removed,
So that build complexity is reduced without unmaintained features.
```

**Acceptance Criteria:**
- [ ] Given my_bar build, when compiling, then no X11/XEmbed dependencies remain in go.mod
- [ ] Given config with `modules.order` containing "traybar", when bar loads, then graceful skip or warning logged
- [ ] Given internal/display/tray/ directory, when migration complete, then directory deleted

**Priority:** Must Have (P0)
**Effort:** S
**Dependencies:** Story 1

---

#### Should-Have Stories (P1)

##### Story 6: Font Resource Management

**User Story:**
```
As a my_bar developer,
I want config fonts loaded via Fyne's resource system,
So that font handling is consistent with Fyne's rendering pipeline.
```

**Acceptance Criteria:**
- [ ] Given font path in config, when Fyne backend initializes, then font loaded as Fyne resource
- [ ] Given missing font file, when loading fonts, then fallback to system default with logged warning
- [ ] Given font size in config, when rendering text, then correct size applied to Fyne canvas text

**Priority:** Should Have (P1)
**Effort:** S
**Dependencies:** Story 2

---

##### Story 7: Backend Auto-Detection

**User Story:**
```
As a my_bar developer,
I want display backend auto-detection updated,
So that Fyne is selected when appropriate.
```

**Acceptance Criteria:**
- [ ] Given `display = "auto"` in config, when Linux X11 detected, then Fyne backend runs (with X11 strut)
- [ ] Given `display = "auto"` in config, when Wayland detected, then Fyne backend runs (no strut)
- [ ] Given `display = "fyne"` in config, when bar starts, then Fyne backend used explicitly

**Priority:** Should Have (P1)
**Effort:** S
**Dependencies:** Story 1

---

#### Nice-to-Have Stories (P2)

##### Story 8: Wayland Strut Alternative

**User Story:**
```
As a my_bar user on Wayland,
I want the bar to work with layer-shell protocol,
So that bar reserves space correctly on Wayland compositors.
```

**Acceptance Criteria:**
- [ ] Given Wayland compositor with layer-shell support, when bar starts, then layer surface created at correct layer
- [ ] Given bar positioned, when layer-shell configured, then exclusive zone set for reserved space

**Priority:** Nice to Have (P2)
**Effort:** L
**Dependencies:** Story 1
**Notes:** Requires layer-shell Go bindings; complex integration; defer to Phase 2

---

### Functional Requirements

| Req ID | Description | Priority | Status |
|--------|-------------|----------|--------|
| FR-001 | DisplayBackend interface implemented with Fyne | Must Have | Open |
| FR-002 | BarSurface interface implemented for Fyne windows | Must Have | Open |
| FR-003 | RenderTree to Fyne canvas conversion | Must Have | Open |
| FR-004 | Click event routing to ClickHandler | Must Have | Open |
| FR-005 | X11 strut property support (Linux only) | Must Have | Open |
| FR-006 | Config display type detection for Fyne | Should Have | Open |
| FR-007 | Font loading via Fyne resources | Should Have | Open |
| FR-008 | Layer-shell support for Wayland | Nice to Have | Open |

### Non-Functional Requirements

| Req ID | Category | Description | Target |
|--------|----------|-------------|--------|
| NFR-001 | Performance | Bar render time | Same as X11 backend (~16ms budget) |
| NFR-002 | Performance | Memory overhead | < 50MB baseline |
| NFR-003 | Compatibility | Go version | 1.21+ |
| NFR-004 | Compatibility | Fyne version | v2.4+ |
| NFR-005 | Build | Compilation | No cgo required for core builds |
| NFR-006 | Test | Test coverage | Maintain or improve current coverage |

---

## Success Metrics

### Key Performance Indicators (KPIs)

#### Primary Metric (North Star)

**Metric:** Lines of platform-specific code removed
**Definition:** Count of deleted lines in `internal/display/x11.go`, `internal/display/wayland.go`, `internal/display/tray/*`, related cgo code
**Current Baseline:** ~2500 lines of X11/Wayland-specific code
**Target:** < 500 lines remaining (X11 strut support only)
**Why This Metric:** Directly measures simplification goal

#### Secondary Metrics

| Metric | Current | Target | Timeframe |
|--------|---------|--------|-----------|
| Build dependencies | 4 (libx11-dev, libxrandr-dev, libpango, xgb) | 1 (fyne) | Launch |
| Build time (clean) | ~15s | ~10s | Launch |
| Platform support | Linux X11 only | Linux X11/Wayland, Fyre base for others | Launch |
| Test execution | Requires Xvfb in CI | No display required for unit tests | Launch |

### Measurement Framework

**Acquisition:**
- N/A (internal developer tool)

**Activation:**
- Successful first build without X11 dev headers

**Retention:**
- Continued use of my_bar with new backend
- Active development/contribution continues

**Revenue:**
- N/A

**Referral:**
- N/A

### Analytics Implementation

**Events to Track:**
- Backend initialization: which backend selected (fyne/x11/wayland)
- Window creation success/failure
- Render cycle timing
- Click event handling errors

**Dashboards:**
- CI build times dashboard
- Issue tracker: "build" label issues count

---

## Scope

### In Scope

**Phase 1 (Core Migration):**
- FyneBackend implementing DisplayBackend interface
- FyneBarSurface implementing BarSurface interface
- RenderTree to Fyne canvas conversion
- Click event routing
- X11 strut support via cgo (Linux-only)

**Phase 2 (Cleanup):**
- Remove internal/display/x11.go
- Remove internal/display/wayland.go
- Remove internal/display/tray/ directory
- Remove traybar module or convert to stub
- Remove github.com/jezek/xgb from go.mod

**Phase 3 (Polish):**
- Update config documentation
- Update AGENTS.md build instructions
- Verify all modules work with Fyne backend
- Performance regression testing

### Out of Scope

**Explicitly Excluded:**

1. **System Tray Icons (XEmbed)**
   - Why excluded: XEmbed is X11-specific protocol; Fyne doesn't implement; would require maintaining X11 code
   - Alternative: Users can use external tray applications; StatusNotifier protocol could be added in future PRD

2. **Windows/macOS Builds**
   - Why excluded: Requires additional platform testing; strut equivalent APIs differ
   - Future: After Fyne backend stable, create separate PRD for platform ports

3. **Wayland Layer-Shell**
   - Why excluded: Requires wlr-layer-shell-unstable-v1 protocol bindings; significant additional work
   - Future: Can be addressed in follow-up if demand exists

4. **Performance Optimization**
   - Why excluded: Focus is on correctness first; Fyne's rendering may differ in performance characteristics
   - Future: Benchmark and optimize after migration complete

### Future Considerations

**Potential Future Enhancements:**
- StatusNotifierItem protocol for cross-desktop tray icons (DBus-based)
- Native macOS menu bar integration via Fyne
- Windows taskbar integration
- Hardware-accelerated rendering configuration
- Fyne theme integration with bar colors

---

## Technical Considerations

### High-Level Architecture

```
                    ┌─────────────────────────────────────┐
                    │            my_bar main              │
                    │        (module orchestration)       │
                    └─────────────────────────────────────┘
                                      │
                                      ▼
                    ┌─────────────────────────────────────┐
                    │          display.Backend            │
                    │         (interface unchanged)       │
                    └─────────────────────────────────────┘
                                      │
                    ┌─────────────────┼─────────────────┐
                    ▼                 ▼                 ▼
            ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
            │ FyneBackend  │ │   X11Backend │ │ WaylandBackend│
            │   (new)      │ │  (deprecated)│ │  (deprecated) │
            └──────────────┘ └──────────────┘ └──────────────┘
                    │
                    ▼
            ┌──────────────┐
            │ FyneBarSurface│
            │   (new)       │
            └──────────────┘
                    │
        ┌───────────┼───────────┐
        ▼           ▼           ▼
    ┌────────┐ ┌────────────┐ ┌────────────┐
    │ Canvas │ │ ClickEvents │ │ X11Strut   │
    │Objects │ │  Router     │ │ (cgo, Linux│
    └────────┘ └────────────┘ └────────────┘
```

**Key Architectural Decisions:**

1. **Interface Preservation:** `DisplayBackend` and `BarSurface` interfaces unchanged; Fyne implementations added alongside existing
2. **Incremental Migration:** Both backends coexist during transition; switch via config
3. **X11 Strut Isolation:** Linux-specific strut code in separate file with build tags
4. **RenderTree Abstraction:** Existing `module.RenderTree` and `module.Node` types remain; new converter creates Fyne objects

### Technology Stack

**Existing:**
- Go 1.21+
- `github.com/jezek/xgb` - X11 protocol implementation
- `github.com/golang/freetype` - Font rendering
- Custom image buffer rendering

**New:**
- `fyne.io/fyne/v2` - Cross-platform GUI toolkit
- Fyne's text/canvas packages for rendering
- Fyne's window/app for display management

**Removed:**
- `github.com/jezek/xgb` dependency
- Custom X11 window management code
- XEmbed protocol implementation

### API Requirements

**No API Changes Required**

The `DisplayBackend` interface remains unchanged:
```go
type DisplayBackend interface {
    Init(cfg *DisplayConfig) error
    CreateBar(opts BarOptions) (BarSurface, error)
    ProcessEvents() error
    Close() error
    Name() string
}
```

The `BarSurface` interface remains unchanged:
```go
type BarSurface interface {
    SetSize(width, height int) error
    SetPosition(x, y int) error
    Show() error
    Hide() error
    Invalidate() error
    Close() error
    Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error) error
    GetX11Connection() interface{}
}
```

**Note:** `Update()` signature may need adjustment for Fyne canvas objects vs. `*image.RGBA`. This is an internal implementation detail.

### Security Requirements

- **No changes** - Capability security model unchanged
- **Module sandbox** - Continues to enforce declared capabilities
- **No network/filesystem changes** - Fyne backend doesn't require new capabilities

### Performance Requirements

- **Render Time:** < 16ms per frame (same as current)
- **Event Latency:** Click handlers respond in < 50ms
- **Startup Time:** < 500ms to first visible frame
- **Memory:** < 50MB idle (excluding module-specific allocations)

### Data Considerations

**No Data Migration Required**

- Configuration format unchanged
- Module RenderTree types unchanged
- Bar state management unchanged

---

## Design & UX Requirements

### User Experience Principles

1. **Zero Visible Change:** End users should see identical bar appearance and behavior
2. **Simpler Configuration:** `display = "fyne"` as new recommended default
3. **Transparent Fallback:** If Fyne init fails, clear error message (no silent fallback)

### Visual Design

**No Design Changes**
- Module rendering output visually identical
- Color schemes, fonts, spacing unchanged
- Configuration parameters unchanged

### Interaction Patterns

**No Interaction Changes**
- Click handling works identically
- Module actions unchanged
- Workspace/volume/datetime interactions preserved

### Accessibility (a11y)

**Requirements:**
- Fyne window accessible via assistive technologies (Fyne handles this)
- Click regions preserved with same coordinates
- High contrast support via existing color config

---

## Timeline & Milestones

**Target Launch Date:** 2026-05-10 (4 weeks from start)

### Phases

| Phase | Deliverables | Owner | Start Date | End Date |
|-------|-------------|-------|------------|----------|
| **Phase 1: Core Infrastructure** | FyneBackend, FyneBarSurface, DisplayBackend registration | Engineering | Week 1 | Week 1 |
| **Phase 2: Rendering** | Canvas renderer, font integration, click events | Engineering | Week 1 | Week 2 |
| **Phase 3: Dock Mode** | X11 strut support, window positioning | Engineering | Week 2 | Week 2 |
| **Phase 4: Integration Testing** | Module smoke tests, multi-module tests | Engineering/QA | Week 3 | Week 3 |
| **Phase 5: Cleanup** | Remove old backends, update docs | Engineering | Week 4 | Week 4 |

### Key Milestones

- **Week 1, Day 3:** FyneBackend compiles and creates window
- **Week 2, Day 3:** Datetime module renders correctly in Fyne window
- **Week 3, Day 5:** All modules working with Fyne backend
- **Week 4, Day 3:** Old backends removed, PR ready for review
- **Week 4, Day 5:** Documentation updated, PR merged

---

## Risks & Mitigation

| Risk | Impact | Probability | Mitigation Strategy | Owner |
|------|--------|------------|---------------------|-------|
| Fyne's dock/panel mode doesn't work correctly on some WMs | High | Medium | Maintain X11 strut cgo code separately; test on multiple WMs (i3, Sway, Hyprland, GNOME) | Engineering |
| Fyne rendering performance insufficient | High | Low | Benchmark early; fallback to custom canvas if needed | Engineering |
| Click coordinate mapping differs from X11 | Medium | Medium | Thorough integration testing; pixel-coordinate comparison tests | Engineering |
| Fyne dependency version conflicts | Medium | Low | Pin Fyne version in go.mod; vendor if necessary | Engineering |
| X11 strut code requires complex cgo | Medium | Medium | Isolate in separate file with build tags; thorough testing | Engineering |
| Users rely on traybar module | High | High | Document removal clearly; provide migration guide for StatusNotifier alternatives | PM/Engineering |

### Contingency Plans

**If Fyne dock mode proves insufficient:**
- Action plan: Keep X11 backend as fallback; document manual display selection
- Decision maker: Project maintainer
- Trigger: Week 2 testing shows WM incompatibility affecting >20% of test environments

**If performance regression significant:**
- Action plan: Profile Fyne rendering; implement custom canvas if needed; maintain render loop budget
- Decision maker: Engineering lead
- Trigger: >25% increase in render time benchmarks

---

## Dependencies & Assumptions

### Dependencies

**Internal:**
- [ ] DisplayBackend and BarSurface interfaces stable (verified)
- [ ] RenderTree and Node types stable (verified)
- [ ] Existing module output compatible (to be verified)

**External:**
- [x] Fyne v2.4+ available and stable (verified)
- [x] Fyne supports borderless, dock-type windows (verified)
- [x] Fyne provides canvas object renderingAPI (verified)

### Assumptions

- Fyne's `NewApp()` and window management don't conflict with existing X11 event loop (to be verified in Phase 1)
- Fyne's text rendering quality is acceptable for bar use case (to be tested in Phase 2)
- Users accepting traybar module removal without blocker issues (documented in changelog)
- Linux is primary (only) target platform for dock mode (Windows/macOS dock mode out of scope)

---

## Open Questions

- [ ] **ClickRegion mapping**
  - **Context:** Fyne uses its own coordinate system for canvas objects
  - **Options:** (1) Convert Fyne coordinates back to bar coordinates; (2) Rewrite ClickRegion system with Fyne objects
  - **Owner:** Engineering
  - **Deadline:** Week 2

- [ ] **image.RGBA vs Fyne Canvas**
  - **Context:** Current `BarSurface.Update()` takes `*image.RGBA`; Fyne uses canvas objects
  - **Options:** (1) Keep image.RGBA, convert in Fyne code; (2) Change interface to return canvas objects; (3) Create internal canvas representation
  - **Owner:** Engineering
  - **Decision:** Keep `*image.RGBA` interface; Fyne implementation converts internally

- [ ] **Fyne main loop integration**
  - **Context:** Fyne has its own event loop (`app.Run()`); my_bar has custom event processing via `ProcessEvents()`
  - **Options:** (1) Run Fyne loop in goroutine; (2) Use Fyne's callback-based model; (3) Hybrid approach
  - **Owner:** Engineering
  - **Deadline:** Week 1

- [ ] **Traybar deprecation messaging**
  - **Context:** Removing traybar affects users currently using it
  - **Options:** (1) Silent removal with changelog entry; (2) Log warning if traybar in config; (3) Keep stub module that logs "not supported"
  - **Owner:** PM
  - **Decision:** Keep stub module that logs "traybar module not supported with Fyne backend"

---

## Stakeholder Sign-Off

| Stakeholder | Role | Review Status | Approved | Date |
|------------|------|---------------|----------|------|
| TBD | Project Maintainer | ⏳ Pending | ☐ | - |
| TBD | Engineering Lead | ⏳ Pending | ☐ | - |
| TBD | QA | ⏳ Pending | ☐ | - |

---

## Appendix

### References

- [PLAN_FYNE_INTEGRATION.md](../PLAN_FYNE_INTEGRATION.md) - Implementation plan
- [Fyne Documentation](https://developer.fyne.io/)
- [Fyne Window API](https://pkg.go.dev/fyne.io/fyne/v2#Window)
- [X11 Strut Specification](https://specifications.freedesktop.org/wm-spec/wm-spec-latest.html#idm4644

### Related Documents

- [AGENTS.md](../AGENTS.md) - Developer guidelines
- [internal/display/backend.go](../internal/display/backend.go) - DisplayBackend interface
- [internal/bar/bar.go](../internal/bar/bar.go) - Bar orchestration

### Glossary

- **DisplayBackend:** Interface for creating and managing the bar's display surface
- **BarSurface:** Interface for a specific bar window instance
- **RenderTree:** Tree structure of nodes representing module visual output
- **Strut:** X11 window property for reserving screen space (dock/panel behavior)
- **XEmbed:** X11 protocol for embedding windows (used for system tray icons)
- **Capability:** Module permission declaration (filesystem, network, ipc, exec)

### Change Log

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-04-10 | AI Assistant | Initial draft |