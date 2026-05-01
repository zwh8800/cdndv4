package questlog

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/components/menulist"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type tab uint8

const (
	tabActive tab = iota
	tabCompleted
	tabFailed
)

type Objective struct {
	Text      string
	Completed bool
}

type Quest struct {
	ID          string
	Name        string
	Description string
	Objectives  []Objective
	Rewards     string
	Status      tab
}

type Model struct {
	gameCtx    *engine.GameContext
	width      int
	height     int
	styles     theme.Styles
	icons      theme.Icons
	activeTab  tab
	menu       *menulist.Model
	quests     []Quest
	selectedID string
}

func New(gameCtx *engine.GameContext, width, height int) *Model {
	m := &Model{
		gameCtx: gameCtx,
		width:   width,
		height:  height,
		styles:  theme.DefaultStyles(),
		icons:   theme.DefaultIcons(),
	}
	m.menu = menulist.New("任务", max(width/2-4, 20))
	m.setupMockQuests()
	m.refreshMenu()
	return m
}

func (m *Model) setupMockQuests() {
	m.quests = []Quest{
		{
			ID:          "q1",
			Name:        "失落的矿井",
			Description: "调查范达林附近的废弃矿井。奇怪的声音从深处传来。",
			Objectives: []Objective{
				{Text: "前往范达林", Completed: true},
				{Text: "与镇上长老交谈", Completed: true},
				{Text: "进入矿井", Completed: false},
				{Text: "击败里面的生物", Completed: false},
			},
			Rewards: "500 经验值, +1 武器, 200 金币",
			Status:  tabActive,
		},
		{
			ID:          "q2",
			Name:        "失踪的朋友",
			Description: "你的老朋友冈德伦·洛克希克在前往范达林的路上失踪了。",
			Objectives: []Objective{
				{Text: "搜索三猪Trail", Completed: true},
				{Text: "寻找关于冈德伦的线索", Completed: false},
			},
			Rewards: "300 经验值, 盟友: 冈德伦",
			Status:  tabActive,
		},
		{
			ID:          "q3",
			Name:        "地精麻烦",
			Description: "地精一直在袭击商队。",
			Objectives: []Objective{
				{Text: "追踪地精到它们的巢穴", Completed: true},
				{Text: "击败地精头目", Completed: true},
				{Text: "返回商人处", Completed: true},
			},
			Rewards: "200 经验值, 50 金币",
			Status:  tabCompleted,
		},
		{
			ID:          "q4",
			Name:        "被诅咒的护身符",
			Description: "在废墟中发现了一个黑暗的护身符。必须在其力量增长之前摧毁它。",
			Objectives: []Objective{
				{Text: "研究护身符的起源", Completed: true},
				{Text: "找到摧毁它的方法", Completed: false},
			},
			Rewards: "1000 经验值",
			Status:  tabFailed,
		},
	}
}

func (m *Model) filteredQuests() []Quest {
	var result []Quest
	for _, q := range m.quests {
		if q.Status == m.activeTab {
			result = append(result, q)
		}
	}
	return result
}

func (m *Model) refreshMenu() {
	filtered := m.filteredQuests()
	items := make([]menulist.Item, len(filtered))
	for i, q := range filtered {
		items[i] = menulist.Item{
			ID:    q.ID,
			Label: q.Name,
		}
	}
	m.menu.SetItems(items)
	if len(filtered) > 0 {
		m.selectedID = filtered[m.menu.Cursor()].ID
	} else {
		m.selectedID = ""
	}
}

func (m *Model) selectedQuest() *Quest {
	for i := range m.quests {
		if m.quests[i].ID == m.selectedID {
			return &m.quests[i]
		}
	}
	return nil
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.menu = menulist.New("任务", max(m.width/2-4, 20))
		m.refreshMenu()
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "tab":
			m.activeTab = (m.activeTab + 1) % 3
			m.refreshMenu()
			return m, nil
		case "1":
			m.activeTab = tabActive
			m.refreshMenu()
			return m, nil
		case "2":
			m.activeTab = tabCompleted
			m.refreshMenu()
			return m, nil
		case "3":
			m.activeTab = tabFailed
			m.refreshMenu()
			return m, nil
		case "up", "k":
			m.menu.MoveUp()
			filtered := m.filteredQuests()
			if m.menu.Cursor() < len(filtered) {
				m.selectedID = filtered[m.menu.Cursor()].ID
			}
			return m, nil
		case "down", "j":
			m.menu.MoveDown()
			filtered := m.filteredQuests()
			if m.menu.Cursor() < len(filtered) {
				m.selectedID = filtered[m.menu.Cursor()].ID
			}
			return m, nil
		case "b", "esc":
			return m, func() tea.Msg {
				return state.SwitchToMsg{State: state.Exploration}
			}
		}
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

	titleView := titleStyle.Render(fmt.Sprintf("%s 任务日志 %s", icons.Scroll, icons.Scroll))

	tabLine := m.renderTabs()

	separator := s.Dim.Render(strings.Repeat("-", m.width))

	leftPanel := m.menu.Render()

	rightPanel := m.renderDetails()

	mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
		leftPanel,
		"  ",
		rightPanel,
	)

	footer := s.Dim.Render(fmt.Sprintf("  %s [1/2/3] 切换标签  [B] 返回", icons.Info))

	return lipgloss.JoinVertical(lipgloss.Left,
		titleView,
		tabLine,
		separator,
		mainContent,
		separator,
		footer,
	)
}

func (m *Model) renderTabs() string {
	s := m.styles

	tabNames := []string{"进行中", "已完成", "已失败"}
	var parts []string
	for i, name := range tabNames {
		num := fmt.Sprintf("[%d]", i+1)
		if tab(i) == m.activeTab {
			parts = append(parts, s.Highlight.Render(fmt.Sprintf(" %s %s ", num, name)))
		} else {
			parts = append(parts, s.Dim.Render(fmt.Sprintf(" %s %s ", num, name)))
		}
	}
	return strings.Join(parts, " | ")
}

func (m *Model) renderDetails() string {
	s := m.styles
	icons := m.icons

	detailWidth := m.width/2 - 4
	if detailWidth < 30 {
		detailWidth = 30
	}

	q := m.selectedQuest()
	if q == nil {
		panel := s.Panel.Width(detailWidth).Height(m.height - 6)
		return panel.Render(s.Dim.Render("此类别中没有任务。"))
	}

	var lines []string

	nameStyle := s.PanelTitle.Width(detailWidth - 4)
	lines = append(lines, nameStyle.Render(q.Name))

	lines = append(lines, "")
	lines = append(lines, s.Body.Render(q.Description))
	lines = append(lines, "")

	lines = append(lines, s.Highlight.Render("目标:"))
	for _, obj := range q.Objectives {
		mark := icons.Cross
		objStyle := s.Dim
		if obj.Completed {
			mark = icons.Check
			objStyle = s.Success
		}
		lines = append(lines, objStyle.Render(fmt.Sprintf("  %s %s", mark, obj.Text)))
	}

	lines = append(lines, "")
	lines = append(lines, s.Highlight.Render("奖励:"))
	lines = append(lines, s.Warning.Render(fmt.Sprintf("  %s %s", icons.Gold, q.Rewards)))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.
		Width(detailWidth).
		Height(m.height - 6)

	return panel.Render(content)
}
