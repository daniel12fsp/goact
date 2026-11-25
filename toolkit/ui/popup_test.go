package ui

import (
	"image"
	"testing"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"toolkit/ui/components"

	renderpkg "toolkit/render"
)

type popupTestFonts struct{ testFontManager }

func (*popupTestFonts) GetFace(int) (font.Face, error) { return basicfont.Face7x13, nil }

type popupTestSurface struct {
	tooltipTestSurface
	presentations int
	handler       func(int, int, int)
}

func (s *popupTestSurface) SetPopupHandler(handler func(int, int, int)) { s.handler = handler }

func (s *popupTestSurface) ShowPopup(img image.Image, x, y int) error {
	s.presentations++
	return s.ShowTooltip(img, x, y)
}

func TestPopupNavigationAndOutsideClick(t *testing.T) {
	rt, surface := newPopupTestRuntime()
	canvas, err := renderpkg.NewCanvasRenderer(&popupTestFonts{})
	if err != nil {
		t.Fatal(err)
	}
	rt.canvasRenderer = canvas
	var month string
	rt.regions[0].PopupContent = func(offset int) *components.RenderNode {
		month = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, offset, 0).Format("January 2006")
		return &components.RenderNode{Type: components.RenderNodeContainer, Style: components.RenderStyle{Direction: "row"}, Children: []*components.RenderNode{
			{Type: components.RenderNodeText, Text: "‹", Interactive: true, EventPayload: "previous", Style: components.RenderStyle{Width: 36, Height: 32}},
			{Type: components.RenderNodeText, Text: month, Style: components.RenderStyle{Width: 200, Height: 32}},
			{Type: components.RenderNodeText, Text: "›", Interactive: true, EventPayload: "next", Style: components.RenderStyle{Width: 36, Height: 32}},
			{Type: components.RenderNodeText, Text: "Today", Interactive: true, EventPayload: "today", Style: components.RenderStyle{Width: 60, Height: 32}},
			{Type: components.RenderNodeText, Text: "Clear", Interactive: true, EventPayload: "clear", Style: components.RenderStyle{Width: 60, Height: 32}},
		}}
	}
	clickPopupTest(t, rt, 120, 1)
	for _, step := range []struct{ event, month string }{{"next", "February 2026"}, {"previous", "January 2026"}, {"previous", "December 2025"}, {"today", "January 2026"}} {
		clickPopupAction(t, rt, surface, step.event)
		if month != step.month {
			t.Fatalf("%s: month = %s", step.event, month)
		}
	}
	clickPopupAction(t, rt, surface, "clear")
	if surface.image != nil || rt.currentPopup().Key != "" {
		t.Fatal("clear did not dismiss popup")
	}
	clickPopupTest(t, rt, 120, 1)
	surface.handler(-1, -1, 1)
	if surface.image != nil || rt.currentPopup().Key != "" {
		t.Fatal("outside click did not dismiss popup")
	}
}

func clickPopupAction(t *testing.T, rt *FrameworkRuntime, surface *popupTestSurface, action string) {
	t.Helper()
	for _, region := range rt.currentPopup().Regions {
		if region.EventPayload == action {
			point := region.Bounds.Min.Add(region.Bounds.Size().Div(2))
			surface.handler(point.X, point.Y, 1)
			return
		}
	}
	t.Fatalf("missing action %s", action)
}

func newPopupTestRuntime() (*FrameworkRuntime, *popupTestSurface) {
	surface := &popupTestSurface{}
	regions := []renderpkg.ClickRegion{{Bounds: image.Rect(100, 0, 200, 30), ModuleName: "datetime", EventPayload: "calendar", Popup: "June 2026\nMo\tTu", Interactive: true}}
	return &FrameworkRuntime{surface: surface, canvasRenderer: &tooltipTestRenderer{}, regions: regions}, surface
}

func clickPopupTest(t *testing.T, rt *FrameworkRuntime, x, button int) {
	t.Helper()
	if err := rt.clickWithButton(x, 10, button); err != nil {
		t.Fatal(err)
	}
}

func TestCalendarPopupPersistsUntilClick(t *testing.T) {
	rt, surface := newPopupTestRuntime()
	clickPopupTest(t, rt, 120, 1)
	if surface.image == nil || surface.x != 150 {
		t.Fatal("popup missing or not anchored")
	}
	rt.hover(-1, -1, "")
	rt.hover(50, 10, "RAM")
	if surface.image == nil || surface.presentations != 1 {
		t.Fatal("pointer movement dismissed popup")
	}
	clickPopupTest(t, rt, 120, 1)
	if surface.image != nil || rt.popupText() != "" {
		t.Fatal("anchor did not toggle popup")
	}
	rt.hover(50, 10, "RAM")
	if surface.image == nil {
		t.Fatal("hover tooltips did not resume")
	}
}

func TestCalendarPopupOutputIsolation(t *testing.T) {
	left, first := newPopupTestRuntime()
	right, second := newPopupTestRuntime()
	// Both runtimes exist before either opens its independently held popup.
	clickPopupTest(t, left, 120, 1)
	if second.image != nil || right.popupText() != "" {
		t.Fatal("popup leaked across outputs")
	}
	clickPopupTest(t, right, 120, 0)
	if second.image == nil || first.image == nil {
		t.Fatal("opening second popup affected first")
	}
	clickPopupTest(t, left, 120, 1)
	if first.image != nil || second.image == nil {
		t.Fatal("closing first popup affected second")
	}
	clickPopupTest(t, right, 250, 1)
	if second.image != nil || right.popupText() != "" {
		t.Fatal("outside bar click did not dismiss popup")
	}
}

func TestPopupUnsupportedAndNonPrimaryClicks(t *testing.T) {
	rt := &FrameworkRuntime{surface: testSurface{}}
	if rt.clickPopup(0, 0, 1, nil) {
		t.Fatal("unsupported surface handled popup")
	}
	surface := &popupTestSurface{}
	rt.surface = surface
	if rt.clickPopup(0, 0, 4, nil) || rt.clickPopup(0, 0, 3, nil) || rt.clickPopup(0, 0, 1, nil) || surface.presentations != 0 {
		t.Fatal("unexpected popup presentation")
	}
}
