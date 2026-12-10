package skin

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	cubeEdgeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cubeDimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	cubeActiveStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
)

// RenderViewCube draws a compact 11x5 isometric View Cube indicating the active plane.
func RenderViewCube(v View) string {
	edge := cubeEdgeStyle.Render
	dim := cubeDimStyle.Render
	active := cubeActiveStyle.Render

	frontText := center7(v.Yaw.Label())
	sideText := v.Yaw.Next().ShortLabel()

	if v.Pitch == PitchBottom {
		lines := []string{
			edge("╭───────╮  "),
			edge("│") + dim(frontText) + edge("│╲ "),
			edge("╰───────╯") + dim(sideText) + edge("│"),
			edge(" ╲") + active("  BOT  ") + edge("╲│"),
			edge("  ╰───────╯"),
		}
		return strings.Join(lines, "\n")
	}

	topText := dim("  TOP  ")
	frontStyled := active(frontText)
	if v.Pitch == PitchTop {
		topText = active("  TOP  ")
		frontStyled = dim(frontText)
	}

	lines := []string{
		edge("  ╭───────╮"),
		edge(" ╱") + topText + edge("╱│"),
		edge("╭───────╮") + dim(sideText) + edge("│"),
		edge("│") + frontStyled + edge("│╱ "),
		edge("╰───────╯  "),
	}
	return strings.Join(lines, "\n")
}

func center7(s string) string {
	if len(s) >= 7 {
		return s[:7]
	}
	left := (7 - len(s)) / 2
	right := 7 - len(s) - left
	return fmt.Sprintf("%s%s%s", strings.Repeat(" ", left), s, strings.Repeat(" ", right))
}
