package combat

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/components/actionbar"
	"github.com/zwh8800/cdndv4/game/internal/components/hplist"
	"github.com/zwh8800/cdndv4/game/internal/components/initiative"
	"github.com/zwh8800/cdndv4/game/internal/components/mapview"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type combatState uint8

const (
	stateSelectAction combatState = iota
	stateSelectTarget
	stateSelectMove
	stateAnimating
)

type CombatEndMsg struct {
	Victory bool
}

type Model struct {
	adapter    *engine.Adapter
	gameCtx    *engine.GameContext
	styles     theme.Styles
	icons      theme.Icons
	width      int
	height     int
	grid       *mapview.CombatGrid
	initiative *initiative.Model
	hplist     *hplist.Model
	actions    *actionbar.ActionMenu
	log        []string
	state      combatState
	cursorX    int
	cursorY    int
	round      int
	selectedAction string
}

func New(adapter *engine.Adapter, gameCtx *engine.GameContext, width, height int) *Model {
	grid := mapview.NewCombatGrid(20, 15)
	init := initiative.New(width)
	hp := hplist.New(width)
	actions := actionbar.NewActionMenu(width)

	m := &Model{
		adapter:    adapter,
		gameCtx:    gameCtx,
		styles:     theme.DefaultStyles(),
		icons:      theme.DefaultIcons(),
		width:      width,
		height:     height,
		grid:       grid,
		initiative: init,
		hplist:     hp,
		actions:    actions,
		state:      stateSelectAction,
		round:      1,
	}

	m.setupMockCombat()
	return m
}

func (m *Model) setupMockCombat() {
	m.grid.AddCombatant("pc1", "战士", 5, 7, true)
	m.grid.AddCombatant("pc2", "法师", 3, 7, true)
	m.grid.AddCombatant("enemy1", "地精 A", 14, 6, false)
	m.grid.AddCombatant("enemy2", "地精 B", 15, 8, false)
	m.grid.AddCombatant("enemy3", "地精 C", 13, 9, false)

	m.initiative.SetCombatants([]initiative.Combatant{
		{ID: "pc1", Name: "战士", Initiative: 18, CurrentHP: 45, MaxHP: 60, IsPlayer: true, IsCurrent: true},
		{ID: "enemy1", Name: "地精 A", Initiative: 16, CurrentHP: 12, MaxHP: 12, IsPlayer: false},
		{ID: "pc2", Name: "法师", Initiative: 14, CurrentHP: 28, MaxHP: 40, IsPlayer: true},
		{ID: "enemy2", Name: "地精 B", Initiative: 12, CurrentHP: 12, MaxHP: 12, IsPlayer: false},
		{ID: "enemy3", Name: "地精 C", Initiative: 10, CurrentHP: 12, MaxHP: 12, IsPlayer: false},
	})

	m.hplist.SetCombatants([]hplist.Combatant{
		{Name: "战士", CurrentHP: 45, MaxHP: 60, IsCurrent: true},
		{Name: "法师", CurrentHP: 28, MaxHP: 40},
		{Name: "地精 A", CurrentHP: 12, MaxHP: 12, IsEnemy: true},
		{Name: "地精 B", CurrentHP: 12, MaxHP: 12, IsEnemy: true},
		{Name: "地精 C", CurrentHP: 12, MaxHP: 12, IsEnemy: true},
	})

	m.actions.SetActions([]actionbar.Action{
		{ID: "attack", Label: "[A] 攻击", Available: true},
		{ID: "move", Label: "[M] 移动", Available: true},
		{ID: "spell", Label: "[S] 法术", Available: true},
		{ID: "wait", Label: "[W] 等待", Available: true},
		{ID: "end", Label: "[E] 结束回合", Available: true},
	})

	m.log = []string{
		"战斗开始！",
		"第 1 回合 - 战士的回合",
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.initiative.SetWidth(msg.Width)
		m.hplist = hplist.New(msg.Width)
		m.actions = actionbar.NewActionMenu(msg.Width)
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (state.Screen, tea.Cmd) {
	key := msg.String()

	switch m.state {
	case stateSelectAction:
		return m.handleActionKey(key)
	case stateSelectTarget:
		return m.handleTargetKey(key)
	case stateSelectMove:
		return m.handleMoveKey(key)
	}

	return m, nil
}

func (m *Model) handleActionKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "a":
		m.selectedAction = "attack"
		m.state = stateSelectTarget
		current := m.initiative.CurrentCombatant()
		if current != nil {
			m.grid.CalculateAttackRange(current.ID, 5)
		}
		m.addLog("选择攻击目标...")
		return m, nil
	case "m":
		m.selectedAction = "move"
		m.state = stateSelectMove
		current := m.initiative.CurrentCombatant()
		if current != nil {
			m.grid.CalculateMoveRange(current.ID, 6)
			c := m.grid.GetCombatantByID(current.ID)
			if c != nil {
				m.cursorX = c.X
				m.cursorY = c.Y
			}
		}
		m.addLog("选择移动目的地...")
		return m, nil
	case "s":
		m.addLog("法术施放 - 即将推出")
		return m, nil
	case "w":
		m.addLog("等待中...")
		m.advanceTurn()
		return m, nil
	case "e":
		m.addLog("结束回合...")
		m.advanceTurn()
		return m, nil
	}

	return m, nil
}

