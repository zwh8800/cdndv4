package dialog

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

type dialogState uint8

const (
	stateDialog dialogState = iota
	stateSkillCheck
)

type SkillCheckType uint8

const (
	SkillPersuasion SkillCheckType = iota
	SkillIntimidation
	SkillDeception
)

type Response struct {
	ID          string
	Text        string
	SkillCheck  *SkillCheck
}

type SkillCheck struct {
	Type SkillCheckType
	DC   int
	Text string
}

type DialogLine struct {
	Speaker string
	Text    string
}

type Model struct {
	gameCtx       *engine.GameContext
	width         int
	height        int
	styles        theme.Styles
	icons         theme.Icons
	state         dialogState
	npcName       string
	dialogHistory []DialogLine
	menu          *menulist.Model
	responses     []Response
	pendingCheck  *SkillCheck
	checkResult   string
}

func New(gameCtx *engine.GameContext, width, height int) *Model {
	m := &Model{
		gameCtx: gameCtx,
		width:   width,
		height:  height,
		styles:  theme.DefaultStyles(),
		icons:   theme.DefaultIcons(),
	}
	m.setupMockDialog()
	return m
}

func (m *Model) setupMockDialog() {
	m.npcName = "希尔达·霍尔温特"
	m.dialogHistory = []DialogLine{
		{Speaker: m.npcName, Text: "你好，旅行者。我需要勇敢的人来完成一项危险的任务。"},
		{Speaker: m.npcName, Text: "我的朋友冈德伦在路上失踪了。你愿意帮忙吗？"},
	}
	m.responses = []Response{
		{
			ID:   "accept",
			Text: "当然。告诉我更多关于冈德伦的事。",
		},
		{
			ID:   "persuade",
			Text: "对我们有什么好处？也许有奖励？",
			SkillCheck: &SkillCheck{
				Type: SkillPersuasion,
				DC:   13,
				Text: "说服希尔达提供奖励",
			},
		},
		{
			ID:   "intimidate",
			Text: "我们不白干活。开个价或者找别人吧。",
			SkillCheck: &SkillCheck{
				Type: SkillIntimidation,
				DC:   15,
				Text: "威吓希尔达预付报酬",
			},
		},
		{
			ID:   "deceive",
			Text: "我们听说了地精赏金的传闻。这可能有利可图。",
			SkillCheck: &SkillCheck{
				Type: SkillDeception,
				DC:   14,
				Text: "欺骗希尔达关于地精赏金的传闻",
			},
		},
		{
			ID:   "refuse",
			Text: "抱歉，我们有自己的问题要处理。",
		},
	}
	m.refreshMenu()
}

func (m *Model) refreshMenu() {
	items := make([]menulist.Item, len(m.responses))
	for i, r := range m.responses {
		num := fmt.Sprintf("[%d]", i+1)
		label := fmt.Sprintf("%s %s", num, r.Text)
		desc := ""
		if r.SkillCheck != nil {
			desc = fmt.Sprintf("(%s DC %d)", skillName(r.SkillCheck.Type), r.SkillCheck.DC)
		}
		items[i] = menulist.Item{
			ID:          r.ID,
			Label:       label,
			Description: desc,
		}
	}
	m.menu = menulist.New("你的回应", max(m.width-4, 20))
	m.menu.SetItems(items)
}

func skillName(t SkillCheckType) string {
	switch t {
	case SkillPersuasion:
		return "说服"
	case SkillIntimidation:
		return "威吓"
	case SkillDeception:
		return "欺骗"
	}
	return "未知"
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.refreshMenu()
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch m.state {
		case stateDialog:
			return m.handleDialogKey(key)
		case stateSkillCheck:
			return m.handleSkillCheckKey(key)
		}
	}

	return m, nil
}

func (m *Model) handleDialogKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "up", "k":
		m.menu.MoveUp()
		return m, nil
	case "down", "j":
		m.menu.MoveDown()
		return m, nil
	case "enter":
		sel := m.menu.Selected()
		for _, r := range m.responses {
			if r.ID == sel.ID {
				m.dialogHistory = append(m.dialogHistory, DialogLine{
					Speaker: "你",
					Text:    r.Text,
				})
				if r.SkillCheck != nil {
					m.state = stateSkillCheck
					m.pendingCheck = r.SkillCheck
					m.checkResult = ""
				} else {
					m.handleResponse(r.ID)
				}
				return m, nil
			}
		}
		return m, nil
	case "1", "2", "3", "4", "5":
		idx := int(key[0]-'0') - 1
		if idx >= 0 && idx < len(m.responses) {
			r := m.responses[idx]
			m.dialogHistory = append(m.dialogHistory, DialogLine{
				Speaker: "你",
				Text:    r.Text,
			})
			if r.SkillCheck != nil {
				m.state = stateSkillCheck
				m.pendingCheck = r.SkillCheck
				m.checkResult = ""
			} else {
				m.handleResponse(r.ID)
			}
		}
		return m, nil
	case "b", "esc":
		return m, func() tea.Msg {
			return state.SwitchToMsg{State: state.Exploration}
		}
	}

	return m, nil
}

