package title

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/components/menulist"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

const banner = `
 ____  ____  ____   __   _  _ 
(  _ \(_  _)(  _ \ /  \ ( \/ )
 ) __/  )(   )   /(  O ) )  / 
(__)   (__) (__\_) \__/ (__)  
`

const subtitle = "第五版 - 终端冒险"

type Model struct {
	menu   *menulist.Model
	width  int
	height int
	styles theme.Styles
	icons  theme.Icons
}

func New(width, height int) *Model {
	m := &Model{
		width:  width,
		height: height,
		styles: theme.DefaultStyles(),
		icons:  theme.DefaultIcons(),
	}
	m.menu = menulist.New("主菜单", max(width-4, 20))
	m.menu.SetItems([]menulist.Item{
		{ID: "new", Label: "新游戏", Description: "开始新的冒险"},
		{ID: "load", Label: "加载游戏", Description: "继续已保存的冒险"},
		{ID: "quit", Label: "退出", Description: "退出游戏"},
	})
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
		m.menu = menulist.New("主菜单", max(m.width-4, 20))
		m.menu.SetItems([]menulist.Item{
			{ID: "new", Label: "新游戏", Description: "开始新的冒险"},
			{ID: "load", Label: "加载游戏", Description: "继续已保存的冒险"},
			{ID: "quit", Label: "退出", Description: "退出游戏"},
		})
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "up", "k":
			m.menu.MoveUp()
			return m, nil
		case "down", "j":
			m.menu.MoveDown()
			return m, nil
		case "enter":
			return m, m.selectItem()
		case "n":
			return m, func() tea.Msg {
				return state.SwitchToMsg{State: state.CharCreate}
			}
		case "l":
			return m, func() tea.Msg {
				return state.SwitchToMsg{State: state.LoadGame}
			}
		case "q":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m *Model) selectItem() tea.Cmd {
	sel := m.menu.Selected()
	switch sel.ID {
	case "new":
		return func() tea.Msg {
			return state.SwitchToMsg{State: state.CharCreate}
		}
	case "load":
		return func() tea.Msg {
			return state.SwitchToMsg{State: state.LoadGame}
		}
	case "quit":
		return tea.Quit
	}
	return nil
}

func (m *Model) View() string {
	s := m.styles
	icons := m.icons

	bannerStyle := lipgloss.NewStyle().
		Foreground(theme.ColorGold).
		Bold(true).
		Align(lipgloss.Center).
		Width(m.width)

	subtitleStyle := lipgloss.NewStyle().
		Foreground(theme.ColorTextDim).
		Italic(true).
		Align(lipgloss.Center).
		Width(m.width)

	bannerView := bannerStyle.Render(strings.Trim(banner, "\n"))
	subtitleView := subtitleStyle.Render(subtitle)

	separator := s.Dim.Render(strings.Repeat("-", m.width))

	menuView := m.menu.Render()

	footer := s.Dim.Render(fmt.Sprintf("  %s 使用方向键导航，Enter 选择", icons.Info))

	content := lipgloss.JoinVertical(lipgloss.Center,
		bannerView,
		subtitleView,
		"",
		separator,
		menuView,
		separator,
		footer,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}
