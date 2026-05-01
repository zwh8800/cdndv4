package exploration

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/components/actionbar"
	"github.com/zwh8800/cdndv4/game/internal/components/mapview"
	"github.com/zwh8800/cdndv4/game/internal/components/sidebar"
	"github.com/zwh8800/cdndv4/game/internal/components/statusbar"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type Model struct {
	adapter   *engine.Adapter
	gameCtx   *engine.GameContext
	width     int
	height    int
	mapView   *mapview.MapViewModel
	status    *statusbar.Model
	side      *sidebar.Model
	actions   *actionbar.ActionMenu
	grid      mapview.Grid[mapview.Tile]
	playerX   int
	playerY   int
	history   []string
}

func New(adapter *engine.Adapter, gameCtx *engine.GameContext, width, height int) *Model {
	grid := mapview.GenerateDungeon(80, 60, 10)

	statusBarHeight := 1
	actionBarHeight := 7 // title(2) + panel(5)
	sidebarWidth := 28
	panelOverhead := 4 // Panel padding(1,2) + border = 4 lines
	mapWidth := width - sidebarWidth
	mapHeight := height - statusBarHeight - actionBarHeight

	tileW := mapWidth / 2
	tileH := mapHeight - panelOverhead
	if tileW > grid.Width {
		tileW = grid.Width
	}
	if tileH > grid.Height {
		tileH = grid.Height
	}

	camera := mapview.NewCamera(tileW, tileH)
	start := mapview.FindPlayerStart(grid)
	camera.CenterOn(start.X, start.Y)
	camera.Clamp(grid.Width, grid.Height)

	m := &Model{
		adapter: adapter,
		gameCtx: gameCtx,
		width:   width,
		height:  height,
		grid:    grid,
		playerX: start.X,
		playerY: start.Y,
	}

	actionBar := actionbar.NewActionMenu(width)
	actionBar.SetActions([]actionbar.Action{
		{ID: "move", Label: "[WASD] 移动", Available: true},
		{ID: "inventory", Label: "[I] 物品栏", Available: true},
		{ID: "character", Label: "[C] 角色", Available: true},
		{ID: "quest", Label: "[Q] 任务", Available: true},
		{ID: "rest", Label: "[R] 休息", Available: true},
		{ID: "back", Label: "[B] 返回", Available: true},
	})
	m.actions = actionBar

	m.mapView = mapview.New(grid, camera, mapWidth)
	m.status = statusbar.New(width)
	m.side = sidebar.New(sidebarWidth, mapHeight)

	m.status.SetInfo("地城", "第 1 天", "45/60", 1)
	m.side.SetTitle("探索")
	m.addHistory("你进入了地城")
	m.updateSidebar()

	return m
}

func (m *Model) addHistory(msg string) {
	m.history = append(m.history, msg)
	if len(m.history) > 50 {
		m.history = m.history[len(m.history)-50:]
	}
}

func (m *Model) updateSidebar() {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("位置: (%d, %d)\n\n", m.playerX, m.playerY))

	b.WriteString("历史:\n")
	for _, entry := range m.history {
		b.WriteString(entry + "\n")
	}

	m.side.SetContent(b.String())
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.handleResize()
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "w", "up":
			m.tryMove(0, -1)
		case "s", "down":
			m.tryMove(0, 1)
		case "a", "left":
			m.tryMove(-1, 0)
		case "d", "right":
			m.tryMove(1, 0)
		case "i":
			m.addHistory("打开物品栏")
			m.updateSidebar()
		case "c":
			m.addHistory("打开角色面板")
			m.updateSidebar()
		case "q":
			m.addHistory("打开任务日志")
			m.updateSidebar()
		case "r":
			m.addHistory("休息")
			m.updateSidebar()
		case "b", "esc":
			m.addHistory("返回")
			m.updateSidebar()
		}
	}
	return m, nil
}

func (m *Model) tryMove(dx, dy int) {
	nx := m.playerX + dx
	ny := m.playerY + dy
	if !m.grid.InBounds(nx, ny) {
		return
	}
	tile := m.grid.Get(nx, ny)
	if !tile.Walkable {
		return
	}
	m.playerX = nx
	m.playerY = ny
	m.addHistory(fmt.Sprintf("移动到 (%d, %d)", nx, ny))
	m.mapView.Camera().CenterOn(nx, ny)
	m.mapView.Camera().Clamp(m.grid.Width, m.grid.Height)
	m.updateSidebar()
}

func (m *Model) handleResize() {
	statusBarHeight := 1
	actionBarHeight := 7 // title(2) + panel(5)
	sidebarWidth := 28
	panelOverhead := 4 // Panel padding(1,2) + border = 4 lines
	mapWidth := m.width - sidebarWidth
	mapHeight := m.height - statusBarHeight - actionBarHeight

	tileW := mapWidth / 2
	tileH := mapHeight - panelOverhead
	if tileW > m.grid.Width {
		tileW = m.grid.Width
	}
	if tileH > m.grid.Height {
		tileH = m.grid.Height
	}

	m.mapView.Camera().ViewWidth = tileW
	m.mapView.Camera().ViewHeight = tileH
	m.mapView.Camera().CenterOn(m.playerX, m.playerY)
	m.mapView.Camera().Clamp(m.grid.Width, m.grid.Height)
	m.mapView.SetSize(mapWidth)

	m.status.SetWidth(m.width)
	m.actions.SetWidth(m.width)
	m.side = sidebar.New(sidebarWidth, mapHeight)
	m.side.SetTitle("探索")
	m.updateSidebar()
}

func (m *Model) View() string {
	s := theme.DefaultStyles()

	statusLine := m.status.Render()
	mapContent := m.mapView.RenderWithPlayer(m.playerX, m.playerY)
	sideContent := m.side.Render()
	actionView := m.actions.Render()

	sidebarWidth := 28
	statusBarHeight := 1
	actionBarHeight := 7 // title(2) + panel(5)
	mapPanel := s.Panel.
		Width(m.width - sidebarWidth).
		Height(m.height - statusBarHeight - actionBarHeight).
		Render(mapContent)

	main := lipgloss.JoinHorizontal(lipgloss.Top, mapPanel, sideContent)
	return lipgloss.JoinVertical(lipgloss.Left, statusLine, main, actionView)
}

func (m *Model) PlayerPos() (int, int) {
	return m.playerX, m.playerY
}

func (m *Model) History() []string {
	return m.history
}
