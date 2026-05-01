package rest

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type restState uint8

const (
	stateSelect restState = iota
	stateConfirm
	stateResult
)

type restType uint8

const (
	restNone restType = iota
	restShort
	restLong
)

type Model struct {
	adapter     *engine.Adapter
	gameCtx     *engine.GameContext
	width       int
	height      int
	styles      theme.Styles
	icons       theme.Icons
	state       restState
	selected    restType
	confirming  restType
	resultMsg   string
	hitDice     int
	maxHitDice  int
	currentHP   int
	maxHP       int
	spellSlots  string
}

func New(adapter *engine.Adapter, gameCtx *engine.GameContext, width, height int) *Model {
	m := &Model{
		adapter:    adapter,
		gameCtx:    gameCtx,
		width:      width,
		height:     height,
		styles:     theme.DefaultStyles(),
		icons:      theme.DefaultIcons(),
		hitDice:    5,
		maxHitDice: 8,
		currentHP:  32,
		maxHP:      60,
		spellSlots: "3/4 / 2/3 / 1/1",
	}
	return m
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch m.state {
		case stateSelect:
			return m.handleSelectKey(key)
		case stateConfirm:
			return m.handleConfirmKey(key)
		case stateResult:
			return m.handleResultKey(key)
		}
	}

	return m, nil
}

func (m *Model) handleSelectKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "s":
		m.confirming = restShort
		m.state = stateConfirm
		return m, nil
	case "l":
		m.confirming = restLong
		m.state = stateConfirm
		return m, nil
	case "c", "b", "esc":
		return m, func() tea.Msg {
			return state.SwitchToMsg{State: state.Exploration}
		}
	}

	return m, nil
}

func (m *Model) handleConfirmKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "y":
		m.performRest()
		return m, nil
	case "n", "esc":
		m.state = stateSelect
		m.confirming = restNone
		return m, nil
	}

	return m, nil
}

func (m *Model) handleResultKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "enter", "esc", "b":
		m.state = stateSelect
		m.resultMsg = ""
		return m, func() tea.Msg {
			return state.SwitchToMsg{State: state.Exploration}
		}
	}

	return m, nil
}

func (m *Model) performRest() {
	switch m.confirming {
	case restShort:
		if m.hitDice > 0 {
			recovery := 8
			m.hitDice--
			m.currentHP += recovery
			if m.currentHP > m.maxHP {
				m.currentHP = m.maxHP
			}
			m.resultMsg = fmt.Sprintf("短休完成。使用了1个生命骰。恢复了 %d 生命值。生命: %d/%d", recovery, m.currentHP, m.maxHP)
		} else {
			m.resultMsg = "没有剩余生命骰。你无法从短休中获益。"
		}
	case restLong:
		m.currentHP = m.maxHP
		m.hitDice = m.maxHitDice / 2
		if m.hitDice < 1 {
			m.hitDice = 1
		}
		m.spellSlots = "4/4 / 3/3 / 2/2"
		m.resultMsg = fmt.Sprintf("长休完成。生命值完全恢复: %d/%d。生命骰恢复: %d。法术位已恢复。", m.currentHP, m.maxHP, m.hitDice)
	}
	m.state = stateResult
	m.confirming = restNone
}

func (m *Model) View() string {
	s := m.styles
	icons := m.icons

	titleStyle := lipgloss.NewStyle().
		Foreground(theme.ColorGold).
		Bold(true).
		Align(lipgloss.Center).
		Width(m.width)

	titleView := titleStyle.Render(fmt.Sprintf("%s 休息 %s", icons.Heart, icons.Heart))

	separator := s.Dim.Render(strings.Repeat("-", m.width))

	var content string
	switch m.state {
	case stateSelect:
		content = m.renderSelect()
	case stateConfirm:
		content = m.renderConfirm()
	case stateResult:
		content = m.renderResult()
	}

	footer := s.Dim.Render(fmt.Sprintf("  %s [S] 短休  [L] 长休  [C] 取消", icons.Info))

	return lipgloss.JoinVertical(lipgloss.Left,
		titleView,
		separator,
		content,
		separator,
		footer,
	)
}

