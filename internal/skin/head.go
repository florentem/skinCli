package skin

import (
	"image"
	"image/color"

	"github.com/florentem/skinCli/internal/model"
)

// HeadOptions configures head-only export rendering for fetch tools.
type HeadOptions struct {
	Yaw         Yaw
	Scale       int // 1..4
	ShowOverlay bool
	Bg          *color.NRGBA
}

// ComposeHead builds the scaled pixel grid of the character's head only.
func ComposeHead(skinImg image.Image, opts HeadOptions) image.Image {
	g := buildHeadGrid(skinImg, opts)
	out := image.NewNRGBA(image.Rect(0, 0, g.w, g.h))
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			c := g.at(x, y)
			if opts.Bg != nil {
				c = BlendOver(*opts.Bg, c)
			}
			out.SetNRGBA(x, y, c)
		}
	}
	return out
}

// RenderHead renders only the head into ANSI TrueColor half-block lines.
func RenderHead(skinImg image.Image, opts HeadOptions) string {
	return renderGrid(buildHeadGrid(skinImg, opts), opts.Bg)
}

// UpscaleNearest scales an image by an integer factor with sharp pixel edges.
func UpscaleNearest(src image.Image, factor int) image.Image {
	if factor <= 1 || src == nil {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w*factor, h*factor))
	for y := 0; y < h*factor; y++ {
		sy := b.Min.Y + y/factor
		for x := 0; x < w*factor; x++ {
			sx := b.Min.X + x/factor
			dst.SetNRGBA(x, y, color.NRGBAModel.Convert(src.At(sx, sy)).(color.NRGBA))
		}
	}
	return dst
}

func buildHeadGrid(img image.Image, opts HeadOptions) pixelGrid {
	scale := opts.Scale
	if scale < 1 {
		scale = 4
	}
	if scale > 4 {
		scale = 4
	}
	pad := scale / 2
	size := scale*8 + 2*pad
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
		blit(0, 0, scale*8+2*pad, scale*8+2*pad, uv.headOverlay.forYaw(opts.Yaw))
	}
	return grid
}
