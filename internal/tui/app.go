package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/florentem/skinCli/internal/config"
	"github.com/florentem/skinCli/internal/model"
	"github.com/florentem/skinCli/internal/skin"
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true)
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	accentStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	borderStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("238")).Padding(0, 1)
	compactBox   = lipgloss.NewStyle().Padding(0, 1)
	currentEntry = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
)

// Model holds TUI state for viewing a player's 6 skin planes, cape, name history, and settings.
type Model struct {
	player      *model.Player
	cfg         config.Config
	view        skin.View
	showOverlay bool
	showCape    bool
	scroll      int
	width       int
	height      int
	inSettings  bool
	settings    settingsModel
	cache       map[renderKey]string
}

type renderKey struct {
	view    skin.View
	overlay bool
	cape    bool
	hiRes   bool
}

// New creates an initialized Bubble Tea model for the given player and config.
func New(player *model.Player, cfg config.Config) Model {
	return Model{
		player:      player,
		cfg:         cfg,
		view:        skin.View{Yaw: skin.YawFront, Pitch: skin.PitchLevel},
		showOverlay: true,
		showCape:    player.Cape != nil,
		cache:       make(map[renderKey]string, 32),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clampScroll()

	case tea.KeyMsg:
		key := normalizeKey(msg)
		if m.inSettings {
			closed, quit := m.settings.handleKey(key)
			if quit {
				return m, tea.Quit
			}
			if closed {
				m.cfg = m.settings.cfg
				m.cache = make(map[renderKey]string, 32)
				m.inSettings = false
			}
			return m, nil
		}

		switch key {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "right", "d":
			m.view.Yaw = m.view.Yaw.Next()
		case "left", "a":
			m.view.Yaw = m.view.Yaw.Prev()
		case "up", "w":
			if m.view.Pitch < skin.PitchTop {
				m.view.Pitch++
			}
		case "down":
			if m.view.Pitch > skin.PitchBottom {
				m.view.Pitch--
			}
		case "pgup":
			if m.scroll > 0 {
				m.scroll--
			}
		case "pgdown":
			m.scroll++
			m.clampScroll()
		case "o", " ":
			m.showOverlay = !m.showOverlay
		case "c":
			if m.player.Cape != nil {
				m.showCape = !m.showCape
			}
		case "s":
			m.settings = newSettingsModel(m.cfg, false)
			m.inSettings = true
		}
	}
	return m, nil
}

func (m Model) useHiRes() bool {
	switch m.cfg.Scale {
	case config.ScaleHiRes:
		return true
	case config.ScaleCompact:
		return false
	default:
		if m.height <= 0 {
			return true
		}
		if m.width > 0 && m.width < 78 {
			return m.height >= 52
		}
		return m.height >= 38
	}
}

