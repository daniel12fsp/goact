package searchtower

import (
	"image"
	"testing"

	"search_tower/tabs"
)

type testIconResolver struct {
	calls int
	img   image.Image
}

func (r *testIconResolver) Resolve(_, _ string, _ int) image.Image {
	r.calls++
	return r.img
}

func TestIconProviderCachesResolvedAndMissingIcons(t *testing.T) {
	for _, resolved := range []image.Image{nil, image.NewRGBA(image.Rect(0, 0, 20, 20))} {
		resolver := &testIconResolver{img: resolved}
		provider := NewIconProvider(resolver)
		first, err := provider.GetImage("app", 20)
		if err != nil || first == nil || first.Image() == nil {
			t.Fatalf("image=%v error=%v", first, err)
		}
		second, err := provider.GetImage("app", 20)
		if err != nil || second != first || resolver.calls != 1 {
			t.Fatalf("cache miss: image=%v error=%v calls=%d", second, err, resolver.calls)
		}
	}
	fallback, err := NewIconProvider(nil).GetImage("", 0)
	if err != nil || fallback.Image().Bounds().Size() != image.Pt(20, 20) {
		t.Fatalf("default fallback=%v error=%v", fallback, err)
	}
}

func TestLauncherModesAndDescriptions(t *testing.T) {
	config := DefaultConfig()
	controller, err := New(config, nil, map[string]tabs.TabSource{
		"desktop": tabs.NewDesktopTabSource([]tabs.DesktopEntry{{Name: "App", GenericName: "Description"}}, nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	items := controller.UIItems("")
	if len(items) != 1 || items[0].Description != "Description" {
		t.Fatalf("descriptions = %+v", items)
	}
	modes := controller.UIModes()
	if len(modes) != 2 || modes[0].Label != "Apps" || modes[1].Label != "Run" {
		t.Fatalf("modes = %+v", modes)
	}
	controller.config.Tabs[0].Name = ""
	if controller.UIModes()[0].Label != "desktop" {
		t.Fatal("unnamed mode must use its ID")
	}
}
