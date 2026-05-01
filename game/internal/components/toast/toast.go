package toast

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Type int

const (
	ToastInfo Type = iota
	ToastSuccess
	ToastWarning
	ToastError
)

type toast struct {
	message   string
	toastType Type
	duration  int
	timer     int
}

type Model struct {
	toasts []toast
	width  int
}

func New(width int) *Model {
	return &Model{width: width}
}

func (m *Model) Show(message string, toastType Type, duration int) {
	// 检查是否已经存在相同的toast
	for i, t := range m.toasts {
		if t.message == message && t.toastType == toastType {
			// 重置定时器
			m.toasts[i].duration = duration
			m.toasts[i].timer = duration
			return
		}
	}
	// 添加新的toast
	m.toasts = append(m.toasts, toast{
		message:   message,
		toastType: toastType,
		duration:  duration,
		timer:     duration,
	})
}

type TickMsg struct{}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg.(type) {
	case TickMsg:
		var remaining []toast
		for _, t := range m.toasts {
			t.timer--
			if t.timer > 0 {
				remaining = append(remaining, t)
			}
		}
		m.toasts = remaining
		if len(m.toasts) > 0 {
			return tea.Cmd(func() tea.Msg {
				return TickMsg{}
			})
		}
	default:
		// 如果有待处理的toast，启动tick循环
		if len(m.toasts) > 0 {
			return tea.Cmd(func() tea.Msg {
				return TickMsg{}
			})
		}
	}
	return nil
}

func (m *Model) Render() string {
	if len(m.toasts) == 0 {
		return ""
	}

	s := theme.DefaultStyles()
	icons := theme.DefaultIcons()

	var lines []string
	for _, t := range m.toasts {
		var icon string
		var style lipgloss.Style
		switch t.toastType {
		case ToastSuccess:
			icon = icons.Check
			style = s.Success
		case ToastWarning:
			icon = icons.Warning
			style = s.Warning
		case ToastError:
			icon = icons.Cross
			style = s.Danger
		default:
			icon = icons.Info
			style = s.Body
		}

		toastStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.ColorSecondary).
			Padding(0, 1).
			Width(m.width - 2)

		line := fmt.Sprintf("%s %s", icon, t.message)
		lines = append(lines, toastStyle.Render(style.Render(line)))
	}

	return lipgloss.JoinVertical(lipgloss.Right, lines...)
}

func (m *Model) ActiveCount() int {
	return len(m.toasts)
}