func (m *Model) handleTargetKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.cursorY > 0 {
			m.cursorY--
		}
	case "down", "j":
		if m.cursorY < m.grid.GridHeight()-1 {
			m.cursorY++
		}
	case "left", "h":
		if m.cursorX > 0 {
			m.cursorX--
		}
	case "right", "l":
		if m.cursorX < m.grid.GridWidth()-1 {
			m.cursorX++
		}
	case "enter":
		target := m.grid.GetCombatantAt(m.cursorX, m.cursorY)
		if target != nil && !target.IsPlayer {
			m.addLog(fmt.Sprintf("攻击 %s！", target.Name))
			m.grid.SetAttackRange(nil)
			m.state = stateSelectAction
			m.advanceTurn()
		} else if target != nil && target.IsPlayer {
			m.addLog("不能攻击友方！")
		} else {
			m.addLog("该位置没有目标")
		}
	case "esc":
		m.grid.SetAttackRange(nil)
		m.state = stateSelectAction
		m.addLog("攻击已取消")
	}

	return m, nil
}

func (m *Model) handleMoveKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.cursorY > 0 {
			m.cursorY--
		}
	case "down", "j":
		if m.cursorY < m.grid.GridHeight()-1 {
			m.cursorY++
		}
	case "left", "h":
		if m.cursorX > 0 {
			m.cursorX--
		}
	case "right", "l":
		if m.cursorX < m.grid.GridWidth()-1 {
			m.cursorX++
		}
	case "enter":
		current := m.initiative.CurrentCombatant()
		if current != nil {
			p := mapview.Point{X: m.cursorX, Y: m.cursorY}
			inRange := false
			for _, rp := range m.grid.CalculateMoveRange(current.ID, 6) {
				if rp == p {
					inRange = true
					break
				}
			}
			if inRange {
				m.grid.MoveCombatant(current.ID, m.cursorX, m.cursorY)
				m.addLog(fmt.Sprintf("%s 移动到 (%d,%d)", current.Name, m.cursorX, m.cursorY))
				m.grid.SetMoveRange(nil)
				m.state = stateSelectAction
				m.advanceTurn()
			} else {
				m.addLog("无法移动到那里 - 超出范围")
			}
		}
	case "esc":
		m.grid.SetMoveRange(nil)
		m.state = stateSelectAction
		m.addLog("移动已取消")
	}

	return m, nil
}

func (m *Model) advanceTurn() {
	m.initiative.SetCurrent("")
	combatants := m.initiative.Combatants()
	if len(combatants) == 0 {
		return
	}

	currentIdx := -1
	for i, c := range combatants {
		if c.IsCurrent {
			currentIdx = i
			break
		}
	}

	nextIdx := (currentIdx + 1) % len(combatants)
	if nextIdx == 0 {
		m.round++
		m.addLog(fmt.Sprintf("--- 第 %d 回合 ---", m.round))
	}

	m.initiative.SetCurrent(combatants[nextIdx].ID)
	m.addLog(fmt.Sprintf("%s 的回合", combatants[nextIdx].Name))

	if !combatants[nextIdx].IsPlayer {
		m.addLog("敌人行动中...")
		m.advanceTurn()
	}
}

func (m *Model) addLog(msg string) {
	m.log = append(m.log, msg)
	if len(m.log) > 50 {
		m.log = m.log[len(m.log)-50:]
	}
}

func (m *Model) View() string {
	s := m.styles

	titleLine := s.Title.Width(m.width).Render(
		fmt.Sprintf("%s 战斗 - 第 %d 回合 %s", m.icons.Sword, m.round, m.icons.Shield),
	)

	initView := m.initiative.Render()

	gridView := m.grid.Render(m.cursorX, m.cursorY)

	logView := m.renderLog()

	actionView := m.actions.Render()

	mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
		gridView,
		"  ",
		logView,
	)

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		"",
		initView,
		"",
		mainContent,
		"",
		actionView,
	)
}

func (m *Model) renderLog() string {
	s := m.styles

	titleStyle := s.PanelTitle.Width(30)
	titleLine := titleStyle.Render("战斗日志")

	logHeight := 15
	start := len(m.log) - logHeight
	if start < 0 {
		start = 0
	}
	visible := m.log[start:]

	var lines []string
	for _, entry := range visible {
		lines = append(lines, s.Body.Render(entry))
	}

	content := strings.Join(lines, "\n")

	panel := s.Panel.
		Width(32).
		Height(logHeight + 2)

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		panel.Render(content),
	)
}