func (m *Model) renderSelect() string {
	s := m.styles
	icons := m.icons

	var lines []string

	lines = append(lines, s.Highlight.Render("队伍状态:"))
	lines = append(lines, s.Body.Render(fmt.Sprintf("  %s 生命: %d / %d", icons.Heart, m.currentHP, m.maxHP)))
	lines = append(lines, s.Body.Render(fmt.Sprintf("  %s 生命骰: %d / %d", icons.Skull, m.hitDice, m.maxHitDice)))
	lines = append(lines, s.Body.Render(fmt.Sprintf("  %s 法术位: %s", icons.Scroll, m.spellSlots)))
	lines = append(lines, "")

	lines = append(lines, s.Highlight.Render("选择休息类型:"))
	lines = append(lines, "")

	lines = append(lines, s.MenuItemSelected.Render("  [S] 短休"))
	lines = append(lines, s.Dim.Render("      消耗生命骰恢复生命值。约1小时。"))
	lines = append(lines, "")

	lines = append(lines, s.MenuItemSelected.Render("  [L] 长休"))
	lines = append(lines, s.Dim.Render("      完全恢复生命值，恢复法术位。8小时。"))
	lines = append(lines, "")

	lines = append(lines, s.MenuItem.Render("  [C] 取消"))
	lines = append(lines, s.Dim.Render("      返回探索。"))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.Width(m.width - 2)
	return panel.Render(content)
}

func (m *Model) renderConfirm() string {
	s := m.styles
	icons := m.icons

	var lines []string

	switch m.confirming {
	case restShort:
		lines = append(lines, s.Warning.Render(fmt.Sprintf("%s 确认短休", icons.Warning)))
		lines = append(lines, "")
		lines = append(lines, s.Body.Render("消耗1个生命骰恢复生命值？"))
		lines = append(lines, s.Dim.Render(fmt.Sprintf("可用生命骰: %d", m.hitDice)))
		lines = append(lines, s.Dim.Render(fmt.Sprintf("当前生命: %d / %d", m.currentHP, m.maxHP)))
	case restLong:
		lines = append(lines, s.Warning.Render(fmt.Sprintf("%s 确认长休", icons.Warning)))
		lines = append(lines, "")
		lines = append(lines, s.Body.Render("休息8小时？"))
		lines = append(lines, s.Dim.Render("完全恢复生命值"))
		lines = append(lines, s.Dim.Render("法术位已恢复"))
		lines = append(lines, s.Dim.Render("生命骰部分恢复"))
	}

	lines = append(lines, "")
	lines = append(lines, s.Highlight.Render("[Y] 确认  [N] 取消"))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.Width(m.width - 2)
	return panel.Render(content)
}

func (m *Model) renderResult() string {
	s := m.styles
	icons := m.icons

	var lines []string

	lines = append(lines, s.Success.Render(fmt.Sprintf("%s 休息完成", icons.Check)))
	lines = append(lines, "")
	lines = append(lines, s.Body.Render(m.resultMsg))
	lines = append(lines, "")
	lines = append(lines, s.Highlight.Render("更新后的状态:"))
	lines = append(lines, s.Body.Render(fmt.Sprintf("  %s 生命: %d / %d", icons.Heart, m.currentHP, m.maxHP)))
	lines = append(lines, s.Body.Render(fmt.Sprintf("  %s 生命骰: %d / %d", icons.Skull, m.hitDice, m.maxHitDice)))
	lines = append(lines, s.Body.Render(fmt.Sprintf("  %s 法术位: %s", icons.Scroll, m.spellSlots)))
	lines = append(lines, "")
	lines = append(lines, s.Dim.Render("[Enter] 继续"))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.Width(m.width - 2)
	return panel.Render(content)
}
