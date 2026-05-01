package statusbar

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Model struct {
	width     int
	sceneName string
	gameTime  string
	partyHP   string
	level     int
}

func New(width int) *Model {
	return &Model{width: width}
}

func (m *Model) SetInfo(sceneName, gameTime, partyHP string, level int) {
	m.sceneName = sceneName
	m.gameTime = gameTime
	m.partyHP = partyHP
	m.level = level
}

func (m *Model) SetWidth(width int) {
	m.width = width
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	}
	return nil
}

func (m *Model) Render() string {
	s := theme.DefaultStyles()
	icons := theme.DefaultIcons()

	left := fmt.Sprintf("%s D&D 5e", icons.Sword)
	scene := fmt.Sprintf("场景: %s", m.sceneName)
	time := fmt.Sprintf("时间: %s", m.gameTime)
	hp := fmt.Sprintf("生命: %s", m.partyHP)
	lv := fmt.Sprintf("等级%d", m.level)

	goldStyle := lipgloss.NewStyle().Foreground(theme.ColorGold).Bold(true)
	sep := s.Dim.Render(" | ")
	content := lipgloss.JoinHorizontal(lipgloss.Center,
		s.Highlight.Render(left),
		sep,
		s.Body.Render(scene),
		sep,
		s.Body.Render(time),
		sep,
		s.Body.Render(hp),
		sep,
		goldStyle.Render(lv),
	)

	return s.StatusBar.Width(m.width).Render(content)
}
