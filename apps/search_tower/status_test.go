package searchtower

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"toolkit/flux"
	"toolkit/ui/components"
)

type savingRepository struct {
	repositoryStub
	saving  chan struct{}
	release chan struct{}
}

func (r *savingRepository) Save(ctx context.Context, _ string, _ EntrySnapshot) error {
	close(r.saving)
	select {
	case <-r.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func assertIndexStatus(t *testing.T, rt *Runtime, want components.SearchTowerStatus) {
	t.Helper()
	if got := rt.Controller().UISearchStatus(); !reflect.DeepEqual(got, want) {
		t.Fatalf("status=%+v want=%+v", got, want)
	}
}

func TestIndexStatusWaitsForPersistenceAndPreservesInput(t *testing.T) {
	repo := &savingRepository{saving: make(chan struct{}), release: make(chan struct{})}
	rt := NewCachedRuntime(context.Background(), DefaultConfig(), nil, IndexDependencies{
		Repository: repo, Scanner: scannerFunc(func(context.Context, Config) (EntrySnapshot, error) { return testSnapshot(), nil }),
	}, nil)
	assertIndexStatus(t, rt, components.SearchTowerStatus{Label: "Loading…", Busy: true})
	checkIndexError(t, rt.Start(context.Background()))
	defer func() { checkIndexError(t, rt.Stop()) }()
	renderIndexRuntime(t, rt)
	registrar := &mockRegistrar{}
	rt.RegisterComponents(registrar)
	<-repo.saving
	renderIndexRuntime(t, rt)
	assertIndexStatus(t, rt, components.SearchTowerStatus{Label: "Loading…", Busy: true})
	comp := assertCachedKeyboard(t, rt, registrar)
	close(repo.release)
	rt.index.workers.Wait()
	assertIndexStatus(t, rt, components.SearchTowerStatus{Label: "Ready"})
	renderIndexRuntime(t, rt)
	if comp.GetState().Value != "E" {
		t.Fatal("completion indicator reset query")
	}
	if focused := rt.FluxStore().GetState().Data["focused"]; focused != "search-query" {
		t.Fatalf("completion reset focus: %v", focused)
	}
}

func TestIndexStatusFailureIndicators(t *testing.T) {
	for _, scanFails := range []bool{false, true} {
		t.Run(fmt.Sprint(scanFails), func(t *testing.T) {
			repo := &repositoryStub{snapshot: testSnapshot(), hit: true, saveErr: fmt.Errorf("unwritable cache")}
			rt := NewCachedRuntime(context.Background(), DefaultConfig(), nil, IndexDependencies{
				Repository: repo, Scanner: scannerFunc(func(context.Context, Config) (EntrySnapshot, error) {
					if scanFails {
						return EntrySnapshot{}, fmt.Errorf("unreadable root")
					}
					return testSnapshot(), nil
				}),
			}, nil)
			rt.index.Start()
			rt.index.workers.Wait()
			defer func() { checkIndexError(t, rt.Stop()) }()
			label := "Cache save failed"
			if scanFails {
				label = "Refresh failed"
			}
			assertIndexStatus(t, rt, components.SearchTowerStatus{Label: label, Failed: true})
			if len(rt.Controller().Items("Editor")) != 1 {
				t.Fatal("error indicator discarded usable results")
			}
		})
	}
}

func TestIndexStatusCancellationDoesNotReportReady(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	loader := NewIndexLoader(ctx, DefaultConfig(), nil, nil, nil, func(IndexStatus) { t.Error("cancelled job reported completion") })
	loader.Start()
	loader.Stop()
	var result IndexStatus
	idle := NewIndexLoader(context.Background(), DefaultConfig(), nil, nil, nil, func(status IndexStatus) { result = status })
	idle.Start()
	idle.workers.Wait()
	idle.Stop()
	if result != IndexReady {
		t.Fatalf("no-op job=%s", result)
	}
}

func TestIndexStatusReducerAndDefault(t *testing.T) {
	controller, err := New(DefaultConfig(), nil, nil)
	checkIndexError(t, err)
	if status := controller.UISearchStatus(); status.Label != "" {
		t.Fatalf("non-indexed runtime status=%+v", status)
	}
	controller.store.Dispatch(flux.Action{Type: "search_tower/index_status", Payload: 12})
	if status := controller.UISearchStatus(); status.Label != "" {
		t.Fatal("invalid status action applied")
	}
	if got := indexStatusReducer(flux.State{}, flux.Action{Type: "search_tower/index_status", Payload: IndexReady}); got.Data != nil {
		t.Fatal("created missing controller state")
	}
}
