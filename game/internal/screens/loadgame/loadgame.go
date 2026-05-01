package loadgame

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/save"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Model struct {
	saveMgr    *save.Manager
	slots      []save.SaveSlot
	cursor     int
	width      int
	height     int
	styles     theme.Styles
	icons      theme.Icons
	confirmDel bool
}

func New(saveMgr *save.Manager, width, height int) *Model {
	m := &Model{
		saveMgr: saveMgr,
		width:   width,
		height:  height,
		styles:  theme.DefaultStyles(),
		icons:   theme.DefaultIcons(),
	}
	m.refreshSlots()
	return m
}

func (m *Model) refreshSlots() {
	slots, err := m.saveMgr.ListSlots()
	if err != nil {
		m.slots = nil
		return
	}
	m.slots = slots
	if m.cursor >= len(m.slots) {
		m.cursor = max(len(m.slots)-1, 0)
	}
}

func (m *Model) Init() tea.Cmd {
	m.refreshSlots()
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

		if m.confirmDel {
			return m.handleDeleteConfirm(key)
		}

		switch key {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down", "j":
			if m.cursor < len(m.slots)-1 {
				m.cursor++
			}
			return m, nil
		case "enter":
			if len(m.slots) > 0 {
				slot := m.slots[m.cursor]
				return m, func() tea.Msg {
					return state.LoadGameMsg{SlotID: slot.ID}
				}
			}
			return m, nil
		case "d":
			if len(m.slots) > 0 {
				m.confirmDel = true
			}
			return m, nil
		case "b", "esc":
			return m, func() tea.Msg {
				return state.SwitchToMsg{State: state.Title}
			}
		}
	}

	return m, nil
}

func (m *Model) handleDeleteConfirm(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "y":
		slot := m.slots[m.cursor]
		m.saveMgr.Delete(slot.ID)
		m.confirmDel = false
		m.refreshSlots()
		return m, nil
	case "n", "esc":
		m.confirmDel = false
		return m, nil
	}
	return m, nil
}

func (m *Model) View() string {
	s := m.styles
	icons := m.icons

	titleStyle := lipgloss.NewStyle().
		Foreground(theme.ColorGold).
		Bold(true).
		Align(lipgloss.Center).
		Width(m.width)

	titleView := titleStyle.Render(fmt.Sprintf("%s 加载游戏 %s", icons.Scroll, icons.Scroll))

	separator := s.Dim.Render(strings.Repeat("-", m.width))

	var content string
	if len(m.slots) == 0 {
		content = s.Dim.Render("  未找到存档。按 [B] 返回。")
	} else {
		var lines []string
		for i, slot := range m.slots {
			var line string
			timeStr := slot.Timestamp.Format("2006-01-02 15:04")
			playTime := formatDuration(slot.PlayTime)
			info := fmt.Sprintf("%-20s  %s  游玩: %s", slot.Name, timeStr, playTime)

			if i == m.cursor {
				line = s.MenuItemSelected.Render(fmt.Sprintf("> %s", info))
			} else {
				line = s.MenuItem.Render(fmt.Sprintf("  %s", info))
			}
			lines = append(lines, line)
		}
		content = strings.Join(lines, "\n")
	}

	footer := s.Dim.Render(fmt.Sprintf("  %s [Enter] 加载  [D] 删除  [B] 返回", icons.Info))

	if m.confirmDel {
		confirmStyle := lipgloss.NewStyle().
			Foreground(theme.ColorDanger).
			Bold(true).
			Align(lipgloss.Center).
			Width(m.width)
		confirm := confirmStyle.Render(fmt.Sprintf("%s 删除此存档？[Y] 是  [N] 否", icons.Warning))
		return lipgloss.JoinVertical(lipgloss.Left,
			titleView,
			separator,
			content,
			separator,
			confirm,
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		titleView,
		separator,
		content,
		separator,
		footer,
	)
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "< 1m"
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh%dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}
