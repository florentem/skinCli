package tui

import (
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var cyrillicToQWERTY = map[rune]rune{
	'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p',
	'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k', 'д': 'l',
	'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm',
}

type keyHint struct {
	key  string
	desc string
}

var (
	hintKeyStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	hintDescStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
)

// normalizeKey maps Cyrillic ЙЦУКЕН runes and uppercase letters to lowercase QWERTY keys
// so single-key hotkeys work regardless of active OS keyboard layout or CapsLock.
func normalizeKey(msg tea.KeyMsg) string {
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
		r := unicode.ToLower(msg.Runes[0])
		if mapped, ok := cyrillicToQWERTY[r]; ok {
			return string(mapped)
		}
		return string(r)
	}
	return msg.String()
}

func renderHints(hints ...keyHint) string {
	parts := make([]string, 0, len(hints))
	for _, h := range hints {
		parts = append(parts, hintKeyStyle.Render(h.key)+" "+hintDescStyle.Render(h.desc))
	}
	return strings.Join(parts, "  ")
}
