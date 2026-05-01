package charcreate

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/engine"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/model"
	gameengine "github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
)

func newTestAdapter(t *testing.T) *gameengine.Adapter {
	t.Helper()
	a, err := gameengine.New(engine.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(func() { a.Close() })
	return a
}

func TestWizardInitialization(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	assert.NotNil(t, m)
	assert.Equal(t, stepRace, m.step)
	assert.Equal(t, 27, m.abilityPoints)
	assert.Equal(t, 8, m.abilities.Strength)
	assert.Equal(t, 8, m.abilities.Dexterity)
	assert.Equal(t, 8, m.abilities.Constitution)
	assert.Equal(t, 8, m.abilities.Intelligence)
	assert.Equal(t, 8, m.abilities.Wisdom)
	assert.Equal(t, 8, m.abilities.Charisma)
}

func TestWizardInitLoadsRaces(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	require.NotNil(t, cmd)

	msg := cmd()
	raceMsg, ok := msg.(loadRacesMsg)
	require.True(t, ok)
	assert.NoError(t, raceMsg.err)
	assert.NotEmpty(t, raceMsg.races)
}

func TestWizardStepTransitions(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	assert.Equal(t, stepRace, m.step)
	assert.NotEmpty(t, m.races)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	assert.Equal(t, stepClass, m.step)

	msg = m.loadClasses()()
	m.Update(msg)
	assert.NotEmpty(t, m.classes)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	assert.Equal(t, stepAbilities, m.step)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	assert.Equal(t, stepBackground, m.step)

	msg = m.loadBackgrounds()()
	m.Update(msg)
	assert.NotEmpty(t, m.backgrounds)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	assert.Equal(t, stepName, m.step)
}

func TestWizardBackNavigation(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	msg = m.loadClasses()()
	m.Update(msg)
	assert.Equal(t, stepClass, m.step)

	m.Update(tea.KeyPressMsg{Code: 27})
	assert.Equal(t, stepRace, m.step)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	msg = m.loadClasses()()
	m.Update(msg)
	m.Update(tea.KeyPressMsg{Code: '\r'})
	assert.Equal(t, stepAbilities, m.step)

	m.Update(tea.KeyPressMsg{Code: 27})
	assert.Equal(t, stepClass, m.step)
}

func TestAbilityScoreAdjustment(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepAbilities

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 9, m.abilities.Strength)
	assert.Equal(t, 26, m.abilityPoints)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 10, m.abilities.Strength)
	assert.Equal(t, 25, m.abilityPoints)
}

func TestAbilityScoreMin8(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepAbilities

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 8, m.abilities.Strength)
	assert.Equal(t, 27, m.abilityPoints)
}

func TestAbilityScoreMax15(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepAbilities

	for i := 0; i < 10; i++ {
		m.Update(tea.KeyPressMsg{Code: 'k'})
	}
	assert.Equal(t, 15, m.abilities.Strength)
	assert.Equal(t, 18, m.abilityPoints)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 15, m.abilities.Strength)
	assert.Equal(t, 18, m.abilityPoints)
}

func TestAbilityScorePointBuyCost(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepAbilities

	for i := 0; i < 5; i++ {
		m.Update(tea.KeyPressMsg{Code: 'k'})
	}
	assert.Equal(t, 13, m.abilities.Strength)
	assert.Equal(t, 22, m.abilityPoints)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 14, m.abilities.Strength)
	assert.Equal(t, 20, m.abilityPoints)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 15, m.abilities.Strength)
	assert.Equal(t, 18, m.abilityPoints)
}

func TestAbilityScoreCannotExceedPoints(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepAbilities
	m.abilityPoints = 0

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 8, m.abilities.Strength)
}

