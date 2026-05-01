package rest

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
	m := New(nil, gc, 120, 40)
	assert.NotNil(t, m)
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}

func TestInit(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestViewContainsTitle(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "休息"))
}

func TestViewContainsPartyStatus(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "生命:"))
	assert.True(t, strings.Contains(view, "生命骰:"))
	assert.True(t, strings.Contains(view, "法术位:"))
}

func TestViewContainsRestOptions(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "短休"))
	assert.True(t, strings.Contains(view, "长休"))
	assert.True(t, strings.Contains(view, "取消"))
}

func TestKeySSelectsShortRest(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 's'})
	assert.Equal(t, stateConfirm, m.state)
	assert.Equal(t, restShort, m.confirming)
}

func TestKeyLSelectsLongRest(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'l'})
	assert.Equal(t, stateConfirm, m.state)
	assert.Equal(t, restLong, m.confirming)
}

func TestKeyCCancels(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c'})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Exploration, switchMsg.State)
}

func TestConfirmShortRestYes(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	initialHP := m.currentHP
	initialDice := m.hitDice

	m.Update(tea.KeyPressMsg{Code: 's'})
	assert.Equal(t, stateConfirm, m.state)

	m.Update(tea.KeyPressMsg{Code: 'y'})
	assert.Equal(t, stateResult, m.state)
	assert.True(t, m.currentHP > initialHP || m.currentHP == m.maxHP)
	assert.Equal(t, initialDice-1, m.hitDice)
	assert.NotEmpty(t, m.resultMsg)
}

func TestConfirmShortRestNo(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 's'})
	m.Update(tea.KeyPressMsg{Code: 'n'})
	assert.Equal(t, stateSelect, m.state)
	assert.Equal(t, restNone, m.confirming)
}

func TestConfirmLongRestYes(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.currentHP = 10

	m.Update(tea.KeyPressMsg{Code: 'l'})
	m.Update(tea.KeyPressMsg{Code: 'y'})
	assert.Equal(t, stateResult, m.state)
	assert.Equal(t, m.maxHP, m.currentHP)
	assert.NotEmpty(t, m.resultMsg)
	assert.True(t, strings.Contains(m.resultMsg, "长休"))
}

func TestConfirmLongRestNo(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'l'})
	m.Update(tea.KeyPressMsg{Code: 'n'})
	assert.Equal(t, stateSelect, m.state)
	assert.Equal(t, restNone, m.confirming)
}

func TestConfirmViewShortRest(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 's'})
	view := m.View()
	assert.True(t, strings.Contains(view, "确认短休"))
	assert.True(t, strings.Contains(view, "生命骰"))
}

func TestConfirmViewLongRest(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'l'})
	view := m.View()
	assert.True(t, strings.Contains(view, "确认长休"))
	assert.True(t, strings.Contains(view, "8小时"))
}

func TestResultView(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 's'})
	m.Update(tea.KeyPressMsg{Code: 'y'})
	view := m.View()
	assert.True(t, strings.Contains(view, "休息完成"))
	assert.True(t, strings.Contains(view, "更新后的状态:"))
}

func TestResultEnterReturnsToExploration(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 's'})
	m.Update(tea.KeyPressMsg{Code: 'y'})
	assert.Equal(t, stateResult, m.state)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Exploration, switchMsg.State)
}

func TestShortRestNoHitDice(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.hitDice = 0
	m.Update(tea.KeyPressMsg{Code: 's'})
	m.Update(tea.KeyPressMsg{Code: 'y'})
	assert.Equal(t, stateResult, m.state)
	assert.True(t, strings.Contains(m.resultMsg, "没有剩余生命骰"))
}

func TestShortRestHPCap(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.currentHP = m.maxHP - 2
	m.Update(tea.KeyPressMsg{Code: 's'})
	m.Update(tea.KeyPressMsg{Code: 'y'})
	assert.Equal(t, m.maxHP, m.currentHP)
}

func TestWindowSizeUpdate(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	assert.Equal(t, 100, m.width)
	assert.Equal(t, 30, m.height)
}

func TestEscCancelsConfirm(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 's'})
	assert.Equal(t, stateConfirm, m.state)

	m.Update(tea.KeyPressMsg{Code: 27})
	assert.Equal(t, stateSelect, m.state)
}

func TestKeyBEscFromSelect(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'b'})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Exploration, switchMsg.State)
}
