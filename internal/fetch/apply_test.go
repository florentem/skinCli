package fetch

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/florentem/skinCli/internal/model"
	"github.com/florentem/skinCli/internal/skin"
)

func dummyPlayer() *model.Player {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 8; y < 16; y++ {
		for x := 8; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 210, G: 160, B: 120, A: 255})
		}
	}
	img.SetNRGBA(40, 8, color.NRGBA{R: 255, G: 215, B: 0, A: 255})
	return &model.Player{Username: "Test", Model: model.ModelClassic, Skin: img}
}

func TestApplyFastfetchJSONC(t *testing.T) {
	cfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgHome)

	ffDir := filepath.Join(cfgHome, "fastfetch")
	if err := os.MkdirAll(ffDir, 0o755); err != nil {
		t.Fatal(err)
	}
	orig := `{
  // Keep user comment
  "logo": {
    "type": "auto",
    "source": "~/.config/fastfetch/logo.txt",
    "padding": { "right": 4 }
  },
  "modules": ["os"]
}
`
	jsoncPath := filepath.Join(ffDir, "config.jsonc")
	if err := os.WriteFile(jsoncPath, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	logoPath, updatedCfg, err := ApplyFastfetch(dummyPlayer(), skin.HeadOptions{Scale: 4, ShowOverlay: true})
	if err != nil {
		t.Fatalf("ApplyFastfetch failed: %v", err)
	}
	if updatedCfg != jsoncPath {
		t.Fatalf("expected %s, got %s", jsoncPath, updatedCfg)
	}
	if !fileExists(logoPath) {
		t.Fatalf("expected logo file at %s", logoPath)
	}
	bak, err := os.ReadFile(jsoncPath + ".bak")
	if err != nil || string(bak) != orig {
		t.Fatalf("expected untouched .bak backup")
	}
	gotBytes, err := os.ReadFile(jsoncPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	for _, want := range []string{"// Keep user comment", `"file-raw"`, logoPath, `"padding": { "right": 4 }`, `"modules": ["os"]`} {
		if !strings.Contains(got, want) {
			t.Errorf("updated JSONC missing %q:\n%s", want, got)
		}
	}
}

func TestApplyNeofetchIdempotent(t *testing.T) {
	cfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgHome)

	nfDir := filepath.Join(cfgHome, "neofetch")
	if err := os.MkdirAll(nfDir, 0o755); err != nil {
		t.Fatal(err)
	}
	orig := "image_backend=\"chafa\"\nimage_source=\"/tmp/old.png\"\n"
	confPath := filepath.Join(nfDir, "config.conf")
	if err := os.WriteFile(confPath, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, scale := range []int{4, 2} {
		asset, outCfg, _, err := ApplyNeofetch(dummyPlayer(), skin.HeadOptions{Scale: scale, ShowOverlay: true})
		if err != nil {
			t.Fatalf("ApplyNeofetch failed: %v", err)
		}
		if outCfg != confPath || !strings.HasSuffix(asset, "skincli-head.txt") {
			t.Fatalf("unexpected outputs: asset=%s cfg=%s", asset, outCfg)
		}
	}

	gotBytes, _ := os.ReadFile(confPath)
	got := string(gotBytes)
	if strings.Count(got, neofetchBlockStart) != 1 {
		t.Fatalf("expected exactly 1 skinCli block after repeated apply, got:\n%s", got)
	}
	if !strings.Contains(got, "ascii_len=18") || !strings.Contains(got, `image_backend="ascii"`) {
		t.Fatalf("expected updated ascii_len=18 and image_backend=ascii, got:\n%s", got)
	}
}
