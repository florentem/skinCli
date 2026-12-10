package skin

import (
	"image"
	"image/color"

	"github.com/florentem/skinCli/internal/model"
)

// RenderOptions configures skin and cape projection and output styling.
type RenderOptions struct {
	Model       model.SkinModel
	View        View
	ShowOverlay bool
	ShowCape    bool
	HiRes       bool
	Bg          *color.NRGBA
}

type pixelGrid struct {
	w, h int
	pix  []color.NRGBA
}

func newPixelGrid(w, h int) pixelGrid {
	return pixelGrid{w: w, h: h, pix: make([]color.NRGBA, w*h)}
}

func (g pixelGrid) at(x, y int) color.NRGBA {
	return g.pix[y*g.w+x]
}

func (g *pixelGrid) blend(x, y int, c color.NRGBA) {
	if x < 0 || x >= g.w || y < 0 || y >= g.h {
		return
	}
	idx := y*g.w + x
	g.pix[idx] = BlendOver(g.pix[idx], c)
}

func composeView(img, cape image.Image, opts RenderOptions) pixelGrid {
	scale, pad := 1, 0
	if opts.HiRes {
		scale, pad = 2, 1
	}

	frameW := scale*16 + 2*pad
	frameH := scale*32 + 2*pad
	frame := newPixelGrid(frameW, frameH)
	if img == nil {
		return frame
	}

	bounds := img.Bounds()
	imgW, imgH := bounds.Dx(), bounds.Dy()
	if imgW == 0 || imgH == 0 {
		return frame
	}

	legacy := imgW == 2*imgH
	baseH := 64
	if legacy {
		baseH = 32
	}

	uv := newSkinUV(opts.Model, legacy)
	armW := uv.armWidth
	off := 4 - armW

	sampleFrom := func(srcImg image.Image, baseW, baseH int) func(int, int) color.NRGBA {
		sb := srcImg.Bounds()
		sw, sh := sb.Dx(), sb.Dy()
		return func(sx, sy int) color.NRGBA {
			px := sb.Min.X + sx*sw/baseW
			py := sb.Min.Y + sy*sh/baseH
			return color.NRGBAModel.Convert(srcImg.At(px, py)).(color.NRGBA)
		}
	}

	sample := sampleFrom(img, 64, baseH)

	blitScaled := func(dst *pixelGrid, dx, dy, dw, dh int, r rect, samp func(int, int) color.NRGBA) {
		if r.w == 0 || r.h == 0 {
			return
		}
		for py := 0; py < dh; py++ {
			sy := ((2*py + 1) * r.h) / (2 * dh)
			if r.flipY {
				sy = r.h - 1 - sy
			}
			for px := 0; px < dw; px++ {
				sx := ((2*px + 1) * r.w) / (2 * dw)
				if r.flipX {
					sx = r.w - 1 - sx
				}
				dst.blend(dx+px, dy+py, samp(r.x+sx, r.y+sy))
			}
		}
	}

	drawBase := func(dst *pixelGrid, x1, y1 int, r rect) {
		blitScaled(dst, pad+scale*x1, pad+scale*y1, scale*r.w, scale*r.h, r, sample)
	}
	drawOver := func(dst *pixelGrid, x1, y1 int, r rect) {
		blitScaled(dst, scale*x1, scale*y1, scale*r.w+2*pad, scale*r.h+2*pad, r, sample)
	}

	view := opts.View
	showOverlay := opts.ShowOverlay

	if view.Pitch == PitchLevel {
		switch view.Yaw {
		case YawFront:
			drawBase(&frame, off+armW, 0, uv.headBase.front)
			drawBase(&frame, off, 8, uv.rightArmBase.front)
			drawBase(&frame, off+armW, 8, uv.torsoBase.front)
			drawBase(&frame, off+armW+8, 8, uv.leftArmBase.front)
			drawBase(&frame, off+armW, 20, uv.rightLegBase.front)
			drawBase(&frame, off+armW+4, 20, uv.leftLegBase.front)
			if showOverlay {
				drawOver(&frame, off+armW, 20, uv.rightLegOverlay.front)
				drawOver(&frame, off+armW+4, 20, uv.leftLegOverlay.front)
				drawOver(&frame, off+armW, 8, uv.torsoOverlay.front)
				drawOver(&frame, off, 8, uv.rightArmOverlay.front)
				drawOver(&frame, off+armW+8, 8, uv.leftArmOverlay.front)
				drawOver(&frame, off+armW, 0, uv.headOverlay.front)
			}

		case YawBack:
			drawBase(&frame, off+armW, 0, uv.headBase.back)
			drawBase(&frame, off, 8, uv.leftArmBase.back)
			drawBase(&frame, off+armW, 8, uv.torsoBase.back)
			drawBase(&frame, off+armW+8, 8, uv.rightArmBase.back)
			drawBase(&frame, off+armW, 20, uv.leftLegBase.back)
			drawBase(&frame, off+armW+4, 20, uv.rightLegBase.back)
			if showOverlay {
				drawOver(&frame, off+armW, 20, uv.leftLegOverlay.back)
				drawOver(&frame, off+armW+4, 20, uv.rightLegOverlay.back)
				drawOver(&frame, off+armW, 8, uv.torsoOverlay.back)
				drawOver(&frame, off, 8, uv.leftArmOverlay.back)
				drawOver(&frame, off+armW+8, 8, uv.rightArmOverlay.back)
			}
			if opts.ShowCape && cape != nil {
				cb := cape.Bounds()
				if cb.Dx() > 0 && cb.Dy() > 0 {
					capeSamp := sampleFrom(cape, 64, 32)
					capeRect := rect{x: 1, y: 1, w: 10, h: 16}
					blitScaled(&frame, pad+scale*3, pad+scale*8, scale*10, scale*16, capeRect, capeSamp)
				}
			}
			if showOverlay {
				drawOver(&frame, off+armW, 0, uv.headOverlay.back)
			}

		case YawRight:
			drawBase(&frame, 4, 0, uv.headBase.right)
			drawBase(&frame, 6, 8, uv.torsoBase.right)
			drawBase(&frame, 6, 8, uv.rightArmBase.right)
			drawBase(&frame, 6, 20, uv.rightLegBase.right)
			if showOverlay {
				drawOver(&frame, 6, 20, uv.rightLegOverlay.right)
				drawOver(&frame, 6, 8, uv.torsoOverlay.right)
				drawOver(&frame, 6, 8, uv.rightArmOverlay.right)
				drawOver(&frame, 4, 0, uv.headOverlay.right)
			}

		case YawLeft:
			drawBase(&frame, 4, 0, uv.headBase.left)
			drawBase(&frame, 6, 8, uv.torsoBase.left)
			drawBase(&frame, 6, 8, uv.leftArmBase.left)
			drawBase(&frame, 6, 20, uv.leftLegBase.left)
			if showOverlay {
				drawOver(&frame, 6, 20, uv.leftLegOverlay.left)
				drawOver(&frame, 6, 8, uv.torsoOverlay.left)
				drawOver(&frame, 6, 8, uv.leftArmOverlay.left)
				drawOver(&frame, 4, 0, uv.headOverlay.left)
			}
		}
		return frame
	}

	plane := newPixelGrid(scale*16+2*pad, scale*8+2*pad)
	if view.Pitch == PitchTop {
		drawBase(&plane, off, 2, uv.rightArmBase.top)
		drawBase(&plane, off+armW+8, 2, uv.leftArmBase.top)
		if showOverlay {
			drawOver(&plane, off, 2, uv.rightArmOverlay.top)
			drawOver(&plane, off+armW+8, 2, uv.leftArmOverlay.top)
		}
		drawBase(&plane, off+armW, 0, uv.headBase.top)
		if showOverlay {
			drawOver(&plane, off+armW, 0, uv.headOverlay.top)
		}
	} else {
		drawBase(&plane, off+armW, 0, uv.headBase.bottom)
		if showOverlay {
			drawOver(&plane, off+armW, 0, uv.headOverlay.bottom)
		}
		drawBase(&plane, off, 2, uv.rightArmBase.bottom)
		drawBase(&plane, off+armW+8, 2, uv.leftArmBase.bottom)
		drawBase(&plane, off+armW, 2, uv.rightLegBase.bottom)
		drawBase(&plane, off+armW+4, 2, uv.leftLegBase.bottom)
		if showOverlay {
			drawOver(&plane, off, 2, uv.rightArmOverlay.bottom)
			drawOver(&plane, off+armW+8, 2, uv.leftArmOverlay.bottom)
			drawOver(&plane, off+armW, 2, uv.rightLegOverlay.bottom)
			drawOver(&plane, off+armW+4, 2, uv.leftLegOverlay.bottom)
		}
	}

	rot := rotatePlane(plane, view.Yaw, view.Pitch == PitchTop)
	ox := (frameW - rot.w) / 2
	oy := (frameH - rot.h) / 2
	for y := 0; y < rot.h; y++ {
		for x := 0; x < rot.w; x++ {
			frame.blend(ox+x, oy+y, rot.at(x, y))
		}
	}
	return frame
}

