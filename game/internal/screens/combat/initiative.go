package combat

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type CombatantInfo struct {
	ID         string
	Name       string
	CurrentHP  int
	MaxHP      int
	AC         int
	Initiative int
	IsPlayer   bool
	IsDefeated bool
	IsCurrent  bool
}

type InitiativeBar struct {
	combatants []CombatantInfo
	width      int
	styles     theme.Styles
	icons      theme.Icons
}

func NewInitiativeBar(width int, styles theme.Styles, icons theme.Icons) *InitiativeBar {
	return &InitiativeBar{
		width:  width,
		styles: styles,
		icons:  icons,
	}
}

func (ib *InitiativeBar) SetCombatants(combatants []CombatantInfo) {
	ib.combatants = combatants
}

func (ib *InitiativeBar) Render() string {
	if len(ib.combatants) == 0 {
		return ib.styles.Dim.Render("  No combatants")
	}

	var parts []string
	for _, c := range ib.combatants {
		part := ib.renderCombatant(c)
		parts = append(parts, part)
	}

	sep := ib.styles.Dim.Render(" | ")
	content := strings.Join(parts, sep)

	titleStyle := ib.styles.PanelTitle.Width(ib.width - 4)
	titleLine := titleStyle.Render(fmt.Sprintf(" Round %d - Initiative ", 1))

	panel := ib.styles.Panel.
		Width(ib.width - 2).
		MaxHeight(3)

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		panel.Render(content),
	)
}

func (ib *InitiativeBar) renderCombatant(c CombatantInfo) string {
	var icon string
	if c.IsPlayer {
		icon = ib.icons.Player
	} else {
		icon = ib.icons.Enemy
	}

	if c.IsDefeated {
		icon = ib.icons.Skull
		nameStyle := ib.styles.Dim
		return fmt.Sprintf("%s %s", icon, nameStyle.Render(c.Name))
	}

	hpBar := ib.renderHPBar(c.CurrentHP, c.MaxHP, 8)
	hpText := fmt.Sprintf("%d/%d", c.CurrentHP, c.MaxHP)

	nameStyle := ib.styles.Body
	if c.IsCurrent {
		nameStyle = ib.styles.Highlight
	}

	return fmt.Sprintf("%s %s %s %s",
		icon,
		nameStyle.Render(c.Name),
		hpBar,
		ib.styles.Dim.Render(hpText),
	)
}

func (ib *InitiativeBar) renderHPBar(current, max, width int) string {
	if max <= 0 {
		max = 1
	}
	ratio := float64(current) / float64(max)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio * float64(width))
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)

	var barStyle lipgloss.Style
	if ratio > 0.5 {
		barStyle = ib.styles.Success
	} else if ratio > 0.25 {
		barStyle = ib.styles.Warning
	} else {
		barStyle = ib.styles.Danger
	}

	return barStyle.Render(bar)
}
