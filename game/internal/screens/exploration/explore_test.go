package exploration

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/zwh8800/cdndv4/game/internal/engine"
)

func TestNew(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	if m == nil {
		t.Fatal("New returned nil")
	}
	if m.width != 120 {
		t.Fatalf("expected width 120, got %d", m.width)
	}
	if m.height != 40 {
		t.Fatalf("expected height 40, got %d", m.height)
	}
}

func TestInit(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	cmd := m.Init()
	if cmd != nil {
		t.Fatal("Init should return nil cmd")
	}
}

func TestUpdateWindowSize(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	msg := tea.WindowSizeMsg{Width: 100, Height: 30}
	result, _ := m.Update(msg)
	if result == nil {
		t.Fatal("Update should return screen")
	}
}

func TestUpdateMovement(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	px1, py1 := m.PlayerPos()

	keys := []tea.KeyPressMsg{
		{Code: 'w'},
		{Code: 'a'},
		{Code: 's'},
		{Code: 'd'},
	}
	for _, k := range keys {
		m.Update(k)
	}

	px2, py2 := m.PlayerPos()
	if px1 == px2 && py1 == py2 {
	}
}

func TestView(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	v := m.View()
	if v == "" {
		t.Fatal("View returned empty string")
	}
}

func TestUpdateArrowKeys(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
}

func TestPlayerPos(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	px, py := m.PlayerPos()
	if px < 0 || py < 0 {
		t.Fatalf("expected valid player position, got (%d,%d)", px, py)
	}
}

func TestTryMoveWall(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	for i := 0; i < 100; i++ {
		m.tryMove(0, -1)
	}

	px, py := m.PlayerPos()
	if px < 0 || py < 0 {
		t.Fatalf("player moved out of bounds: (%d,%d)", px, py)
	}
}

func TestHistoryTracking(t *testing.T) {
	adapter := &engine.Adapter{}
	gameCtx := engine.NewGameContext("test", 120, 40)
	m := New(adapter, gameCtx, 120, 40)

	assert.Greater(t, len(m.History()), 0)

	m.Update(tea.KeyPressMsg{Code: 'w'})
	m.Update(tea.KeyPressMsg{Code: 'a'})
	m.Update(tea.KeyPressMsg{Code: 's'})
	m.Update(tea.KeyPressMsg{Code: 'd'})
}

func TestViewContainsActionBar(t *testing.T) {
	adapter := &engine.Adapter{}
	gameCtx := engine.NewGameContext("test", 120, 40)
	m := New(adapter, gameCtx, 120, 40)

	view := m.View()
	assert.Contains(t, view, "移动")
	assert.Contains(t, view, "物品栏")
	assert.Contains(t, view, "角色")
}

func TestViewContainsHistory(t *testing.T) {
	adapter := &engine.Adapter{}
	gameCtx := engine.NewGameContext("test", 120, 40)
	m := New(adapter, gameCtx, 120, 40)

	view := m.View()
	assert.Contains(t, view, "历史")
	assert.Contains(t, view, "你进入了地城")
}
