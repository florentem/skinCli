package config

import (
	"image/color"
	"testing"
)

func TestHSLToRGB(t *testing.T) {
	if got := HSLToRGB(0, 0, 0); got != (color.NRGBA{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("expected black, got %+v", got)
	}
	if got := HSLToRGB(180, 0.5, 1); got != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("expected white, got %+v", got)
	}
	if got := HSLToRGB(0, 1, 0.5); got != (color.NRGBA{R: 255, G: 0, B: 0, A: 255}) {
		t.Fatalf("expected red, got %+v", got)
	}
}

func TestSaveAndLoad(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg := Default()
	cfg.BgHue = 140
	cfg.BgLight = 0.25
	cfg.BgSat = 0.5
	cfg.Scale = ScaleHiRes
	cfg.DateFormat = DateEU
	cfg.Border = false

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded := Load()
	if loaded != cfg {
		t.Fatalf("Load() = %+v, want %+v", loaded, cfg)
	}
}
