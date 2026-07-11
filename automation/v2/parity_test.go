package v2

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

type parityApp struct {
	text         string
	cursor       int
	selStart     int
	selEnd       int
	scrolls      int
	clicks       int
	selected     int
	activated    int
	cancelled    bool
	inputBind    *input.Binding
	requestClose func()
}

func newParityApp() *parityApp {
	app := &parityApp{}
	state := input.NewState(&app.text, &app.cursor, &app.selStart, &app.selEnd)
	app.inputBind = input.NewBinding(input.Props{}, state)
	return app
}

func (a *parityApp) NodeIdentity() string          { return "parity:root" }
func (a *parityApp) DefaultSize() (string, string) { return "320px", "220px" }
func (a *parityApp) Close() error                  { return nil }

func (a *parityApp) Render(flex.Rect) *ui.Node {
	rootStyle := ui.NewStyle(ui.Background(ui.RGB(7, 14, 31)))
	inputStyle := ui.NewStyle(ui.Background(ui.RGB(15, 23, 42)), ui.Foreground(ui.RGB(226, 232, 240)))
	buttonStyle := ui.NewStyle(ui.Background(ui.RGB(37, 99, 235)), ui.Foreground(ui.RGB(255, 255, 255)))
	scrollStyle := ui.NewStyle(ui.Background(ui.RGB(30, 41, 59)))
	return ui.Col([]ui.Option{
		ui.WithInstanceKey("parity:root"),
		ui.ItemWidth(320),
		ui.ItemHeight(220),
		ui.WithStyle(rootStyle),
		ui.WithAutoFocus(),
		ui.OnKeyDown(a.onKeyDown),
	},
		ui.InputField(a.text, a.cursor, a.selStart, a.selEnd, "query", ui.WithInstanceKey("parity:input"), ui.WithInputBinding(a.inputBind), ui.WithStyle(inputStyle), ui.ItemWidth(160), ui.ItemHeight(28)),
		ui.Button("Run", ui.WithInstanceKey("parity:button"), ui.WithStyle(buttonStyle), ui.ItemWidth(80), ui.ItemHeight(28), ui.OnClick(func() { a.clicks++ })),
		ui.Rect(ui.WithInstanceKey("parity:scroll"), ui.WithStyle(scrollStyle), ui.ItemWidth(120), ui.ItemHeight(32), ui.OnScrollDown(func() { a.scrolls++ }), ui.OnScrollUp(func() { a.scrolls-- })),
		ui.Text(fmt.Sprintf("selected:%d", a.selected), ui.WithInstanceKey("parity:selected"), ui.ItemWidth(120), ui.ItemHeight(20)),
		ui.Text(fmt.Sprintf("activated:%d", a.activated), ui.WithInstanceKey("parity:activated"), ui.ItemWidth(120), ui.ItemHeight(20)),
		ui.Text(fmt.Sprintf("clicks:%d", a.clicks), ui.WithInstanceKey("parity:clicks"), ui.ItemWidth(120), ui.ItemHeight(20)),
		ui.Text(fmt.Sprintf("scrolls:%d", a.scrolls), ui.WithInstanceKey("parity:scrolls"), ui.ItemWidth(120), ui.ItemHeight(20)),
	)
}

func (a *parityApp) onKeyDown(evt render.Event) {
	coreEvt, ok := evt.(core.Event)
	if !ok {
		return
	}
	data, ok := coreEvt.Data.(core.KeyEventData)
	if !ok {
		return
	}
	switch data.Key {
	case string(KeyArrowDown):
		a.selected++
	case string(KeyArrowUp):
		a.selected--
	case string(KeyEnter), "Return":
		a.activated = a.selected + 1
	case string(KeyEscape):
		a.cancelled = true
		if a.requestClose != nil {
			a.requestClose()
		}
	}
}

func TestParityPrimitivesHeadlessAndX11(t *testing.T) {
	for _, mode := range []BackendMode{BackendHeadless, BackendX11} {
		t.Run(string(mode), func(t *testing.T) {
			s := startParitySession(t, mode)
			defer s.Finish()

			obs, err := s.Observe(ObserveRequest{})
			if err != nil {
				t.Fatalf("Observe: %v", err)
			}
			if !containsSemantic(obs.Root, "Run") || !containsSemantic(obs.Root, "query") {
				t.Fatalf("observation missing expected semantics: %+v", obs.Root)
			}

			if _, err := s.Click(ByKey("parity:button")); err != nil {
				t.Fatalf("Click: %v", err)
			}
			assertContains(t, s, "clicks:1")

			if _, err := s.Press(KeyArrowDown); err != nil {
				t.Fatalf("Press ArrowDown: %v", err)
			}
			assertContains(t, s, "selected:1")

			if _, err := s.Press(KeyEnter); err != nil {
				t.Fatalf("Press Enter: %v", err)
			}
			assertContains(t, s, "activated:2")

			if _, err := s.Type(ByKey("parity:input"), "g"); err != nil {
				t.Fatalf("Type: %v", err)
			}
			assertNodeValue(t, s, "parity:input", "g")

			if err := s.WaitUntil(ApplicationIdle, time.Second); err != nil {
				t.Fatalf("WaitUntil: %v", err)
			}

			d0 := s.Checkpoint("semantic")
			if len(d0.Changes) != 0 {
				t.Fatalf("initial checkpoint changes=%v, want none", d0.Changes)
			}
			if _, err := s.Click(ByKey("parity:button")); err != nil {
				t.Fatalf("Click second: %v", err)
			}
			d1 := s.Checkpoint("semantic")
			if len(d1.Changes) == 0 {
				t.Fatal("checkpoint after state change reported no changes")
			}
		})
	}
}