func rotatePlane(g pixelGrid, yaw Yaw, isTop bool) pixelGrid {
	turnsCW := int(yaw)
	if isTop {
		turnsCW = (4 - int(yaw)) % 4
	}

	switch turnsCW {
	case 1:
		out := newPixelGrid(g.h, g.w)
		for y := 0; y < g.h; y++ {
			for x := 0; x < g.w; x++ {
				out.pix[x*out.w+(g.h-1-y)] = g.at(x, y)
			}
		}
		return out
	case 2:
		out := newPixelGrid(g.w, g.h)
		for y := 0; y < g.h; y++ {
			for x := 0; x < g.w; x++ {
				out.pix[(g.h-1-y)*out.w+(g.w-1-x)] = g.at(x, y)
			}
		}
		return out
	case 3:
		out := newPixelGrid(g.h, g.w)
		for y := 0; y < g.h; y++ {
			for x := 0; x < g.w; x++ {
				out.pix[(g.w-1-x)*out.w+y] = g.at(x, y)
			}
		}
		return out
	default:
		return g
	}
}

// BlendOver composites src over dst using straight-alpha Porter-Duff SrcOver.
func BlendOver(dst, src color.NRGBA) color.NRGBA {
	if src.A == 0 {
		return dst
	}
	if src.A == 255 || dst.A == 0 {
		return src
	}

	sa := uint32(src.A)
	da := uint32(dst.A)
	invSA := 255 - sa

	outA := sa + (da*invSA+127)/255
	if outA == 0 {
		return color.NRGBA{}
	}

	blendCh := func(sc, dc uint8) uint8 {
		num := uint32(sc)*sa + (uint32(dc)*da*invSA+127)/255
		return uint8((num + outA/2) / outA)
	}

	return color.NRGBA{
		R: blendCh(src.R, dst.R),
		G: blendCh(src.G, dst.G),
		B: blendCh(src.B, dst.B),
		A: uint8(outA),
	}
}
