package skin

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/florentem/skinCli/internal/model"
)

func fillRect(img *image.NRGBA, x0, y0, w, h int, c color.NRGBA) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}

func TestCompose6PlanesAnd2xOffset(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))

	headFront := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	headRight := color.NRGBA{R: 0, G: 255, B: 0, A: 255}
	headBack := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
	headLeft := color.NRGBA{R: 255, G: 255, B: 0, A: 255}
	headTop := color.NRGBA{R: 120, G: 0, B: 120, A: 255}
	headBottom := color.NRGBA{R: 0, G: 120, B: 120, A: 255}
	hatFront := color.NRGBA{R: 200, G: 100, B: 50, A: 255}
	legBottom := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	armFront := color.NRGBA{R: 40, G: 50, B: 60, A: 255}

	fillRect(img, 8, 0, 8, 8, headTop)
	fillRect(img, 16, 0, 8, 8, headBottom)
	fillRect(img, 0, 8, 8, 8, headRight)
	fillRect(img, 8, 8, 8, 8, headFront)
	fillRect(img, 16, 8, 8, 8, headLeft)
	fillRect(img, 24, 8, 8, 8, headBack)
	img.SetNRGBA(40, 8, hatFront)
	fillRect(img, 44, 20, 4, 12, armFront)
	fillRect(img, 8, 16, 4, 4, legBottom)

	vFront := View{Yaw: YawFront, Pitch: PitchLevel}
	gFront := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: vFront, ShowOverlay: true})
	if gFront.at(4, 0) != hatFront {
		t.Fatalf("expected hat overlay at (4,0), got %+v", gFront.at(4, 0))
	}
	if gFront.at(0, 8) != armFront {
		t.Fatalf("expected right arm at (0,8), got %+v", gFront.at(0, 8))
	}

	if got := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawRight, Pitch: PitchLevel}}).at(4, 0); got != headRight {
		t.Fatalf("expected right head face, got %+v", got)
	}
	if got := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawBack, Pitch: PitchLevel}}).at(4, 0); got != headBack {
		t.Fatalf("expected back head face, got %+v", got)
	}
	if got := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawLeft, Pitch: PitchLevel}}).at(4, 0); got != headLeft {
		t.Fatalf("expected left head face, got %+v", got)
	}

	gTop := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawFront, Pitch: PitchTop}})
	if gTop.at(4, 12) != headTop {
		t.Fatalf("expected head top centered vertically at (4,12), got %+v", gTop.at(4, 12))
	}

	gBottom := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawFront, Pitch: PitchBottom}})
	if gBottom.at(4, 12) != headBottom || gBottom.at(4, 14) != legBottom {
		t.Fatalf("expected head bottom chin at (4,12) and leg sole at (4,14), got %+v and %+v", gBottom.at(4, 12), gBottom.at(4, 14))
	}

	g2x := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: vFront, ShowOverlay: true, HiRes: true})
	if g2x.w != 34 || g2x.h != 66 {
		t.Fatalf("expected 34x66 2x grid, got %dx%d", g2x.w, g2x.h)
	}
	if g2x.at(8, 0) != hatFront {
		t.Fatalf("expected 2x hat protrusion at (8,0), got %+v", g2x.at(8, 0))
	}
}

func TestCapeOnBackAndToggle(t *testing.T) {
	skinImg := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	torsoBack := color.NRGBA{R: 50, G: 60, B: 70, A: 255}
	fillRect(skinImg, 32, 20, 8, 12, torsoBack)

	capeImg := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	capeCol := color.NRGBA{R: 200, G: 20, B: 20, A: 255}
	fillRect(capeImg, 1, 1, 10, 16, capeCol)

	withCape := composeView(skinImg, capeImg, RenderOptions{
		Model:    model.ModelClassic,
		View:     View{Yaw: YawBack, Pitch: PitchLevel},
		ShowCape: true,
	})
	if withCape.at(3, 8) != capeCol || withCape.at(12, 23) != capeCol {
		t.Fatalf("expected cape across back (3..12, 8..23), got %+v and %+v", withCape.at(3, 8), withCape.at(12, 23))
	}

	withoutCape := composeView(skinImg, capeImg, RenderOptions{
		Model:    model.ModelClassic,
		View:     View{Yaw: YawBack, Pitch: PitchLevel},
		ShowCape: false,
	})
	if withoutCape.at(4, 8) != torsoBack {
		t.Fatalf("expected torso back when cape disabled, got %+v", withoutCape.at(4, 8))
	}
}

