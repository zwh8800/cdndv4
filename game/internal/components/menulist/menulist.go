package menulist

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Item struct {
	ID          string
	Label       string
	Description string
	Disabled    bool
}

type Model struct {
	items  []Item
	cursor int
	title  string
	width  int
}

func New(title string, width int) *Model {
	return &Model{title: title, width: width}
}

func (m *Model) SetItems(items []Item) {
	m.items = items
	if m.cursor >= len(items) {
		m.cursor = len(items) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) Selected() Item {
	if len(m.items) == 0 {
		return Item{}
	}
	return m.items[m.cursor]
}

func (m *Model) Cursor() int {
	return m.cursor
}

func (m *Model) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *Model) MoveDown() {
	if m.cursor < len(m.items)-1 {
		m.cursor++
	}
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			m.MoveUp()
		case "down", "j":
			m.MoveDown()
		}
	}
	return nil
}

func (m *Model) Render() string {
	s := theme.DefaultStyles()

	titleStyle := s.PanelTitle.Width(m.width - 4)
	titleLine := titleStyle.Render(m.title)

	var lines []string
	for i, item := range m.items {
		num := fmt.Sprintf("%d.", i+1)
		var line string
		if item.Disabled {
			line = s.Dim.Render(fmt.Sprintf("  %s %s", num, item.Label))
		} else if i == m.cursor {
			line = s.MenuItemSelected.Render(fmt.Sprintf("> %s %s", num, item.Label))
		} else {
			line = s.MenuItem.Render(fmt.Sprintf("  %s %s", num, item.Label))
		}
		lines = append(lines, line)
		if i == m.cursor && item.Description != "" {
			descLine := s.Dim.Render(fmt.Sprintf("    %s", item.Description))
			lines = append(lines, descLine)
		}
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.Width(m.width - 2)

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		panel.Render(content),
	)
}
