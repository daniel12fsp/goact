package system

import "testing"

func TestAvailableReturnsSortedNames(t *testing.T) {
	p := &Provider{files: map[string][]string{
		"zeta":  {"/z.ttf"},
		"alpha": {"/a.ttf"},
		"gamma": {"/g.ttf"},
	}}

	got := p.Available()
	want := []string{"alpha", "gamma", "zeta"}
	if len(got) != len(want) {
		t.Fatalf("len(Available()) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Available()[%d] = %q, want %q; full=%v", i, got[i], want[i], got)
		}
	}
}
