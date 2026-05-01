package hplist

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Combatant struct {
	Name      string
	CurrentHP int
	MaxHP     int
	IsCurrent bool
	IsEnemy   bool
}

type Model struct {
	combatants []Combatant
	width      int
}

func New(width int) *Model {
	return &Model{width: width}
}

func (m *Model) SetCombatants(combatants []Combatant) {
	m.combatants = combatants
}

func (m *Model) Render() string {
	if len(m.combatants) == 0 {
		return ""
	}

	s := theme.DefaultStyles()
	icons := theme.DefaultIcons()

	barWidth := 10
	var parts []string

	for _, c := range m.combatants {
		var icon string
		if c.IsEnemy {
			icon = icons.Enemy
		} else {
			icon = icons.Player
		}

		ratio := float64(c.CurrentHP) / float64(c.MaxHP)
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		filled := int(ratio * float64(barWidth))
		if filled < 0 {
			filled = 0
		}
		if filled > barWidth {
			filled = barWidth
		}

		bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

		var barStyle lipgloss.Style
		if ratio > 0.5 {
			barStyle = s.Success
		} else if ratio > 0.25 {
			barStyle = s.Warning
		} else {
			barStyle = s.Danger
		}

		hpText := fmt.Sprintf("%d/%d", c.CurrentHP, c.MaxHP)
		nameStyle := s.Body
		if c.IsCurrent {
			nameStyle = s.Highlight
		}

		part := fmt.Sprintf("%s %s %s %s",
			icon,
			nameStyle.Render(c.Name),
			barStyle.Render(bar),
			s.Dim.Render(hpText),
		)
		parts = append(parts, part)
	}

	sep := s.Dim.Render("  ")
	content := strings.Join(parts, sep)

	panel := s.Panel.Width(m.width - 2)
	return panel.Render(content)
}
