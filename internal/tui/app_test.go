package tui

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/florentem/skinCli/internal/config"
	"github.com/florentem/skinCli/internal/model"
	"github.com/florentem/skinCli/internal/skin"
)

func testPlayer() *model.Player {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 120, G: 180, B: 220, A: 255})
		}
	}
	cape := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := 1; y <= 16; y++ {
		for x := 1; x <= 10; x++ {
			cape.SetNRGBA(x, y, color.NRGBA{R: 200, G: 30, B: 30, A: 255})
		}
	}

	t1 := time.Date(2020, 5, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2018, 2, 14, 0, 0, 0, 0, time.UTC)

	return &model.Player{
		UUID:        "853c80ef3c3749fdaa49938b674adae6",
		DisplayUUID: "853c80ef-3c37-49fd-aa49-938b674adae6",
		Username:    "TestUser",
		Model:       model.ModelClassic,
		Skin:        img,
		Cape:        cape,
		History: []model.NameEntry{
			{Name: "TestUser", ChangedAt: &t1},
			{Name: "OldNick", ChangedAt: &t2},
			{Name: "FirstNick", ChangedAt: nil},
		},
	}
}

func TestRotationCapeAndCyrillicHotkeys(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	m := New(testPlayer(), config.Default())
	if !m.showCape {
		t.Fatal("expected showCape=true when cape present")
	}

	press := func(k tea.KeyMsg) {
		updated, _ := m.Update(k)
		m = updated.(Model)
	}

	press(tea.KeyMsg{Type: tea.KeyRight})
	if m.view.Yaw != skin.YawRight {
		t.Fatalf("expected YawRight, got %v", m.view.Yaw)
	}
	press(tea.KeyMsg{Type: tea.KeyLeft})
	if m.view.Yaw != skin.YawFront {
		t.Fatalf("expected YawFront, got %v", m.view.Yaw)
	}
	press(tea.KeyMsg{Type: tea.KeyUp})
	if m.view.Pitch != skin.PitchTop {
		t.Fatalf("expected PitchTop, got %v", m.view.Pitch)
	}
	press(tea.KeyMsg{Type: tea.KeyDown})
	press(tea.KeyMsg{Type: tea.KeyDown})
	if m.view.Pitch != skin.PitchBottom {
		t.Fatalf("expected PitchBottom, got %v", m.view.Pitch)
	}

	// Toggle 2nd layer via Russian 'щ' ('o') and cape via Russian 'с' ('c')
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'щ'}})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'с'}})
	if m.showOverlay || m.showCape {
		t.Fatalf("expected overlay=false and cape=false, got %v %v", m.showOverlay, m.showCape)
	}

	out := m.View()
	for _, want := range []string{"TestUser", "OldNick", "FirstNick", "Name History", "Cape:", "Yes", "BOT", "overlay off", "cape off", "initial"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected View() output to contain %q", want)
		}
	}

	// Open settings via Russian 'Ы' ('s')
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Ы'}})
	if !m.inSettings {
		t.Fatal("expected Russian 'Ы' to open settings")
	}

	origL := m.settings.cfg.BgLight
	origH := m.settings.cfg.BgHue
	origS := m.settings.cfg.BgSat

	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if m.settings.cfg.BgLight <= origL {
		t.Fatalf("expected 'i' to brighten")
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'л'}})
	if m.settings.cfg.BgLight != origL {
		t.Fatalf("expected 'л' to darken back")
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'о'}})
	if m.settings.cfg.BgHue != origH {
		t.Fatalf("expected 'l'/'о' hue round-trip")
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'г'}})
	if m.settings.cfg.BgSat > origS+0.0001 {
		t.Fatalf("expected 'o'/'г' saturation round-trip")
	}

	press(tea.KeyMsg{Type: tea.KeyEsc})
	if m.inSettings {
		t.Fatal("expected settings closed")
	}
}
