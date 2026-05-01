package initiative

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Combatant struct {
	ID        string
	Name      string
	Initiative int
	CurrentHP int
	MaxHP     int
	IsPlayer  bool
	IsCurrent bool
}

type Model struct {
	combatants []Combatant
	width      int
}

func New(width int) *Model {
	return &Model{width: width}
}

func (m *Model) SetCombatants(combatants []Combatant) {
	sorted := make([]Combatant, len(combatants))
	copy(sorted, combatants)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Initiative > sorted[i].Initiative {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	m.combatants = sorted
}

func (m *Model) Combatants() []Combatant {
	return m.combatants
}

func (m *Model) SetCurrent(id string) {
	for i := range m.combatants {
		m.combatants[i].IsCurrent = m.combatants[i].ID == id
	}
}

func (m *Model) CurrentCombatant() *Combatant {
	for i := range m.combatants {
		if m.combatants[i].IsCurrent {
			return &m.combatants[i]
		}
	}
	return nil
}

func (m *Model) Render() string {
	if len(m.combatants) == 0 {
		return ""
	}

	s := theme.DefaultStyles()
	icons := theme.DefaultIcons()

	var parts []string
	for _, c := range m.combatants {
		var icon string
		if c.IsPlayer {
			icon = icons.Player
		} else {
			icon = icons.Enemy
		}

		hpRatio := float64(c.CurrentHP) / float64(c.MaxHP)
		if hpRatio < 0 {
			hpRatio = 0
		}
		if hpRatio > 1 {
			hpRatio = 1
		}

		var hpStyle lipgloss.Style
		if hpRatio > 0.5 {
			hpStyle = s.Success
		} else if hpRatio > 0.25 {
			hpStyle = s.Warning
		} else {
			hpStyle = s.Danger
		}

		hpText := fmt.Sprintf("%d/%d", c.CurrentHP, c.MaxHP)
		initText := fmt.Sprintf("(%d)", c.Initiative)

		nameStyle := s.Body
		if c.IsCurrent {
			nameStyle = s.Highlight.Bold(true)
		}

		deadStr := ""
		if c.CurrentHP <= 0 {
			deadStr = s.Danger.Render(" ✗")
		}

		part := fmt.Sprintf("%s %s %s %s%s",
			icon,
			nameStyle.Render(c.Name),
			s.Dim.Render(initText),
			hpStyle.Render(hpText),
			deadStr,
		)
		parts = append(parts, part)
	}

	sep := s.Dim.Render(" │ ")
	content := strings.Join(parts, sep)

	panel := s.Panel.
		Width(m.width - 2).
		BorderForeground(theme.ColorGold)

	titleStyle := s.PanelTitle.Width(m.width - 4)
	titleLine := titleStyle.Render("⚔ 先攻顺序")

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		panel.Render(content),
	)
}

func (m *Model) Width() int {
	return m.width
}

func (m *Model) SetWidth(width int) {
	m.width = width
}
