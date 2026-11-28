package searchtower

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"search_tower/tabs"
	"toolkit/flux"
	uicomponent "toolkit/ui/components"
)

type scannerFunc func(context.Context, Config) (EntrySnapshot, error)

func (f scannerFunc) Scan(ctx context.Context, config Config) (EntrySnapshot, error) {
	return f(ctx, config)
}

type repositoryStub struct {
	snapshot EntrySnapshot
	hit      bool
	loadErr  error
	saveErr  error
	saves    atomic.Int32
}

func (r *repositoryStub) Load(context.Context, string) (EntrySnapshot, bool, error) {
	return r.snapshot, r.hit, r.loadErr
}
func (r *repositoryStub) Save(context.Context, string, EntrySnapshot) error {
	r.saves.Add(1)
	return r.saveErr
}

func TestCachedRuntimeRendersAndAcceptsInputDuringDiscovery(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	scanner := scannerFunc(func(ctx context.Context, _ Config) (EntrySnapshot, error) {
		close(started)
		select {
		case <-release:
			return EntrySnapshot{Desktop: []tabs.DesktopEntry{{Name: "Editor new", Exec: "editor"}}}, nil
		case <-ctx.Done():
			return EntrySnapshot{}, ctx.Err()
		}
	})
	repo := &repositoryStub{snapshot: testSnapshot(), hit: true}
	rt := NewCachedRuntime(context.Background(), DefaultConfig(), nil, IndexDependencies{Repository: repo, Scanner: scanner}, nil)
	checkIndexError(t, rt.Start(context.Background()))
	defer func() { checkIndexError(t, rt.Stop()) }()
	select {
	case <-started:
		t.Fatal("constructor started discovery before UI readiness")
	default:
	}
	renderIndexRuntime(t, rt)
	registrar := &mockRegistrar{}
	rt.RegisterComponents(registrar)
	<-started
	comp := assertCachedKeyboard(t, rt, registrar)
	published := make(chan struct{}, 1)
	unsubscribe := rt.FluxStore().Subscribe(func(state flux.StateSnapshot) {
		if state.LastAction.Type == "search_tower/sources" {
			published <- struct{}{}
		}
	})
	defer unsubscribe()
	close(release)
	select {
	case <-published:
	case <-time.After(time.Second):
		t.Fatal("refresh not published")
	}
	renderIndexRuntime(t, rt)
	if comp.GetState().Value != "E" {
		t.Fatal("refresh reset query")
	}
	if got := rt.Controller().Items("Editor"); !reflect.DeepEqual(itemLabels(got), []string{"Editor new"}) {
		t.Fatalf("fresh items=%+v", got)
	}
}

func itemLabels(items []tabs.TabItem) []string {
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.Label
	}
	return labels
}

func renderIndexRuntime(t *testing.T, rt *Runtime) {
	t.Helper()
	_, err := rt.Render(context.Background())
	checkIndexError(t, err)
}

func assertCachedKeyboard(t *testing.T, rt *Runtime, registrar *mockRegistrar) uicomponent.StateComponent {
	t.Helper()
	comp := registrar.registered["search-query"]
	keyboard, ok := comp.(interface{ HandleFocusedKey(uint32) bool })
	if !ok || !keyboard.HandleFocusedKey('E') {
		t.Fatal("typing blocked during refresh")
	}
	if comp.GetState().Value != "E" {
		t.Fatalf("query=%v", comp.GetState().Value)
	}
	if len(rt.Controller().Items("Editor")) != 1 {
		t.Fatal("cached item unavailable while scanning")
	}
	return comp
}

func TestCacheMissStartsEmptyAndRefreshes(t *testing.T) {
	var scans atomic.Int32
	rt := NewCachedRuntime(context.Background(), DefaultConfig(), nil, IndexDependencies{
		Repository: &repositoryStub{},
		Scanner:    scannerFunc(func(context.Context, Config) (EntrySnapshot, error) { scans.Add(1); return testSnapshot(), nil }),
	}, nil)
	if scans.Load() != 0 || len(rt.Controller().Items("")) != 0 {
		t.Fatal("cache miss synchronously scanned or exposed unrelated items")
	}
	checkIndexError(t, rt.Start(context.Background()))
	defer func() { checkIndexError(t, rt.Stop()) }()
	renderIndexRuntime(t, rt)
	rt.RegisterComponents(&mockRegistrar{})
	rt.index.workers.Wait()
	renderIndexRuntime(t, rt)
	if scans.Load() != 1 || len(rt.Controller().Items("Editor")) != 1 {
		t.Fatal("cold refresh did not populate entries")
	}
}

