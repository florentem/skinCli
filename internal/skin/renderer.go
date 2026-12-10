package skin

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

// Render converts a skin and optional cape into ANSI TrueColor half-block lines.
func Render(skinImg, capeImg image.Image, opts RenderOptions) string {
	return renderGrid(composeView(skinImg, capeImg, opts), opts.Bg)
}

func renderGrid(grid pixelGrid, bg *color.NRGBA) string {
	var b strings.Builder

	for y := 0; y < grid.h; y += 2 {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x := 0; x < grid.w; x++ {
			top := grid.at(x, y)
			bot := grid.at(x, y+1)
			if bg != nil {
				top = BlendOver(*bg, top)
				bot = BlendOver(*bg, bot)
			}

			topVis := top.A > 0
			botVis := bot.A > 0

			switch {
			case !topVis && !botVis:
				b.WriteString("\x1b[0m ")
			case topVis && !botVis:
				fmt.Fprintf(&b, "\x1b[49m\x1b[38;2;%d;%d;%dm▀", top.R, top.G, top.B)
			case !topVis && botVis:
				fmt.Fprintf(&b, "\x1b[49m\x1b[38;2;%d;%d;%dm▄", bot.R, bot.G, bot.B)
			case sameRGB(top, bot):
				fmt.Fprintf(&b, "\x1b[39m\x1b[48;2;%d;%d;%dm ", top.R, top.G, top.B)
			default:
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
					top.R, top.G, top.B, bot.R, bot.G, bot.B)
			}
		}
		b.WriteString("\x1b[0m")
	}

	return b.String()
}

func sameRGB(a, b color.NRGBA) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B
}
