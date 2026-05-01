package actionbar

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Action struct {
	ID        string
	Label     string
	Available bool
}

type ActionMenu struct {
	actions []Action
	width   int
}

func NewActionMenu(width int) *ActionMenu {
	return &ActionMenu{width: width}
}

func (am *ActionMenu) SetActions(actions []Action) {
	am.actions = actions
}

func (am *ActionMenu) Actions() []Action {
	return am.actions
}

func (am *ActionMenu) Render() string {
	s := theme.DefaultStyles()

	var parts []string
	for _, a := range am.actions {
		style := s.Body
		if !a.Available {
			style = s.Dim
		}
		parts = append(parts, style.Render(a.Label))
	}

	sep := s.Dim.Render("  ")
	content := strings.Join(parts, sep)

	panel := s.Panel.
		Width(am.width - 2).
		BorderForeground(theme.ColorSecondary)

	titleStyle := s.PanelTitle.Width(am.width - 4)
	titleLine := titleStyle.Render("行动")

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		panel.Render(content),
	)
}

func (am *ActionMenu) Width() int {
	return am.width
}

func (am *ActionMenu) SetWidth(width int) {
	am.width = width
}
