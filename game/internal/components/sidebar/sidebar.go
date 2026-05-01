package sidebar

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Model struct {
	width       int
	height      int
	title       string
	content     string
	scrollOffset int
}

func New(width, height int) *Model {
	return &Model{width: width, height: height}
}

func (m *Model) SetTitle(title string) {
	m.title = title
}

func (m *Model) SetContent(content string) {
	m.content = content
}

func (m *Model) ScrollUp() {
	if m.scrollOffset > 0 {
		m.scrollOffset--
	}
}

func (m *Model) ScrollDown() {
	m.scrollOffset++
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return nil
}

func (m *Model) Render() string {
	s := theme.DefaultStyles()

	titleStyle := s.PanelTitle.Width(m.width - 4)
	titleLine := titleStyle.Render(m.title)

	lines := strings.Split(m.content, "\n")
	innerHeight := m.height - 4
	if innerHeight < 1 {
		innerHeight = 1
	}

	start := m.scrollOffset
	if start > len(lines) {
		start = len(lines)
	}
	end := start + innerHeight
	if end > len(lines) {
		end = len(lines)
	}

	visible := lines[start:end]
	contentStr := strings.Join(visible, "\n")

	panel := s.Panel.
		Width(m.width - 2).
		Height(m.height - 2)

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		panel.Render(contentStr),
	)
}
