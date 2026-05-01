package dialogbox

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Model struct {
	title    string
	message  string
	buttons  []string
	selected int
	width    int
	visible  bool
}

func New(width int) *Model {
	return &Model{width: width}
}

func (m *Model) Show(title, message string, buttons []string) {
	m.title = title
	m.message = message
	m.buttons = buttons
	m.selected = 0
	m.visible = true
}

func (m *Model) Hide() {
	m.visible = false
}

func (m *Model) IsVisible() bool {
	return m.visible
}

func (m *Model) Selected() string {
	if len(m.buttons) == 0 {
		return ""
	}
	return m.buttons[m.selected]
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "left", "h":
			if m.selected > 0 {
				m.selected--
			}
		case "right", "l":
			if m.selected < len(m.buttons)-1 {
				m.selected++
			}
		case "enter":
			return tea.Cmd(func() tea.Msg {
				return DialogResultMsg{Button: m.buttons[m.selected]}
			})
		case "esc":
			m.Hide()
		}
	}
	return nil
}

type DialogResultMsg struct {
	Button string
}

func (m *Model) Render() string {
	if !m.visible {
		return ""
	}

	s := theme.DefaultStyles()

	titleStyle := s.PanelTitle.Width(m.width - 6)
	titleLine := titleStyle.Render(m.title)

	msgStyle := s.Body.Width(m.width - 6).Align(lipgloss.Center)
	msgLine := msgStyle.Render(m.message)

	var btns []string
	for i, btn := range m.buttons {
		var btnStyle lipgloss.Style
		if i == m.selected {
			btnStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(theme.ColorGold).
				Background(theme.ColorSecondary).
				Padding(0, 2).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(theme.ColorGold)
		} else {
			btnStyle = lipgloss.NewStyle().
				Foreground(theme.ColorText).
				Padding(0, 2).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(theme.ColorSecondary)
		}
		btns = append(btns, btnStyle.Render(btn))
	}

	buttonsLine := lipgloss.JoinHorizontal(lipgloss.Center, btns...)

	content := lipgloss.JoinVertical(lipgloss.Center,
		titleLine,
		"",
		msgLine,
		"",
		buttonsLine,
	)

	dialogStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorPrimary).
		Padding(1, 3).
		Width(m.width)

	return lipgloss.Place(m.width+4, 10, lipgloss.Center, lipgloss.Center,
		dialogStyle.Render(content))
}

func (m *Model) RenderSimple() string {
	if !m.visible {
		return ""
	}

	s := theme.DefaultStyles()

	titleStyle := s.PanelTitle.Width(m.width - 6)
	titleLine := titleStyle.Render(m.title)

	msgStyle := s.Body.Width(m.width - 6).Align(lipgloss.Center)
	msgLine := msgStyle.Render(m.message)

	var btns []string
	for i, btn := range m.buttons {
		var btnStr string
		if i == m.selected {
			btnStr = fmt.Sprintf("[%s]", btn)
		} else {
			btnStr = fmt.Sprintf(" %s ", btn)
		}
		btns = append(btns, btnStr)
	}

	buttonsLine := strings.Join(btns, "  ")

	content := lipgloss.JoinVertical(lipgloss.Center,
		titleLine,
		"",
		msgLine,
		"",
		buttonsLine,
	)

	dialogStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorPrimary).
		Padding(1, 3).
		Width(m.width)

	return dialogStyle.Render(content)
}