func (m *Model) clampScroll() {
	maxOffset := len(m.player.History) - m.historyPageSize()
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.scroll > maxOffset {
		m.scroll = maxOffset
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m Model) historyPageSize() int {
	if m.height <= 0 {
		return 20
	}
	avail := m.height - 13
	if m.width > 0 && m.width < 78 {
		if m.useHiRes() {
			avail -= 35
		} else {
			avail -= 18
		}
	}
	if avail < 4 {
		return 4
	}
	if avail > 28 {
		return 28
	}
	return avail
}

func (m Model) renderedSkin() string {
	if m.player.Skin == nil {
		return mutedStyle.Render("No skin available")
	}
	hiRes := m.useHiRes()
	key := renderKey{view: m.view, overlay: m.showOverlay, cape: m.showCape, hiRes: hiRes}
	if cached, ok := m.cache[key]; ok {
		return cached
	}
	out := skin.Render(m.player.Skin, m.player.Cape, skin.RenderOptions{
		Model:       m.player.Model,
		View:        m.view,
		ShowOverlay: m.showOverlay,
		ShowCape:    m.showCape,
		HiRes:       hiRes,
		Bg:          m.cfg.BackgroundColor(),
	})
	m.cache[key] = out
	return out
}

func (m Model) View() string {
	if m.inSettings {
		body := m.settings.view()
		if m.cfg.Border && (m.width == 0 || m.width >= 60) && (m.height == 0 || m.height >= 16) {
			return borderStyle.Render(body)
		}
		return compactBox.Render(body)
	}

	spriteBox := lipgloss.NewStyle().Width(36).Align(lipgloss.Center).Render(m.renderedSkin())
	infoCol := m.renderInfoPanel()
	cube := skin.RenderViewCube(m.view)
	hintsBlock := m.renderHintsBlock()

	useBorder := m.cfg.Border && (m.height == 0 || (m.useHiRes() && m.height >= 41) || (!m.useHiRes() && m.height >= 24))
	hasGap := m.height == 0 || (m.useHiRes() && m.height >= 40) || (!m.useHiRes() && m.height >= 23)

	var content string
	if m.width > 0 && m.width < 78 {
		var bottom string
		if m.width < 46 {
			bottom = lipgloss.JoinVertical(lipgloss.Center, cube, hintsBlock)
		} else {
			bottom = lipgloss.JoinHorizontal(lipgloss.Center, cube, "   ", hintsBlock)
		}
		content = lipgloss.JoinVertical(lipgloss.Left, spriteBox, "", infoCol, "", bottom)
	} else {
		topRow := lipgloss.JoinHorizontal(lipgloss.Top, spriteBox, "  ", infoCol)
		cubeBox := lipgloss.NewStyle().Width(36).Align(lipgloss.Center).Render(cube)
		bottomRow := lipgloss.JoinHorizontal(lipgloss.Center, cubeBox, "  ", hintsBlock)
		if hasGap {
			content = lipgloss.JoinVertical(lipgloss.Left, topRow, "", bottomRow)
		} else {
			content = lipgloss.JoinVertical(lipgloss.Left, topRow, bottomRow)
		}
	}

	if !useBorder {
		return compactBox.Render(content)
	}
	return borderStyle.Render(content)
}

func (m Model) renderHintsBlock() string {
	line1 := []keyHint{{"←/→/↑/↓", "rotate"}, {"o", "overlay"}}
	if m.player.Cape != nil {
		line1 = append(line1, keyHint{"c", "cape"})
	}

	var line2 []keyHint
	if len(m.player.History) > m.historyPageSize() {
		line2 = append(line2, keyHint{"PgUp/PgDn", "history"})
	}
	line2 = append(line2, keyHint{"s", "settings"}, keyHint{"q", "quit"})

	lines := []string{renderHints(line1...), renderHints(line2...)}

	var offFlags []string
	if !m.showOverlay {
		offFlags = append(offFlags, "overlay off")
	}
	if m.player.Cape != nil && !m.showCape {
		offFlags = append(offFlags, "cape off")
	}
	if len(offFlags) > 0 {
		lines = append(lines, mutedStyle.Render(strings.Join(offFlags, " · ")))
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderInfoPanel() string {
	var b strings.Builder

	modelLabel := "Classic"
	if m.player.Model == model.ModelSlim {
		modelLabel = "Slim"
	}
	capeLabel := "None"
	if m.player.Cape != nil {
		capeLabel = "Yes"
	}

	b.WriteString(titleStyle.Render(m.player.Username))
	b.WriteByte('\n')
	b.WriteString(mutedStyle.Render(m.player.DisplayUUID))
	b.WriteByte('\n')
	b.WriteString(mutedStyle.Render("Model: "))
	b.WriteString(modelLabel)
	b.WriteString("   ")
	b.WriteString(mutedStyle.Render("Cape: "))
	b.WriteString(capeLabel)
	b.WriteString("\n\n")

	hist := m.player.History
	if len(hist) == 0 {
		b.WriteString(accentStyle.Render("Name History"))
		b.WriteByte('\n')
		note := m.player.HistoryNote
		if note == "" {
			note = "no data"
		}
		b.WriteString(mutedStyle.Render(note))
		return b.String()
	}

	fmt.Fprintf(&b, "%s %s\n", accentStyle.Render("Name History"), mutedStyle.Render(fmt.Sprintf("(%d)", len(hist))))

	pageSize := m.historyPageSize()
	start := m.scroll
	if start >= len(hist) {
		start = len(hist) - 1
	}
	if start < 0 {
		start = 0
	}
	end := start + pageSize
	if end > len(hist) {
		end = len(hist)
	}

	maxNameLen := 0
	for _, entry := range hist[start:end] {
		if len(entry.Name) > maxNameLen {
			maxNameLen = len(entry.Name)
		}
	}
	if maxNameLen < 12 {
		maxNameLen = 12
	}

	dateLayout := m.cfg.TimeLayout()
	for i := start; i < end; i++ {
		entry := hist[i]
		num := len(hist) - i
		dateStr := "initial"
		if entry.ChangedAt != nil {
			dateStr = entry.ChangedAt.Format(dateLayout)
		} else if i == 0 && len(hist) > 1 {
			dateStr = "current"
		}

		namePad := fmt.Sprintf("%-*s", maxNameLen, entry.Name)
		if i == 0 {
			namePad = currentEntry.Render(namePad)
		}
		fmt.Fprintf(&b, "%s %s  %s\n",
			mutedStyle.Render(fmt.Sprintf("%2d.", num)),
			namePad,
			mutedStyle.Render(dateStr),
		)
	}

	if len(hist) > pageSize {
		fmt.Fprintf(&b, "%s", mutedStyle.Render(fmt.Sprintf("showing %d-%d of %d", start+1, end, len(hist))))
	}

	return strings.TrimRight(b.String(), "\n")
}
