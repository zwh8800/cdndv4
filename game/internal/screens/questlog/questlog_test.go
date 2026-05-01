package questlog

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
)

func TestNew(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	assert.NotNil(t, m)
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}

func TestInit(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestViewContainsTitle(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "任务日志"))
}

func TestViewContainsActiveQuests(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "失落的矿井"))
	assert.True(t, strings.Contains(view, "失踪的朋友"))
}

func TestViewContainsQuestDetails(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "目标:"))
	assert.True(t, strings.Contains(view, "奖励:"))
}

func TestTabSwitching(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	assert.Equal(t, tabActive, m.activeTab)

	m.Update(tea.KeyPressMsg{Code: '2'})
	assert.Equal(t, tabCompleted, m.activeTab)

	m.Update(tea.KeyPressMsg{Code: '3'})
	assert.Equal(t, tabFailed, m.activeTab)

	m.Update(tea.KeyPressMsg{Code: '1'})
	assert.Equal(t, tabActive, m.activeTab)
}

func TestTabCycling(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 9})
	assert.Equal(t, tabCompleted, m.activeTab)

	m.Update(tea.KeyPressMsg{Code: 9})
	assert.Equal(t, tabFailed, m.activeTab)

	m.Update(tea.KeyPressMsg{Code: 9})
	assert.Equal(t, tabActive, m.activeTab)
}

func TestCompletedTabShowsCompletedQuests(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '2'})
	view := m.View()
	assert.True(t, strings.Contains(view, "地精麻烦"))
}

func TestFailedTabShowsFailedQuests(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '3'})
	view := m.View()
	assert.True(t, strings.Contains(view, "被诅咒的护身符"))
}

func TestKeyNavigation(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.menu.Cursor())

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.menu.Cursor())
}

func TestKeyBReturnsSwitchToExploration(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'b'})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Exploration, switchMsg.State)
}

func TestKeyEscReturnsSwitchToExploration(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 27})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Exploration, switchMsg.State)
}

func TestWindowSizeUpdate(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	assert.Equal(t, 100, m.width)
	assert.Equal(t, 30, m.height)
}

func TestFilteredQuests(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.activeTab = tabActive
	assert.Equal(t, 2, len(m.filteredQuests()))

	m.activeTab = tabCompleted
	assert.Equal(t, 1, len(m.filteredQuests()))

	m.activeTab = tabFailed
	assert.Equal(t, 1, len(m.filteredQuests()))
}

func TestSelectedQuest(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	q := m.selectedQuest()
	assert.NotNil(t, q)
	assert.Equal(t, "失落的矿井", q.Name)
}
