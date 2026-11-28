package shared_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	module "bar/components"
	"bar/components/microphone"
	"bar/components/shared"
	"bar/components/volume"
)

func TestAudioClickRendersMuteAndUnmute(t *testing.T) {
	for _, tt := range []struct {
		name, target string
		makeModule   func() module.Component
	}{
		{"volume", "sink", func() module.Component { return volume.New() }},
		{"microphone", "source", func() module.Component { return microphone.New() }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			muted := false
			shared.SetAudioConfig(shared.AudioConfig{
				DetectBackendFn: func(shared.AudioConfig) string { return shared.AudioBackendPulseAudio },
				CommandRunFn: func(_ string, args ...string) error {
					if args[0] != "set-"+tt.target+"-mute" {
						return fmt.Errorf("unexpected command: %v", args)
					}
					muted = !muted
					return nil
				},
				CommandOutFn: func(_ string, args ...string) ([]byte, error) {
					if strings.HasSuffix(args[0], "volume") {
						return []byte("Volume: front-left: 32768 / 50% / -20.00 dB"), nil
					}
					return []byte(fmt.Sprintf("Mute: %s", map[bool]string{true: "yes", false: "no"}[muted])), nil
				},
			})
			t.Cleanup(func() { shared.SetAudioConfig(shared.AudioConfig{}) })
			component := tt.makeModule()
			for _, wantMuted := range []bool{true, false} {
				if !component.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "toggle"}) {
					t.Fatal("click was not handled")
				}
				tree, err := component.Render(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				icon := tree.Root.Children[0].ImageSrc
				if strings.Contains(icon, "muted") != wantMuted {
					t.Fatalf("muted=%v icon=%q", wantMuted, icon)
				}
				if (tree.Root.Children[1].Text == "Muted") != wantMuted {
					t.Fatalf("wrong mute label: %+v", tree.Root.Children[1])
				}
			}
		})
	}
}