func TestFilesystemScannerConfiguredSources(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_DATA_DIRS", root)
	t.Setenv("PATH", root)
	scanner := FilesystemScanner{}
	config := DefaultConfig()
	config.Tabs = append(config.Tabs, config.Tabs...)
	_, err := scanner.Scan(context.Background(), config)
	checkIndexError(t, err)
	// A desktop-only configuration must never touch the invalid PATH directory.
	file := filepath.Join(root, "not-directory")
	checkIndexError(t, os.WriteFile(file, nil, 0o600))
	t.Setenv("PATH", file)
	_, err = scanner.Scan(context.Background(), Config{Tabs: []Tab{{ID: "apps", Type: TabTypeDesktop}}})
	checkIndexError(t, err)
	if _, err := scanner.Scan(context.Background(), DefaultConfig()); err == nil {
		t.Fatal("expected PATH discovery failure")
	}
}

func TestIndexLoaderFailuresAndShutdown(t *testing.T) {
	for _, scanFails := range []bool{false, true} {
		t.Run(fmt.Sprint(scanFails), func(t *testing.T) {
			repo := &repositoryStub{snapshot: testSnapshot(), hit: true, loadErr: fmt.Errorf("load failed"), saveErr: fmt.Errorf("save failed")}
			var published atomic.Int32
			loader := NewIndexLoader(context.Background(), DefaultConfig(), repo, scannerFunc(func(context.Context, Config) (EntrySnapshot, error) {
				if scanFails {
					return EntrySnapshot{}, fmt.Errorf("unreadable root")
				}
				return testSnapshot(), nil
			}), func(EntrySnapshot) { published.Add(1) })
			if got := loader.LoadCached(); len(got.Desktop) != 0 {
				t.Fatal("failed cache read returned stale payload")
			}
			loader.Start()
			loader.workers.Wait()
			loader.Stop()
			want := int32(1)
			if scanFails {
				want = 0
			}
			if published.Load() != want || repo.saves.Load() != want {
				t.Fatalf("publish=%d saves=%d", published.Load(), repo.saves.Load())
			}
		})
	}
	loader := NewIndexLoader(context.Background(), DefaultConfig(), nil, scannerFunc(func(context.Context, Config) (EntrySnapshot, error) {
		t.Error("stopped-before-start loader must not scan")
		return EntrySnapshot{}, nil
	}), nil)
	if got := loader.LoadCached(); len(got.Desktop) != 0 {
		t.Fatal("nil repository should miss")
	}
	loader.Stop()
	loader.Start()
	loader.Stop()
}

func TestIndexLoaderCancelsBlockedScanner(t *testing.T) {
	started := make(chan struct{})
	loader := NewIndexLoader(context.Background(), DefaultConfig(), nil, scannerFunc(func(ctx context.Context, _ Config) (EntrySnapshot, error) {
		close(started)
		<-ctx.Done()
		return EntrySnapshot{}, ctx.Err()
	}), func(EntrySnapshot) { t.Error("cancelled refresh published") })
	loader.Start()
	<-started
	loader.Stop()
}

func TestSourceReplacementPreservesTabAndHistory(t *testing.T) {
	config := DefaultConfig()
	controller, err := New(config, []HistoryEntry{{Exec: "/bin/editor", Count: 3}}, SourcesFromSnapshot(config, testSnapshot(), nil))
	if err != nil {
		t.Fatal(err)
	}
	controller.SwitchNextTab()
	before := controller.ActiveTabID()
	controller.ReplaceSources(SourcesFromSnapshot(config, testSnapshot(), nil))
	if controller.ActiveTabID() != before || controller.ItemsVersion() != 1 {
		t.Fatal("refresh reset tab or did not increment version")
	}
	if len(controller.Items("editor")) != 1 || controller.History()[0].Count != 3 {
		t.Fatal("refresh lost items/history")
	}
	controller.Select(tabs.TabItem{Exec: "/bin/editor"})
	if controller.History()[0].Count != 4 {
		t.Fatal("history not updated through store")
	}
}

func TestFingerprintAndSnapshotSources(t *testing.T) {
	config := DefaultConfig()
	initial := IndexFingerprint(config)
	t.Setenv("PATH", "/different/path")
	if IndexFingerprint(config) == initial {
		t.Fatal("PATH change did not invalidate cache")
	}
	before := IndexFingerprint(config)
	config.Tabs = []Tab{{ID: "custom", Type: TabType("unsupported")}}
	if IndexFingerprint(config) == before {
		t.Fatal("tab change did not invalidate cache")
	}
	if len(SourcesFromSnapshot(config, testSnapshot(), nil)) != 0 {
		t.Fatal("unknown source type created")
	}
	snapshot, err := (FilesystemScanner{}).Scan(context.Background(), config)
	if err != nil || !reflect.DeepEqual(snapshot, EntrySnapshot{}) {
		t.Fatalf("unknown-source scan=%+v %v", snapshot, err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (FilesystemScanner{}).Scan(cancelled, DefaultConfig()); err == nil {
		t.Fatal("expected cancellation")
	}
}

// Ensure native component input remains available without the old controller-held state.
var _ uicomponent.SearchTowerController = (*SearchTower)(nil)
