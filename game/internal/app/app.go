package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/engine"
	"github.com/zwh8800/cdndv4/game/internal/components/dialogbox"
	"github.com/zwh8800/cdndv4/game/internal/components/toast"
	gameengine "github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/save"
	"github.com/zwh8800/cdndv4/game/internal/screens/charcreate"
	"github.com/zwh8800/cdndv4/game/internal/screens/combat"
	"github.com/zwh8800/cdndv4/game/internal/screens/dialog"
	"github.com/zwh8800/cdndv4/game/internal/screens/exploration"
	"github.com/zwh8800/cdndv4/game/internal/screens/inventory"
	"github.com/zwh8800/cdndv4/game/internal/screens/loadgame"
	"github.com/zwh8800/cdndv4/game/internal/screens/questlog"
	"github.com/zwh8800/cdndv4/game/internal/screens/rest"
	"github.com/zwh8800/cdndv4/game/internal/screens/title"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

const (
	minWidth  = 120
	minHeight = 40
)

type App struct {
	machine   *state.Machine
	styles    theme.Styles
	icons     theme.Icons
	toast     *toast.Model
	saveMgr   *save.Manager
	adapter   *gameengine.Adapter
	gameCtx   *gameengine.GameContext
	help      *dialogbox.Model
	showHelp  bool
	width     int
	height    int
	tooSmall  bool
}

func New() *App {
	a := &App{
		styles:  theme.DefaultStyles(),
		icons:   theme.DefaultIcons(),
		saveMgr: save.NewManager(),
	}
	a.machine = state.NewMachine()

	adapter, err := gameengine.New(engine.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to create engine adapter: %v", err))
	}
	a.adapter = adapter

	a.gameCtx = &gameengine.GameContext{
		Width:  a.width,
		Height: a.height,
	}

	a.machine.Register(state.Title, title.New(a.width, a.height))
	a.machine.Register(state.LoadGame, loadgame.New(a.saveMgr, a.width, a.height))
	a.machine.Register(state.CharCreate, charcreate.New(a.adapter, a.width, a.height))
	a.machine.Register(state.Exploration, exploration.New(a.adapter, a.gameCtx, a.width, a.height))
	a.machine.Register(state.Combat, combat.New(a.adapter, a.gameCtx, a.width, a.height))
	a.machine.Register(state.Inventory, inventory.New(a.adapter, a.gameCtx, a.width, a.height))
	a.machine.Register(state.QuestLog, questlog.New(a.gameCtx, a.width, a.height))
	a.machine.Register(state.Rest, rest.New(a.adapter, a.gameCtx, a.width, a.height))
	a.machine.Register(state.Dialog, dialog.New(a.gameCtx, a.width, a.height))

	return a
}

func (a *App) Init() tea.Cmd {
	return a.machine.SwitchTo(state.Title)
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.tooSmall = msg.Width < minWidth || msg.Height < minHeight
		if a.gameCtx != nil {
			a.gameCtx.Width = msg.Width
			a.gameCtx.Height = msg.Height
		}
		if a.toast != nil {
			a.toast.Update(msg)
		}
		a.toast = toast.New(min(40, a.width))
		a.help = dialogbox.New(min(60, a.width-4))
		return a, a.machine.Update(msg)

	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return a, tea.Quit
		}
		if key == "?" {
			a.toggleHelp()
			return a, nil
		}
		if a.showHelp {
			if key == "esc" || key == "?" {
				a.showHelp = false
				return a, nil
			}
			return a, nil
		}

	case state.SwitchToMsg:
		return a, tea.Batch(
			a.machine.SwitchTo(msg.State),
			func() tea.Msg {
				return save.SceneTransitionMsg{To: msg.State.String()}
			},
		)

	case state.LoadGameMsg:
		_, err := a.saveMgr.Load(msg.SlotID)
		if err != nil {
			if a.toast != nil {
				a.toast.Show(fmt.Sprintf("加载存档 %d 失败", msg.SlotID), toast.ToastError, 3)
			}
			return a, nil
		}
		return a, a.machine.SwitchTo(state.Exploration)

	case state.GameCreatedMsg:
		return a, tea.Batch(
			a.machine.SwitchTo(state.Exploration),
			func() tea.Msg {
				return save.SceneTransitionMsg{To: state.Exploration.String()}
			},
		)

	case save.SceneTransitionMsg, save.CombatEndMsg, save.RestCompleteMsg, save.LevelUpMsg:
		if save.ShouldAutoSave(msg) {
			if a.toast != nil {
				a.toast.Show("自动保存中...", toast.ToastInfo, 2)
			}
		}
		return a, nil
	}

	cmd := a.machine.Update(msg)
	if a.toast != nil {
		if toastCmd := a.toast.Update(msg); toastCmd != nil {
			return a, tea.Batch(cmd, toastCmd)
		}
	}
	return a, cmd
}

func (a *App) toggleHelp() {
	if a.help == nil {
		a.help = dialogbox.New(min(60, a.width-4))
	}
	a.showHelp = !a.showHelp
	if a.showHelp {
		title := "帮助 - 按键绑定"
		message := a.helpText()
		a.help.Show(title, message, []string{"关闭"})
	}
}

func (a *App) helpText() string {
	screen := a.machine.Current()
	switch screen {
	case state.Title:
		return "N - 新游戏\nL - 加载游戏\nQ - 退出\n? - 切换帮助"
	case state.LoadGame:
		return "上下 - 导航\nEnter - 加载存档\nD - 删除存档\nB/Esc - 返回\n? - 切换帮助"
	case state.CharCreate:
		return "上下 - 导航\nEnter - 确认\nEsc - 返回\n? - 切换帮助"
	case state.Exploration:
		return "WASD/方向键 - 移动\nI - 物品栏\nQ - 任务日志\nR - 休息\nB/Esc - 返回\n? - 切换帮助"
	case state.Combat:
		return "A - 攻击\nM - 移动\nS - 法术\nW - 等待\nE - 结束回合\n? - 切换帮助"
	case state.Inventory:
		return "上下 - 导航\nEnter - 使用/装备\nB/Esc - 返回\n? - 切换帮助"
	case state.QuestLog:
		return "上下 - 导航\nB/Esc - 返回\n? - 切换帮助"
	case state.Rest:
		return "S - 短休\nL - 长休\nB/Esc - 返回\n? - 切换帮助"
	case state.Dialog:
		return "上下 - 导航\nEnter - 选择\nB/Esc - 返回\n? - 切换帮助"
	default:
		return "? - 切换帮助"
	}
}

func (a *App) View() tea.View {
	if a.tooSmall {
		warning := fmt.Sprintf("终端窗口太小！最小: %dx%d, 当前: %dx%d",
			minWidth, minHeight, a.width, a.height)
		v := tea.NewView(a.styles.Danger.Render(warning))
		v.AltScreen = true
		return v
	}

	content := a.machine.View()
	if a.showHelp && a.help != nil {
		helpView := a.help.Render()
		if helpView != "" {
			content = helpView
		}
	}
	if a.toast != nil {
		toastView := a.toast.Render()
		if toastView != "" {
			content = content + "\n" + toastView
		}
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
