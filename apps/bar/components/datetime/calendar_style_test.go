package datetime

import (
	"testing"
	"time"

	module "bar/components"
	"toolkit/render"
)

func TestCalendarGlassStyle(t *testing.T) {
	view := calendarView(time.Date(2026, time.November, 25, 12, 0, 0, 0, time.UTC), 0)
	style := view.Style
	if style.Background == nil {
		t.Fatal("missing panel fill")
	}
	if style.Background.A == 255 || style.Background.A == 0 {
		t.Fatal("panel must be translucent")
	}
	if style.BorderRadius != 14 || style.BorderWidth != 1 {
		t.Fatal("expected rounded outlined panel")
	}
	for _, cell := range view.Children[1].Children {
		if cell.Style.Color.R >= 200 {
			t.Fatal("weekday labels should be muted")
		}
	}
	footer := view.Children[len(view.Children)-1]
	if footer.Children[0].EventPayload != "today" || footer.Children[1].EventPayload != "clear" {
		t.Fatal("missing footer actions")
	}
}

func TestCalendarMeasuredGeometry(t *testing.T) {
	fonts, err := render.NewFontManager("")
	if err != nil {
		t.Fatal(err)
	}
	defer fonts.Close()
	canvas, err := render.NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatal(err)
	}
	view := calendarView(time.Date(2026, time.November, 25, 12, 0, 0, 0, time.UTC), 0)
	width, height := canvas.MeasureNodeDimensions(view)
	if width != 390 || height < 400 || height > 460 {
		t.Fatalf("unexpected panel geometry: %dx%d", width, height)
	}
	assertCalendarCellDimensions(t, canvas, view)
	img, regions, err := canvas.Image([]*module.RenderTree{{Root: view}}, width, height, &module.Color{}, &module.Color{A: 255}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, alpha := img.At(0, 0).RGBA()
	if alpha != 0 {
		t.Fatal("rounded corner must be transparent")
	}
	if len(regions) < 4 {
		t.Fatal("missing calendar action regions")
	}
}

func assertCalendarCellDimensions(t *testing.T, canvas render.CanvasRenderer, view *module.Node) {
	t.Helper()
	for _, row := range view.Children[3:9] {
		for _, cell := range row.Children {
			w, h := canvas.MeasureNodeDimensions(cell)
			if w != 52 || h != 44 {
				t.Fatalf("date %q: cell %dx%d, want 52x44", cell.Text, w, h)
			}
		}
	}
}

func TestCalendarDayStyle(t *testing.T) {
	weekend := calendarLabel("7", 52, 44, 18, nil)
	styleCalendarDay(weekend, 5, false)
	if weekend.Style.Color.R >= 200 || weekend.Style.Width != 52 || weekend.Style.Justify != "center" {
		t.Fatal("expected muted centered weekend")
	}
	today := calendarLabel("25", 52, 44, 18, nil)
	styleCalendarDay(today, 2, true)
	if today.Style.Background == nil || today.Style.BorderColor == nil {
		t.Fatal("today needs an outlined indigo highlight")
	}
}