func TestFindSelectorErrors(t *testing.T) {
	s := startParitySession(t, BackendHeadless)
	defer s.Finish()

	if _, err := s.Find(ByKey("missing")); !errors.Is(err, ErrNoMatch) {
		t.Fatalf("Find missing err=%v, want NO_MATCH", err)
	}
	if _, err := s.Find(ByRole("text")); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("Find ambiguous err=%v, want AMBIGUOUS", err)
	}
}

func TestParityObservationsMatchAcrossBackends(t *testing.T) {
	headless := startParitySession(t, BackendHeadless)
	defer headless.Finish()
	x11 := startParitySession(t, BackendX11)
	defer x11.Finish()

	for _, s := range []*Session{headless, x11} {
		if _, err := s.Click(ByKey("parity:button")); err != nil {
			t.Fatalf("Click: %v", err)
		}
		if _, err := s.Press(KeyArrowDown, KeyEnter); err != nil {
			t.Fatalf("Press: %v", err)
		}
		if _, err := s.Type(ByKey("parity:input"), "g"); err != nil {
			t.Fatalf("Type: %v", err)
		}
	}

	hObs, err := headless.Observe(ObserveRequest{})
	if err != nil {
		t.Fatalf("headless Observe: %v", err)
	}
	xObs, err := x11.Observe(ObserveRequest{})
	if err != nil {
		t.Fatalf("x11 Observe: %v", err)
	}
	hSem := stripRects(hObs.Root)
	xSem := stripRects(xObs.Root)
	if !reflect.DeepEqual(hSem, xSem) {
		t.Fatalf("semantic/style/behavior observations differ\nheadless=%+v\nx11=%+v", hObs.Root, xObs.Root)
	}
	for _, key := range []string{"parity:root", "parity:input", "parity:button", "parity:scroll"} {
		n, ok := findCompact(hSem, key)
		if !ok {
			t.Fatalf("missing styled node %q", key)
		}
		if n.Style == "" {
			t.Fatalf("node %q has empty style; parity test must cover style equality", key)
		}
	}
}

func startParitySession(t *testing.T, mode BackendMode) *Session {
	t.Helper()
	s, err := Start(StartConfig{
		Mode:       mode,
		Width:      320,
		Height:     220,
		Fixture:    "parity",
		XvfbPolicy: testkit.XvfbPolicyAuto,
		AppFactory: func(string) (core.AppDefinition, error) {
			return newParityApp(), nil
		},
	})
	if err != nil {
		if mode == BackendX11 {
			t.Skipf("X11 unavailable: %v", err)
		}
		t.Fatalf("Start: %v", err)
	}
	return s
}

func assertContains(t *testing.T, s *Session, want string) {
	t.Helper()
	obs, err := s.Observe(ObserveRequest{})
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	if !containsSemantic(obs.Root, want) {
		t.Fatalf("observation missing %q: %+v", want, obs.Root)
	}
}

func assertNodeValue(t *testing.T, s *Session, key, want string) {
	t.Helper()
	obs, err := s.Observe(ObserveRequest{})
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	n, ok := findCompact(obs.Root, key)
	if !ok {
		t.Fatalf("missing node %q", key)
	}
	if n.Value != want {
		t.Fatalf("node %q value=%q, want %q", key, n.Value, want)
	}
}

func containsSemantic(n CompactNode, want string) bool {
	if strings.Contains(n.Name, want) || strings.Contains(n.Text, want) || strings.Contains(n.Value, want) {
		return true
	}
	for _, c := range n.Children {
		if containsSemantic(c, want) {
			return true
		}
	}
	return false
}

func stripRects(n CompactNode) CompactNode {
	n.Position = Rect{}
	n.Size = Rect{}
	for i := range n.Children {
		n.Children[i] = stripRects(n.Children[i])
	}
	return n
}
