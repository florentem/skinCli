package skin

import (
	"image"
	"image/color"

	"github.com/florentem/skinCli/internal/model"
)

// HeadOptions configures head-only rendering for fetch tools.
type HeadOptions struct {
	Yaw         Yaw
	Scale       int // 1..4
	ShowOverlay bool
	Bg          *color.NRGBA
}

// HeadWidth returns the terminal column width of a rendered head for the given scale.
func HeadWidth(scale int) int {
	if scale < 1 || scale > 4 {
		scale = 4
	}
	pad := scale / 2
	return scale*8 + 2*pad
}

// RenderHead renders only the head into ANSI TrueColor half-block lines.
func RenderHead(skinImg image.Image, opts HeadOptions) string {
	return renderGrid(buildHeadGrid(skinImg, opts), opts.Bg)
}

func buildHeadGrid(img image.Image, opts HeadOptions) pixelGrid {
	scale := opts.Scale
	if scale < 1 || scale > 4 {
		scale = 4
	}
	pad := scale / 2
	size := HeadWidth(scale)
	grid := newPixelGrid(size, size)
	if img == nil {
		return grid
	}

	b := img.Bounds()
	imgW, imgH := b.Dx(), b.Dy()
	if imgW == 0 || imgH == 0 {
		return grid
	}
	baseH := 64
	if imgW == 2*imgH {
		baseH = 32
	}

	uv := newSkinUV(model.ModelClassic, baseH == 32)
	sample := func(sx, sy int) color.NRGBA {
		px := b.Min.X + sx*imgW/64
		py := b.Min.Y + sy*imgH/baseH
		return color.NRGBAModel.Convert(img.At(px, py)).(color.NRGBA)
	}

	blit := func(dx, dy, dw, dh int, r rect) {
		for py := 0; py < dh; py++ {
			sy := ((2*py + 1) * r.h) / (2 * dh)
			for px := 0; px < dw; px++ {
				sx := ((2*px + 1) * r.w) / (2 * dw)
				grid.blend(dx+px, dy+py, sample(r.x+sx, r.y+sy))
			}
		}
	}

	blit(pad, pad, scale*8, scale*8, uv.headBase.forYaw(opts.Yaw))
	if opts.ShowOverlay {
		blit(0, 0, size, size, uv.headOverlay.forYaw(opts.Yaw))
	}
	return grid
}
