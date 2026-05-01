package loadgame

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zwh8800/cdndv4/game/internal/save"
	"github.com/zwh8800/cdndv4/game/internal/state"
)

func newTestSaveMgr(t *testing.T) *save.Manager {
	t.Helper()
	return save.NewManagerWithDir(t.TempDir())
}

func TestNew(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)
	assert.NotNil(t, m)
	assert.Equal(t, 80, m.width)
	assert.Equal(t, 24, m.height)
}

func TestInit(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestViewEmptySlots(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)
	view := m.View()
	assert.Contains(t, view, "未找到存档")
}

func TestViewWithSlots(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Test Save", []byte(`{}`))

	m := New(mgr, 80, 24)
	view := m.View()
	assert.Contains(t, view, "Test Save")
}

func TestKeyNavigation(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Save One", []byte(`{}`))
	mgr.Save(2, "Save Two", []byte(`{}`))

	m := New(mgr, 80, 24)

	assert.Equal(t, 0, m.cursor)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.cursor)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.cursor)
}

func TestKeyNavigationBounds(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Save One", []byte(`{}`))

	m := New(mgr, 80, 24)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.cursor)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 0, m.cursor)
}

func TestEnterReturnsLoadGameMsg(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Test Save", []byte(`{}`))

	m := New(mgr, 80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	require.NotNil(t, cmd)

	msg := cmd()
	loadMsg, ok := msg.(state.LoadGameMsg)
	assert.True(t, ok)
	assert.Equal(t, 1, loadMsg.SlotID)
}

func TestEnterEmptySlots(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	assert.Nil(t, cmd)
}

func TestKeyBReturnsSwitchToTitle(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'b'})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Title, switchMsg.State)
}

func TestKeyEscReturnsSwitchToTitle(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 27})
	require.NotNil(t, cmd)

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	assert.True(t, ok)
	assert.Equal(t, state.Title, switchMsg.State)
}

func TestDeleteConfirmation(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Test Save", []byte(`{}`))

	m := New(mgr, 80, 24)

	m.Update(tea.KeyPressMsg{Code: 'd'})
	assert.True(t, m.confirmDel)

	view := m.View()
	assert.Contains(t, view, "删除此存档")
}

func TestDeleteConfirmYes(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Test Save", []byte(`{}`))

	m := New(mgr, 80, 24)

	m.Update(tea.KeyPressMsg{Code: 'd'})
	m.Update(tea.KeyPressMsg{Code: 'y'})

	assert.False(t, m.confirmDel)

	slots, _ := mgr.ListSlots()
	assert.Len(t, slots, 0)
}

func TestDeleteConfirmNo(t *testing.T) {
	mgr := newTestSaveMgr(t)
	mgr.Save(1, "Test Save", []byte(`{}`))

	m := New(mgr, 80, 24)

	m.Update(tea.KeyPressMsg{Code: 'd'})
	m.Update(tea.KeyPressMsg{Code: 'n'})

	assert.False(t, m.confirmDel)

	slots, _ := mgr.ListSlots()
	assert.Len(t, slots, 1)
}

func TestWindowSizeUpdate(t *testing.T) {
	mgr := newTestSaveMgr(t)
	m := New(mgr, 80, 24)

	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}

func TestFormatDuration(t *testing.T) {
	assert.Equal(t, "< 1m", formatDuration(30*time.Second))
	assert.Equal(t, "5m", formatDuration(5*time.Minute))
	assert.Equal(t, "1h30m", formatDuration(90*time.Minute))
}
