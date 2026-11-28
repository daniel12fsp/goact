//go:build integration

package launcherflows

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	searchtower "search_tower"
	"search_tower/tabs"
	"toolkit/flux"
)

// The cached scenario deliberately never finishes discovery or icon resolution.
// Native keyboard delivery must work against the SQLite snapshot regardless.
type blockedScanner struct{}

func (blockedScanner) Scan(ctx context.Context, _ searchtower.Config) (searchtower.EntrySnapshot, error) {
	<-ctx.Done()
	return searchtower.EntrySnapshot{}, ctx.Err()
}

type blockedIcons struct{}

func (blockedIcons) ResolveContext(ctx context.Context, _, _ string, _ int) image.Image {
	<-ctx.Done()
	return nil
}

func workerRuntime(t *testing.T, ctx context.Context, dir string, sources map[string]tabs.TabSource, cancel context.CancelFunc) *searchtower.Runtime {
	t.Helper()
	config := searchtower.DefaultConfig()
	scenario := os.Getenv("GOACT_FLOW_SCENARIO")
	if scenario != "cached" && scenario != "refreshed" {
		return searchtower.NewRuntimeWithCloseHandler(config, nil, sources, cancel)
	}
	snapshot := searchtower.EntrySnapshot{Path: sources["path"].GetItems()}
	for _, item := range sources["desktop"].GetItems() {
		snapshot.Desktop = append(snapshot.Desktop, tabs.DesktopEntry{Name: item.Label, Exec: item.Exec, Icon: item.Icon})
	}
	repo := searchtower.SQLiteRepository{Path: filepath.Join(dir, "cache/.config/search_tower/index.sqlite3")}
	if scenario == "cached" {
		must(t, repo.Save(ctx, searchtower.IndexFingerprint(config), snapshot))
	}
	var scanner searchtower.EntryScanner = blockedScanner{}
	if scenario == "refreshed" {
		scanner = snapshotScanner{snapshot: snapshot}
	}
	return searchtower.NewCachedRuntime(ctx, config, nil, searchtower.IndexDependencies{Repository: repo, Scanner: scanner}, cancel)
}

type snapshotScanner struct{ snapshot searchtower.EntrySnapshot }

func (s snapshotScanner) Scan(context.Context, searchtower.Config) (searchtower.EntrySnapshot, error) {
	return s.snapshot, nil
}

// Render a completed cold-cache generation before allowing any native input.
// The blocked discovery scenario alone cannot detect focus lost on completion.
func awaitWorkerRefresh(t *testing.T, ctx context.Context, rt *searchtower.Runtime, frames interface{ RenderFrame(context.Context) error }) {
	t.Helper()
	if os.Getenv("GOACT_FLOW_SCENARIO") != "refreshed" {
		return
	}
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for rt.Controller().ItemsVersion() < 2 || rt.Controller().UISearchStatus().Busy {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-deadline.C:
			t.Fatal("background discovery did not publish")
		case <-tick.C:
		}
	}
	must(t, frames.RenderFrame(ctx))
}

func (s *session) expectBackgroundStatus(scenario string) {
	s.t.Helper()
	want := ""
	switch scenario {
	case "cached":
		want = "Loading…"
	case "refreshed":
		want = "Ready"
	}
	if s.state.Status != want {
		s.t.Fatalf("background status=%q want=%q", s.state.Status, want)
	}
}

func workerImages(ctx context.Context, rt *searchtower.Runtime) *searchtower.AsyncIconProvider {
	var resolver searchtower.ContextIconResolver
	scenario := os.Getenv("GOACT_FLOW_SCENARIO")
	if scenario == "cached" || scenario == "refreshed" {
		resolver = blockedIcons{}
	}
	return searchtower.NewAsyncIconProvider(ctx, resolver, func() { rt.FluxStore().Dispatch(flux.Action{Type: flux.ActionInvalidate}) })
}