func TestAbilityScoreNavigation(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepAbilities

	assert.Equal(t, 0, m.abilityCursor)

	m.Update(tea.KeyPressMsg{Code: 'l'})
	assert.Equal(t, 1, m.abilityCursor)

	m.Update(tea.KeyPressMsg{Code: 'l'})
	assert.Equal(t, 2, m.abilityCursor)

	m.Update(tea.KeyPressMsg{Code: 'h'})
	assert.Equal(t, 1, m.abilityCursor)

	m.Update(tea.KeyPressMsg{Code: 'h'})
	assert.Equal(t, 0, m.abilityCursor)

	m.Update(tea.KeyPressMsg{Code: 'h'})
	assert.Equal(t, 0, m.abilityCursor)
}

func TestAbilityModifier(t *testing.T) {
	tests := []struct {
		score    int
		expected int
	}{
		{8, -1},
		{9, -1},
		{10, 0},
		{11, 0},
		{12, 1},
		{13, 1},
		{14, 2},
		{15, 2},
		{16, 3},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, abilityModifier(tt.score), "score %d", tt.score)
	}
}

func TestPointCost(t *testing.T) {
	tests := []struct {
		score    int
		expected int
	}{
		{8, 0},
		{9, 1},
		{10, 2},
		{11, 3},
		{12, 4},
		{13, 5},
		{14, 7},
		{15, 9},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, pointCost(tt.score), "score %d", tt.score)
	}
}

func TestRaceSelection(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	assert.Equal(t, 0, m.selectedRace)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.selectedRace)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.selectedRace)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.selectedRace)
}

func TestClassSelection(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	msg = m.loadClasses()()
	m.Update(msg)

	assert.Equal(t, 0, m.selectedClass)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.selectedClass)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.selectedClass)
}

func TestBackgroundSelection(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	m.Update(tea.KeyPressMsg{Code: '\r'})
	msg = m.loadClasses()()
	m.Update(msg)
	m.Update(tea.KeyPressMsg{Code: '\r'})
	m.Update(tea.KeyPressMsg{Code: '\r'})
	msg = m.loadBackgrounds()()
	m.Update(msg)

	assert.Equal(t, 0, m.selectedBackground)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	assert.Equal(t, 1, m.selectedBackground)

	m.Update(tea.KeyPressMsg{Code: 'k'})
	assert.Equal(t, 0, m.selectedBackground)
}

func TestNameInput(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.step = stepName

	m.Update(tea.KeyPressMsg{Code: 'A'})
	assert.Equal(t, "A", m.name)

	m.Update(tea.KeyPressMsg{Code: 'r'})
	assert.Equal(t, "Ar", m.name)

	m.Update(tea.KeyPressMsg{Code: 127})
	assert.Equal(t, "A", m.name)

	m.Update(tea.KeyPressMsg{Code: 127})
	assert.Equal(t, "", m.name)

	m.Update(tea.KeyPressMsg{Code: 127})
	assert.Equal(t, "", m.name)
}

func TestViewReturnsContent(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	view := m.View()
	assert.NotEmpty(t, view)
	assert.Contains(t, view, "角色创建")
}

func TestSwitchToMsgOnEsc(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	cmd := m.Init()
	msg := cmd()
	m.Update(msg)

	_, cmd = m.Update(tea.KeyPressMsg{Code: 27})
	require.NotNil(t, cmd)

	msg = cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	require.True(t, ok)
	assert.Equal(t, state.Title, switchMsg.State)
}

func TestWindowSizeUpdate(t *testing.T) {
	adapter := newTestAdapter(t)
	m := New(adapter, 80, 24)

	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}

func TestCreatePCWithAdapter(t *testing.T) {
	adapter := newTestAdapter(t)

	gameID, err := adapter.CreateGame("Test Game")
	require.NoError(t, err)

	pcID, err := adapter.CreatePC(gameID, "Test PC", "人类", "战士", model.AbilityScores{
		Strength:     15,
		Dexterity:    14,
		Constitution: 13,
		Intelligence: 12,
		Wisdom:       10,
		Charisma:     8,
	})
	require.NoError(t, err)
	assert.True(t, pcID.IsValid())
}
