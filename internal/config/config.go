package config

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
)

// ScaleMode controls skin resolution selection.
type ScaleMode string

const (
	ScaleAuto    ScaleMode = "auto"
	ScaleHiRes   ScaleMode = "2x"
	ScaleCompact ScaleMode = "1x"
)

// DateFormat controls how name change dates are displayed.
type DateFormat string

const (
	DateISO DateFormat = "iso"
	DateUS  DateFormat = "us"
	DateEU  DateFormat = "eu"
)

// Config holds persisted user preferences for skinCli.
type Config struct {
	BgTransparent bool       `json:"bg_transparent"`
	BgHue         float64    `json:"bg_hue"`
	BgSat         float64    `json:"bg_sat"`
	BgLight       float64    `json:"bg_light"`
	Scale         ScaleMode  `json:"scale"`
	DateFormat    DateFormat `json:"date_format"`
	Border        bool       `json:"border"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		BgTransparent: false,
		BgHue:         220,
		BgSat:         0.30,
		BgLight:       0.07,
		Scale:         ScaleAuto,
		DateFormat:    DateISO,
		Border:        true,
	}
}

// Path returns the configuration file location under the user config directory.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "skinCli", "config.json"), nil
}

// Load reads config from disk, falling back to Default() if missing or invalid.
func Load() Config {
	cfg := Default()
	path, err := Path()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default()
	}
	cfg.Normalize()
	return cfg
}

// Save writes the configuration atomically to disk.
func (c Config) Save() error {
	c.Normalize()
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Normalize clamps config values to valid ranges.
func (c *Config) Normalize() {
	c.BgHue = math.Mod(c.BgHue, 360)
	if c.BgHue < 0 {
		c.BgHue += 360
	}
	c.BgSat = clamp01(c.BgSat)
	c.BgLight = clamp01(c.BgLight)

	switch c.Scale {
	case ScaleAuto, ScaleHiRes, ScaleCompact:
	default:
		c.Scale = ScaleAuto
	}
	switch c.DateFormat {
	case DateISO, DateUS, DateEU:
	default:
		c.DateFormat = DateISO
	}
}

// BackgroundColor returns the RGBA background color, or nil for transparent.
func (c Config) BackgroundColor() *color.NRGBA {
	if c.BgTransparent {
		return nil
	}
	col := HSLToRGB(c.BgHue, c.BgSat, c.BgLight)
	return &col
}

// BackgroundHex returns the hex string for the configured background color.
func (c Config) BackgroundHex() string {
	col := HSLToRGB(c.BgHue, c.BgSat, c.BgLight)
	return fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
}

// ScaleLabel returns a display string for the active scale mode.
func (c Config) ScaleLabel() string {
	switch c.Scale {
	case ScaleAuto:
		return "Auto"
	case ScaleHiRes:
		return "2x"
	case ScaleCompact:
		return "1x"
	default:
		return "Auto"
	}
}

// DateFormatLabel returns a display string for the active date format.
func (c Config) DateFormatLabel() string {
	switch c.DateFormat {
	case DateUS:
		return "MM/DD/YYYY"
	case DateEU:
		return "DD.MM.YYYY"
	default:
		return "YYYY-MM-DD"
	}
}

// TimeLayout returns the Go time.Format layout string.
func (c Config) TimeLayout() string {
	switch c.DateFormat {
	case DateUS:
		return "01/02/2006"
	case DateEU:
		return "02.01.2006"
	default:
		return "2006-01-02"
	}
}

// HSLToRGB converts HSL (hue in [0,360), s and l in [0,1]) to an opaque NRGBA color.
func HSLToRGB(h, s, l float64) color.NRGBA {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	s = clamp01(s)
	l = clamp01(l)

	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2

	var r1, g1, b1 float64
	switch {
	case h < 60:
		r1, g1, b1 = c, x, 0
	case h < 120:
		r1, g1, b1 = x, c, 0
	case h < 180:
		r1, g1, b1 = 0, c, x
	case h < 240:
		r1, g1, b1 = 0, x, c
	case h < 300:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}

	toByte := func(v float64) uint8 {
		return uint8(math.Round(clamp01(v+m) * 255))
	}
	return color.NRGBA{R: toByte(r1), G: toByte(g1), B: toByte(b1), A: 255}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
