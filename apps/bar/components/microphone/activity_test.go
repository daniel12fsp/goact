package microphone

import (
	"context"
	"errors"
	"strings"
	"testing"

	"toolkit/flux"
)

func TestSystemActivityDefaultSourceOnly(t *testing.T) {
	for _, tt := range []struct {
		name, data    string
		failCall      int
		want, wantErr bool
	}{
		{"recording", `[{"name":"mic","state":"RUNNING"}]`, 0, true, false},
		{"idle", `[{"name":"mic","state":"IDLE"}]`, 0, false, false},
		{"other", `[{"name":"other","state":"RUNNING"}]`, 0, false, false},
		{"decode", `{`, 0, false, true},
		{"default error", `[]`, 1, false, true},
		{"list error", `[]`, 2, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			source := systemActivitySource{output: func(ctx context.Context, _ ...string) ([]byte, error) {
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("probe must be bounded")
				}
				calls++
				if calls == tt.failCall {
					return nil, errors.New("unavailable")
				}
				if calls == 1 {
					return []byte("mic\n"), nil
				}
				return []byte(tt.data), nil
			}}
			got, err := source.Recording(context.Background())
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Fatalf("recording=%v err=%v", got, err)
			}
		})
	}
}

type testActivity struct {
	active bool
	err    error
}

func (s testActivity) Recording(context.Context) (bool, error) { return s.active, s.err }

func TestActivityRenderAndMutePrecedence(t *testing.T) {
	m := New(WithActivitySource(testActivity{active: true})).(*Module)
	m.hasInfo, m.volume = true, 50
	m.pollContext = context.Background()
	m.refreshActivity()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree.Root.Children[0].ImageSrc != "microphone-recording.svg" || !strings.Contains(tree.Root.Tooltip, "recording") {
		t.Fatalf("missing recording indicator: %+v", tree.Root)
	}
	m.muted = true
	tree, _ = m.Render(context.Background())
	if tree.Root.Children[0].ImageSrc != "microphone-muted.svg" || tree.Root.Children[1].Text != "Muted" {
		t.Fatal("mute must override activity")
	}
	m.activitySource = testActivity{err: errors.New("unavailable")}
	m.refreshActivity()
	if m.activityStore.GetState().Data["recording"] != false {
		t.Fatal("stale activity after error")
	}
	m.activityStore.Dispatch(flux.Action{Payload: true})
	m.activitySource = nil
	m.refreshActivity()
	m.activitySource = testActivity{}
	m.pollContext = nil
	m.refreshActivity()
}
