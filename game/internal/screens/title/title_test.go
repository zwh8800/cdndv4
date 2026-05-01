package title

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/zwh8800/cdndv4/game/internal/state"
)

func TestNew(t *testing.T) {
	m := New(80, 24)
	assert.NotNil(t, m)
	assert.Equal(t, 80, m.width)
	assert.Equal(t, 24, m.height)
}

func TestInit(t *testing.T) {
	m := New(80, 24)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestViewContainsBanner(t *testing.T) {
	m := New(80, 24)
	view := m.View()
	assert.True(t, strings.Contains(view, "第五版"))
}

func TestViewContainsMenuItems(t *testing.T) {
	m := New(80, 24)
	view := m.View()
	assert.True(t, strings.Contains(view, "新游戏"))
	assert.True(t, strings.Contains(view, "加载游戏"))
	assert.True(t, strings.Contains(view, "退出"))
}

func TestKeyNavigation(t *testing.T) {
	m := New(80, 24)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.menu.Cursor())

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 2, m.menu.Cursor())

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 1, m.menu.Cursor())
}

func TestKeyNReturnsSwitchToMsg(t *testing.T) {
	m := New(80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'n'})
	assert.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.CharCreate, switchMsg.State)
}

func TestKeyLReturnsSwitchToMsg(t *testing.T) {
	m := New(80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'l'})
	assert.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.LoadGame, switchMsg.State)
}

func TestKeyQReturnsQuit(t *testing.T) {
	m := New(80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q'})
	assert.NotNil(t, cmd)
}

func TestEnterSelectsNewGame(t *testing.T) {
	m := New(80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	assert.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.CharCreate, switchMsg.State)
}

func TestEnterSelectsLoadGame(t *testing.T) {
	m := New(80, 24)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	assert.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.LoadGame, switchMsg.State)
}

func TestEnterSelectsQuit(t *testing.T) {
	m := New(80, 24)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	m.Update(tea.KeyPressMsg{Code: 'j'})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	assert.NotNil(t, cmd)
}

func TestWindowSizeUpdate(t *testing.T) {
	m := New(80, 24)

	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}