func (m *Model) handleSkillCheckKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "enter":
		m.checkResult = "成功"
		m.dialogHistory = append(m.dialogHistory, DialogLine{
			Speaker: "系统",
			Text:    fmt.Sprintf("%s 检定: %s！", skillName(m.pendingCheck.Type), m.checkResult),
		})
		m.handleResponse("skill_success")
		m.state = stateDialog
		m.pendingCheck = nil
		return m, nil
	case "esc":
		m.checkResult = "已取消"
		m.dialogHistory = append(m.dialogHistory, DialogLine{
			Speaker: "系统",
			Text:    "技能检定已取消。",
		})
		m.state = stateDialog
		m.pendingCheck = nil
		return m, nil
	}

	return m, nil
}

func (m *Model) handleResponse(id string) {
	switch id {
	case "accept":
		m.dialogHistory = append(m.dialogHistory, DialogLine{
			Speaker: m.npcName,
			Text:    "谢谢！冈德伦最后被看到在三猪小径向东行进。小心。",
		})
	case "skill_success":
		m.dialogHistory = append(m.dialogHistory, DialogLine{
			Speaker: m.npcName,
			Text:    "很好。我可以提供50金币作为完成报酬。成交吗？",
		})
	case "refuse":
		m.dialogHistory = append(m.dialogHistory, DialogLine{
			Speaker: m.npcName,
			Text:    "我理解。如果你改变主意，可以在石山旅馆找到我。",
		})
	}
}

func (m *Model) View() string {
	s := m.styles
	icons := m.icons

	titleStyle := lipgloss.NewStyle().
		Foreground(theme.ColorGold).
		Bold(true).
		Align(lipgloss.Center).
		Width(m.width)

	titleView := titleStyle.Render(fmt.Sprintf("%s 与 %s 对话 %s", icons.NPC, m.npcName, icons.NPC))

	separator := s.Dim.Render(strings.Repeat("-", m.width))

	dialogView := m.renderDialog()

	var bottom string
	if m.state == stateSkillCheck {
		bottom = m.renderSkillCheck()
	} else {
		bottom = m.menu.Render()
	}

	footer := s.Dim.Render(fmt.Sprintf("  %s [1-%d] 快速选择  [B] 返回", icons.Info, len(m.responses)))

	return lipgloss.JoinVertical(lipgloss.Left,
		titleView,
		separator,
		dialogView,
		separator,
		bottom,
		separator,
		footer,
	)
}

func (m *Model) renderDialog() string {
	s := m.styles

	dialogHeight := m.height / 2
	if dialogHeight < 5 {
		dialogHeight = 5
	}

	start := len(m.dialogHistory) - dialogHeight
	if start < 0 {
		start = 0
	}
	visible := m.dialogHistory[start:]

	var lines []string
	for _, line := range visible {
		var styled string
		if line.Speaker == "你" {
			styled = s.Highlight.Render(fmt.Sprintf("%s: ", line.Speaker)) + s.Body.Render(line.Text)
		} else if line.Speaker == "系统" {
			styled = s.Warning.Render(fmt.Sprintf("[%s]", line.Text))
		} else {
			styled = s.Success.Render(fmt.Sprintf("%s: ", line.Speaker)) + s.Body.Render(line.Text)
		}
		lines = append(lines, styled)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.
		Width(m.width - 2).
		Height(dialogHeight)

	return panel.Render(content)
}

func (m *Model) renderSkillCheck() string {
	s := m.styles
	icons := m.icons

	check := m.pendingCheck
	if check == nil {
		return ""
	}

	var lines []string
	lines = append(lines, s.Highlight.Render(fmt.Sprintf("%s 技能检定: %s", icons.Warning, skillName(check.Type))))
	lines = append(lines, s.Body.Render(check.Text))
	lines = append(lines, s.Dim.Render(fmt.Sprintf("难度: DC %d", check.DC)))
	lines = append(lines, "")
	lines = append(lines, s.Dim.Render("[Enter] 掷骰  [Esc] 取消"))

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	panel := s.Panel.Width(m.width - 2)
	return panel.Render(content)
}
