package charcreate

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

func (m *Model) renderRaceStep() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	subtitle := m.styles.Subtitle.Render("第1步（共5步）: 选择种族")

	var lines []string
	for i, race := range m.races {
		prefix := "  "
		style := m.styles.MenuItem
		if i == m.selectedRace {
			prefix = "> "
			style = m.styles.MenuItemSelected
		}
		lines = append(lines, style.Render(fmt.Sprintf("%s%s", prefix, race.Name)))
		if i == m.selectedRace && race.Description != "" {
			desc := m.styles.Dim.Render(fmt.Sprintf("    %s", race.Description))
			lines = append(lines, desc)
			if race.Speed > 0 {
				speed := m.styles.Dim.Render(fmt.Sprintf("    速度: %d 英尺", race.Speed))
				lines = append(lines, speed)
			}
		}
	}

	if len(m.races) == 0 {
		lines = append(lines, m.styles.Dim.Render("  没有可用种族"))
	}

	content := strings.Join(lines, "\n")
	panel := m.styles.Panel.Width(m.width - 2).Render(content)

	help := m.styles.Dim.Render("  [up/down] 导航  [enter] 选择  [esc] 返回")

	return fmt.Sprintf("%s\n%s\n\n%s\n%s", title, subtitle, panel, help)
}

func (m *Model) renderClassStep() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	subtitle := m.styles.Subtitle.Render("第2步（共5步）: 选择职业")

	var lines []string
	for i, class := range m.classes {
		prefix := "  "
		style := m.styles.MenuItem
		if i == m.selectedClass {
			prefix = "> "
			style = m.styles.MenuItemSelected
		}
		lines = append(lines, style.Render(fmt.Sprintf("%s%s", prefix, class.Name)))
		if i == m.selectedClass {
			detail := m.styles.Dim.Render(fmt.Sprintf("    生命骰: d%d | 主属性: %s", class.HitDie, strings.Join(class.PrimaryAbilities, ", ")))
			lines = append(lines, detail)
			if class.Description != "" {
				desc := m.styles.Dim.Render(fmt.Sprintf("    %s", class.Description))
				lines = append(lines, desc)
			}
		}
	}

	if len(m.classes) == 0 {
		lines = append(lines, m.styles.Dim.Render("  没有可用职业"))
	}

	content := strings.Join(lines, "\n")
	panel := m.styles.Panel.Width(m.width - 2).Render(content)

	help := m.styles.Dim.Render("  [up/down] 导航  [enter] 选择  [esc] 返回")

	return fmt.Sprintf("%s\n%s\n\n%s\n%s", title, subtitle, panel, help)
}

func (m *Model) renderAbilitiesStep() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	subtitle := m.styles.Subtitle.Render("第3步（共5步）: 属性值（点数购买）")

	abilityNames := []string{"力量", "敏捷", "体质", "智力", "感知", "魅力"}
	abilityValues := []int{
		m.abilities.Strength,
		m.abilities.Dexterity,
		m.abilities.Constitution,
		m.abilities.Intelligence,
		m.abilities.Wisdom,
		m.abilities.Charisma,
	}

	var headerCols []string
	var valueCols []string
	var modCols []string
	for i, name := range abilityNames {
		colStyle := lipgloss.NewStyle().Width(8).Align(lipgloss.Center)
		if i == m.abilityCursor {
			colStyle = colStyle.Bold(true).Foreground(theme.ColorGold)
		}
		headerCols = append(headerCols, colStyle.Render(name))

		val := abilityValues[i]
		valStr := fmt.Sprintf("%d", val)
		valStyle := lipgloss.NewStyle().Width(8).Align(lipgloss.Center)
		if i == m.abilityCursor {
			valStyle = valStyle.Bold(true).Foreground(theme.ColorGold)
		}
		valueCols = append(valueCols, valStyle.Render(valStr))

		mod := abilityModifier(val)
		modStr := fmt.Sprintf("%+d", mod)
		modStyle := lipgloss.NewStyle().Width(8).Align(lipgloss.Center).Foreground(theme.ColorTextDim)
		if i == m.abilityCursor {
			modStyle = modStyle.Foreground(theme.ColorGold)
		}
		modCols = append(modCols, modStyle.Render(modStr))
	}

	headerRow := lipgloss.JoinHorizontal(lipgloss.Center, headerCols...)
	valueRow := lipgloss.JoinHorizontal(lipgloss.Center, valueCols...)
	modRow := lipgloss.JoinHorizontal(lipgloss.Center, modCols...)

	pointsLine := m.styles.Body.Render(fmt.Sprintf("  剩余点数: %d/27", m.abilityPoints))

	table := lipgloss.JoinVertical(lipgloss.Center,
		headerRow,
		valueRow,
		modRow,
		"",
		pointsLine,
	)

	panel := m.styles.Panel.Width(m.width - 2).Render(table)

	help := m.styles.Dim.Render("  [left/right] 选择属性  [up/down] 调整  [enter] 确认  [esc] 返回")

	return fmt.Sprintf("%s\n%s\n\n%s\n%s", title, subtitle, panel, help)
}

func (m *Model) renderBackgroundStep() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	subtitle := m.styles.Subtitle.Render("第4步（共5步）: 选择背景")

	var lines []string
	for i, bg := range m.backgrounds {
		prefix := "  "
		style := m.styles.MenuItem
		if i == m.selectedBackground {
			prefix = "> "
			style = m.styles.MenuItemSelected
		}
		lines = append(lines, style.Render(fmt.Sprintf("%s%s", prefix, bg.Name)))
		if i == m.selectedBackground {
			if bg.FeatureName != "" {
				feat := m.styles.Dim.Render(fmt.Sprintf("    特性: %s", bg.FeatureName))
				lines = append(lines, feat)
			}
			if bg.Description != "" {
				desc := m.styles.Dim.Render(fmt.Sprintf("    %s", bg.Description))
				lines = append(lines, desc)
			}
		}
	}

	if len(m.backgrounds) == 0 {
		lines = append(lines, m.styles.Dim.Render("  没有可用背景"))
	}

	content := strings.Join(lines, "\n")
	panel := m.styles.Panel.Width(m.width - 2).Render(content)

	help := m.styles.Dim.Render("  [up/down] 导航  [enter] 选择  [esc] 返回")

	return fmt.Sprintf("%s\n%s\n\n%s\n%s", title, subtitle, panel, help)
}

func (m *Model) renderNameStep() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	subtitle := m.styles.Subtitle.Render("第5步（共5步）: 为角色命名")

	summary := m.styles.Body.Render(fmt.Sprintf("  种族: %s  职业: %s",
		m.races[m.selectedRace].Name,
		m.classes[m.selectedClass].Name))

	inputLabel := m.styles.Body.Render("  姓名: ")
	cursor := "_"
	if len(m.name) > 0 {
		cursor = m.name + "_"
	}
	input := m.styles.Highlight.Render(cursor)

	inputLine := lipgloss.JoinHorizontal(lipgloss.Left, inputLabel, input)

	content := lipgloss.JoinVertical(lipgloss.Left,
		summary,
		"",
		inputLine,
	)

	panel := m.styles.Panel.Width(m.width - 2).Render(content)

	help := m.styles.Dim.Render("  [type] 输入姓名  [enter] 创建角色  [esc] 返回")

	return fmt.Sprintf("%s\n%s\n\n%s\n%s", title, subtitle, panel, help)
}
