package tui

import (
	"fmt"
	"image/color"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/florentem/skinCli/internal/config"
)

const (
	stepHue   = 15.0
	stepLight = 0.06
	stepSat   = 0.10
)

type settingsRow int

const (
	rowBgMode settingsRow = iota
	rowScale
	rowDateFmt
	rowBorder
	rowCount
)

type settingsModel struct {
	cfg        config.Config
	cursor     settingsRow
	standalone bool
	status     string
}

func newSettingsModel(cfg config.Config, standalone bool) settingsModel {
	return settingsModel{
		cfg:        cfg,
		standalone: standalone,
	}
}

// NewSettingsProgram builds a standalone Bubble Tea model for `skinCli config`.
func NewSettingsProgram(cfg config.Config) tea.Model {
	return settingsStandaloneModel{inner: newSettingsModel(cfg, true)}
}

type settingsStandaloneModel struct {
	inner  settingsModel
	width  int
	height int
}

func (m settingsStandaloneModel) Init() tea.Cmd { return nil }

func (m settingsStandaloneModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		done, quit := m.inner.handleKey(normalizeKey(msg))
		if quit || done {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m settingsStandaloneModel) View() string {
	body := m.inner.view()
	if m.inner.cfg.Border && (m.width == 0 || m.width >= 60) && (m.height == 0 || m.height >= 16) {
		return borderStyle.Render(body)
	}
	return compactBox.Render(body)
}

func (s *settingsModel) handleKey(key string) (closed bool, quitApp bool) {
	switch key {
	case "ctrl+c":
		return true, true
	case "q", "esc", "backspace":
		return true, false
	case "up":
		if s.cursor > 0 {
			s.cursor--
		} else {
			s.cursor = rowCount - 1
		}
	case "down":
		s.cursor = (s.cursor + 1) % rowCount
	case "left":
		s.stepRow(-1)
	case "right", "enter", " ":
		s.stepRow(1)
	case "i":
		s.cfg.BgTransparent = false
		s.cfg.BgLight += stepLight
		s.save()
	case "k":
		s.cfg.BgTransparent = false
		s.cfg.BgLight -= stepLight
		s.save()
	case "j":
		s.cfg.BgTransparent = false
		s.cfg.BgHue -= stepHue
		s.save()
	case "l":
		s.cfg.BgTransparent = false
		s.cfg.BgHue += stepHue
		s.save()
	case "u":
		s.cfg.BgTransparent = false
		s.cfg.BgSat -= stepSat
		s.save()
	case "o":
		s.cfg.BgTransparent = false
		s.cfg.BgSat += stepSat
		s.save()
	case "r":
		s.cfg = config.Default()
		s.save()
		s.status = "Reset"
	}
	return false, false
}

func (s *settingsModel) stepRow(dir int) {
	switch s.cursor {
	case rowBgMode:
		s.cfg.BgTransparent = !s.cfg.BgTransparent
	case rowScale:
		modes := []config.ScaleMode{config.ScaleAuto, config.ScaleHiRes, config.ScaleCompact}
		s.cfg.Scale = cycleSlice(modes, s.cfg.Scale, dir)
	case rowDateFmt:
		fmts := []config.DateFormat{config.DateISO, config.DateUS, config.DateEU}
		s.cfg.DateFormat = cycleSlice(fmts, s.cfg.DateFormat, dir)
	case rowBorder:
		s.cfg.Border = !s.cfg.Border
	}
	s.save()
}

func (s *settingsModel) save() {
	s.cfg.Normalize()
	if err := s.cfg.Save(); err != nil {
		s.status = fmt.Sprintf("Save failed: %v", err)
		return
	}
	s.status = "Saved"
}

func cycleSlice[T comparable](items []T, cur T, dir int) T {
	for i, v := range items {
		if v == cur {
			next := (i + dir + len(items)) % len(items)
			return items[next]
		}
	}
	return items[0]
}

func (s settingsModel) view() string {
	header := accentStyle.Render("Settings")
	if s.status != "" {
		header += "  " + mutedStyle.Render(s.status)
	}

	left := lipgloss.NewStyle().Width(28).Render(s.renderRows())
	right := s.renderColorCubePanel()
	body := lipgloss.JoinHorizontal(lipgloss.Center, left, "   ", right)

	exitHint := "back"
	exitKey := "Esc"
	if s.standalone {
		exitHint = "quit"
		exitKey = "q"
	}
	footer := renderHints(
		keyHint{"↑/↓", "select"},
		keyHint{"←/→", "change"},
		keyHint{"ijkl", "color"},
		keyHint{"uo", "sat"},
		keyHint{"r", "reset"},
		keyHint{exitKey, exitHint},
	)

	return lipgloss.JoinVertical(lipgloss.Left, header, "", body, "", footer)
}

func (s settingsModel) renderRows() string {
	bgModeVal := "Solid"
	if s.cfg.BgTransparent {
		bgModeVal = "Transparent"
	}

	rows := []struct {
		label string
		val   string
	}{
		{"Background", bgModeVal},
		{"Scale", s.cfg.ScaleLabel()},
		{"Date Format", s.cfg.DateFormatLabel()},
		{"Frame Border", onOff(s.cfg.Border)},
	}

	var b strings.Builder
	for i, r := range rows {
		selected := settingsRow(i) == s.cursor
		pointer := "  "
		label := fmt.Sprintf("%-13s", r.label)
		val := r.val

		if selected {
			pointer = accentStyle.Render("▸ ")
			label = currentEntry.Render(label)
			val = accentStyle.Render(val)
		} else {
			label = mutedStyle.Render(label)
		}
		fmt.Fprintf(&b, "%s%s %s", pointer, label, val)
		if i < len(rows)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (s settingsModel) renderColorCubePanel() string {
	grid := renderColorCube5x5(s.cfg.BgHue, s.cfg.BgSat, s.cfg.BgLight)
	cube := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("238")).
		Render(grid)

	hexLine := currentEntry.Render(s.cfg.BackgroundHex())
	if s.cfg.BgTransparent {
		hexLine = mutedStyle.Render("transparent")
	}

	return lipgloss.JoinVertical(lipgloss.Center, cube, hexLine)
}

func renderColorCube5x5(hue, sat, light float64) string {
	var b strings.Builder
	for dy := -2; dy <= 2; dy++ {
		if dy > -2 {
			b.WriteByte('\n')
		}
		l := light - float64(dy)*stepLight
		for dx := -2; dx <= 2; dx++ {
			h := hue + float64(dx)*stepHue
			c := config.HSLToRGB(h, sat, l)
			if dx == 0 && dy == 0 {
				fg := contrastFG(c)
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm ◆ \x1b[0m",
					fg.R, fg.G, fg.B, c.R, c.G, c.B)
			} else {
				fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dm   \x1b[0m", c.R, c.G, c.B)
			}
		}
	}
	return b.String()
}

func contrastFG(bg color.NRGBA) color.NRGBA {
	lum := 0.299*float64(bg.R) + 0.587*float64(bg.G) + 0.114*float64(bg.B)
	if lum < 135 {
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return color.NRGBA{R: 0, G: 0, B: 0, A: 255}
}

func onOff(v bool) string {
	if v {
		return "On"
	}
	return "Off"
}
