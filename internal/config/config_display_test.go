package config

import (
	"testing"
)

func TestValidateConfig_OnlyAcceptsFyne(t *testing.T) {
	tests := []struct {
		name    string
		display string
		wantErr bool
	}{
		{"fyne is valid", "fyne", false},
		{"auto maps to fyne", "auto", false},
		{"x11 is invalid", "x11", true},
		{"wayland is invalid", "wayland", true},
		{"empty is invalid", "", true},
		{"invalid string", "invalid", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Bar: BarConfig{
					Display:  tt.display,
					Position: "top",
					Height:   30,
				},
				Security: SecurityConfig{
					MaxUpdateHz: 30,
					ConfigPerms: "strict",
				},
			}
			err := ValidateConfig(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateConfig_FyneOnlyDisplayBackend(t *testing.T) {
	cfg := &Config{
		Bar: BarConfig{
			Display:  "fyne",
			Position: "top",
			Height:   30,
		},
		Security: SecurityConfig{
			MaxUpdateHz: 30,
			ConfigPerms: "strict",
		},
	}

	err := ValidateConfig(cfg)
	if err != nil {
		t.Errorf("Fyne display should be valid: %v", err)
	}
}

func TestValidateConfig_AcceptsAuto(t *testing.T) {
	cfg := &Config{
		Bar: BarConfig{
			Display:  "auto",
			Position: "top",
			Height:   30,
		},
		Security: SecurityConfig{
			MaxUpdateHz: 30,
			ConfigPerms: "strict",
		},
	}

	err := ValidateConfig(cfg)
	if err != nil {
		t.Errorf("Auto display should be valid: %v", err)
	}
}

func TestValidateConfig_Rejectsx11(t *testing.T) {
	cfg := &Config{
		Bar: BarConfig{
			Display:  "x11",
			Position: "top",
			Height:   30,
		},
		Security: SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	err := ValidateConfig(cfg)
	if err == nil {
		t.Error("x11 display should be invalid")
	}
}

func TestValidateConfig_Rejectswayland(t *testing.T) {
	cfg := &Config{
		Bar: BarConfig{
			Display:  "wayland",
			Position: "top",
			Height:   30,
		},
		Security: SecurityConfig{
			MaxUpdateHz: 30,
		},
	}

	err := ValidateConfig(cfg)
	if err == nil {
		t.Error("wayland display should be invalid")
	}
}
