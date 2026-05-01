package dialog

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

func TestViewContainsNPCName(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "希尔达·霍尔温特"))
}

func TestViewContainsDialogHistory(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "你好，旅行者"))
	assert.True(t, strings.Contains(view, "冈德伦"))
}

func TestViewContainsResponses(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)
	view := m.View()
	assert.True(t, strings.Contains(view, "当然"))
	assert.True(t, strings.Contains(view, "对我们有什么好处"))
	assert.True(t, strings.Contains(view, "我们有自己的问题要处理"))
}

func TestViewContainsSkillCheckInfo(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	view := m.View()
	assert.True(t, strings.Contains(view, "说服"))

	m.Update(tea.KeyPressMsg{Code: 'j'})
	view = m.View()
	assert.True(t, strings.Contains(view, "威吓"))

	m.Update(tea.KeyPressMsg{Code: 'j'})
	view = m.View()
	assert.True(t, strings.Contains(view, "欺骗"))
}

func TestKeyNavigation(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.menu.Cursor())

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 2, m.menu.Cursor())

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 1, m.menu.Cursor())
}

func TestSelectAcceptResponse(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: '1'})
	assert.Nil(t, cmd)

	assert.Equal(t, stateDialog, m.state)
	assert.True(t, len(m.dialogHistory) > 2)
}

func TestSelectRefuseResponse(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: '5'})
	assert.Nil(t, cmd)

	assert.Equal(t, stateDialog, m.state)
	found := false
	for _, line := range m.dialogHistory {
		if strings.Contains(line.Text, "改变主意") {
			found = true
			break
		}
	}
	assert.True(t, found, "should have NPC response about changing mind")
}

func TestSelectPersuadeTriggersSkillCheck(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '2'})
	assert.Equal(t, stateSkillCheck, m.state)
	assert.NotNil(t, m.pendingCheck)
	assert.Equal(t, SkillPersuasion, m.pendingCheck.Type)
	assert.Equal(t, 13, m.pendingCheck.DC)
}

func TestSelectIntimidateTriggersSkillCheck(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '3'})
	assert.Equal(t, stateSkillCheck, m.state)
	assert.NotNil(t, m.pendingCheck)
	assert.Equal(t, SkillIntimidation, m.pendingCheck.Type)
	assert.Equal(t, 15, m.pendingCheck.DC)
}

func TestSelectDeceiveTriggersSkillCheck(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '4'})
	assert.Equal(t, stateSkillCheck, m.state)
	assert.NotNil(t, m.pendingCheck)
	assert.Equal(t, SkillDeception, m.pendingCheck.Type)
	assert.Equal(t, 14, m.pendingCheck.DC)
}

func TestSkillCheckEnterRolls(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '2'})
	assert.Equal(t, stateSkillCheck, m.state)

	m.Update(tea.KeyPressMsg{Code: 13})
	assert.Equal(t, stateDialog, m.state)
	assert.Nil(t, m.pendingCheck)
}

func TestSkillCheckEscCancels(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '2'})
	assert.Equal(t, stateSkillCheck, m.state)

	m.Update(tea.KeyPressMsg{Code: 27})
	assert.Equal(t, stateDialog, m.state)
	assert.Nil(t, m.pendingCheck)
}

func TestSkillCheckView(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '2'})
	view := m.View()
	assert.True(t, strings.Contains(view, "技能检定"))
	assert.True(t, strings.Contains(view, "说服"))
	assert.True(t, strings.Contains(view, "难度: DC 13"))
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

func TestSkillName(t *testing.T) {
	assert.Equal(t, "说服", skillName(SkillPersuasion))
	assert.Equal(t, "威吓", skillName(SkillIntimidation))
	assert.Equal(t, "欺骗", skillName(SkillDeception))
	assert.Equal(t, "未知", skillName(SkillCheckType(99)))
}

func TestEnterSelectsResponse(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 13})
	assert.Nil(t, cmd)
	assert.True(t, len(m.dialogHistory) > 2)
}