func TestTopAndBottomRotationOrientation(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	frontEdge := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	backEdge := color.NRGBA{R: 0, G: 0, B: 255, A: 255}

	fillRect(img, 8, 7, 8, 1, frontEdge)
	fillRect(img, 8, 0, 8, 1, backEdge)

	gTopRight := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawRight, Pitch: PitchTop}})
	if gTopRight.at(4, 12) != backEdge || gTopRight.at(11, 12) != frontEdge {
		t.Fatalf("expected Top YawRight to place back on left and front on right, got %+v and %+v", gTopRight.at(4, 12), gTopRight.at(11, 12))
	}

	fillRect(img, 16, 7, 8, 1, frontEdge)
	fillRect(img, 16, 0, 8, 1, backEdge)
	gBotFront := composeView(img, nil, RenderOptions{Model: model.ModelClassic, View: View{Yaw: YawFront, Pitch: PitchBottom}})
	if gBotFront.at(4, 12) != frontEdge || gBotFront.at(4, 19) != backEdge {
		t.Fatalf("expected Bottom YawFront chin at top (y=12) and back at bottom (y=19), got %+v and %+v", gBotFront.at(4, 12), gBotFront.at(4, 19))
	}
}

func TestRenderDimensionsAndBackground(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	fillRect(img, 40, 8, 8, 8, color.NRGBA{R: 200, G: 100, B: 100, A: 128})
	bg := color.NRGBA{R: 0, G: 0, B: 0, A: 255}

	for _, tc := range []struct {
		hiRes bool
		bg    *color.NRGBA
		wantW int
		wantH int
	}{
		{false, nil, 16, 16},
		{true, &bg, 34, 33},
	} {
		out := Render(img, nil, RenderOptions{
			Model:       model.ModelClassic,
			View:        View{Yaw: YawFront, Pitch: PitchLevel},
			ShowOverlay: true,
			HiRes:       tc.hiRes,
			Bg:          tc.bg,
		})
		lines := strings.Split(out, "\n")
		if len(lines) != tc.wantH {
			t.Fatalf("hiRes=%v lines=%d, want %d", tc.hiRes, len(lines), tc.wantH)
		}
		for i, line := range lines {
			if w := ansi.StringWidth(line); w != tc.wantW {
				t.Fatalf("hiRes=%v line %d width=%d, want %d", tc.hiRes, i, w, tc.wantW)
			}
		}
		if tc.bg != nil && !strings.Contains(out, "100;50;50") {
			t.Fatalf("expected 50%% alpha blended against black background (200->100, 100->50)")
		}
	}
}

func TestRenderViewCube(t *testing.T) {
	if !strings.Contains(RenderViewCube(View{YawBack, PitchBottom}), "BOT") {
		t.Fatal("expected BOT on PitchBottom cube")
	}
}

func TestRenderHeadDimensions(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	fillRect(img, 8, 8, 8, 8, color.NRGBA{R: 200, G: 150, B: 100, A: 255})

	for _, tc := range []struct {
		scale int
		wantW int
		wantH int
	}{
		{1, 8, 4},
		{2, 18, 9},
		{3, 26, 13},
		{4, 36, 18},
	} {
		out := RenderHead(img, HeadOptions{Yaw: YawFront, Scale: tc.scale, ShowOverlay: true})
		lines := strings.Split(out, "\n")
		if len(lines) != tc.wantH {
			t.Fatalf("scale=%d lines=%d, want %d", tc.scale, len(lines), tc.wantH)
		}
		if w := ansi.StringWidth(lines[0]); w != tc.wantW {
			t.Fatalf("scale=%d width=%d, want %d", tc.scale, w, tc.wantW)
		}
	}
}
