package model

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type ThemeID string

const (
	ThemeWhite ThemeID = "white"
	ThemeDark  ThemeID = "dark"
	ThemeGlass ThemeID = "glass"
)

// Config persists user preferences next to the executable (portable, no registry writes).
type Config struct {
	X            int     `json:"x"`
	Y            int     `json:"y"`
	HasPosition  bool    `json:"has_position"`
	Scale        float64 `json:"scale"`         // 0.6 .. 1.5
	Opacity      uint8   `json:"opacity"`       // 128 .. 255
	Theme        ThemeID `json:"theme"`         // white, dark, glass
	ClickThrough bool    `json:"click_through"` // true = locked & click-through
	ShowHistory  bool    `json:"show_history"`  // show recent button presses strip
	Deadzone     float32 `json:"deadzone"`      // 0.00 .. 0.20
	Slot         int     `json:"slot"`          // -1 = auto, 0..3 = Player 1..4
}

func DefaultConfig() Config {
	return Config{
		Scale:        1.0,
		Opacity:      255,
		Theme:        ThemeWhite,
		ClickThrough: false,
		ShowHistory:  false,
		Deadzone:     0.08,
		Slot:         -1,
	}
}

func ConfigPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "config.json"
	}
	return filepath.Join(filepath.Dir(exe), "config.json")
}

func LoadConfig() Config {
	cfg := DefaultConfig()
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	if cfg.Scale < 0.5 || cfg.Scale > 2.0 {
		cfg.Scale = 1.0
	}
	if cfg.Opacity < 60 {
		cfg.Opacity = 255
	}
	if cfg.Theme != ThemeWhite && cfg.Theme != ThemeDark && cfg.Theme != ThemeGlass {
		cfg.Theme = ThemeWhite
	}
	if cfg.Deadzone < 0 || cfg.Deadzone > 0.4 {
		cfg.Deadzone = 0.08
	}
	if cfg.Slot < -1 || cfg.Slot > 3 {
		cfg.Slot = -1
	}
	return cfg
}

func SaveConfig(cfg Config) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(ConfigPath(), data, 0644)
}
