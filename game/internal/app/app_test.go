package app

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/zwh8800/cdndv4/game/internal/state"
)

func TestAppNew(t *testing.T) {
	a := New()
	assert.NotNil(t, a)
	assert.NotNil(t, a.machine)
	assert.NotNil(t, a.styles)
	assert.NotNil(t, a.icons)
	assert.NotNil(t, a.saveMgr)
}

func TestAppWindowSizePropagation(t *testing.T) {
	a := New()
	msg := tea.WindowSizeMsg{Width: 120, Height: 40}
	a.Update(msg)
	assert.Equal(t, 120, a.width)
	assert.Equal(t, 40, a.height)
}

func TestAppQuitOnCtrlC(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	_, cmd := a.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	assert.NotNil(t, cmd)
}

func TestAppNewGameNavigation(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	v1 := a.View()
	assert.Contains(t, v1.Content, "新游戏")

	_, cmd := a.Update(tea.KeyPressMsg{Code: 'n'})
	assert.NotNil(t, cmd)
	msg := cmd()
	a.Update(msg)

	v2 := a.View()
	assert.Contains(t, v2.Content, "角色创建")
}

func TestAppLoadGameNavigation(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	_, cmd := a.Update(tea.KeyPressMsg{Code: 'l'})
	assert.NotNil(t, cmd)
	msg := cmd()
	a.Update(msg)

	v := a.View()
	assert.Contains(t, v.Content, "加载游戏")
}

func TestAppBackToTitle(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	_, cmd := a.Update(tea.KeyPressMsg{Code: 'n'})
	msg := cmd()
	a.Update(msg)

	_, cmd2 := a.Update(tea.KeyPressMsg{Code: 'b'})
	assert.NotNil(t, cmd2)
	msg2 := cmd2()
	a.Update(msg2)

	v := a.View()
	assert.Contains(t, v.Content, "新游戏")
}

func TestAppViewReturnsContent(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	v := a.View()
	assert.NotEmpty(t, v.Content)
	assert.True(t, v.AltScreen)
}

func TestHelpOverlayToggle(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	assert.False(t, a.showHelp)

	a.Update(tea.KeyPressMsg{Code: '?'})
	assert.True(t, a.showHelp)

	a.Update(tea.KeyPressMsg{Code: '?'})
	assert.False(t, a.showHelp)
}

func TestHelpOverlayEscCloses(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	a.Update(tea.KeyPressMsg{Code: '?'})
	assert.True(t, a.showHelp)

	a.Update(tea.KeyPressMsg{Code: 27})
	assert.False(t, a.showHelp)
}

func TestHelpOverlayBlocksInput(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.Init()

	a.Update(tea.KeyPressMsg{Code: '?'})
	assert.True(t, a.showHelp)

	v := a.View()
	assert.NotEmpty(t, v.Content)
}

func TestResizeTooSmall(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 30})

	assert.True(t, a.tooSmall)
	v := a.View()
	assert.Contains(t, v.Content, "终端窗口太小")
}

func TestResizeValidSize(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	assert.False(t, a.tooSmall)
}

func TestResizeBoundaryWidth(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 119, Height: 40})
	assert.True(t, a.tooSmall)

	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	assert.False(t, a.tooSmall)
}

func TestResizeBoundaryHeight(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 39})
	assert.True(t, a.tooSmall)

	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	assert.False(t, a.tooSmall)
}

func TestHelpTextForEachScreen(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	screens := []state.ScreenState{
		state.Title, state.LoadGame, state.CharCreate,
		state.Exploration, state.Combat, state.Inventory,
		state.QuestLog, state.Rest, state.Dialog,
	}

	for _, s := range screens {
		a.machine.SwitchTo(s)
		text := a.helpText()
		assert.NotEmpty(t, text)
		assert.Contains(t, text, "? - 切换帮助")
	}
}
