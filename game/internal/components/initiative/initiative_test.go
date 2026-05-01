package initiative

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	m := New(80)
	assert.Equal(t, 80, m.width)
	assert.Empty(t, m.combatants)
}

func TestSetCombatants(t *testing.T) {
	m := New(80)
	combatants := []Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 10, CurrentHP: 50, MaxHP: 60, IsPlayer: true},
		{ID: "pc2", Name: "Wizard", Initiative: 18, CurrentHP: 30, MaxHP: 40, IsPlayer: true},
	}
	m.SetCombatants(combatants)
	assert.Len(t, m.combatants, 2)
}

func TestSetCombatantsSortsByInitiative(t *testing.T) {
	m := New(80)
	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 10, CurrentHP: 50, MaxHP: 60},
		{ID: "pc2", Name: "Wizard", Initiative: 18, CurrentHP: 30, MaxHP: 40},
		{ID: "enemy1", Name: "Goblin", Initiative: 14, CurrentHP: 10, MaxHP: 10},
	})

	combatants := m.Combatants()
	assert.Equal(t, 18, combatants[0].Initiative)
	assert.Equal(t, 14, combatants[1].Initiative)
	assert.Equal(t, 10, combatants[2].Initiative)
}

func TestSetCurrent(t *testing.T) {
	m := New(80)
	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 18, CurrentHP: 50, MaxHP: 60},
		{ID: "pc2", Name: "Wizard", Initiative: 14, CurrentHP: 30, MaxHP: 40},
	})

	m.SetCurrent("pc1")
	current := m.CurrentCombatant()
	assert.NotNil(t, current)
	assert.Equal(t, "pc1", current.ID)
	assert.True(t, current.IsCurrent)

	m.SetCurrent("pc2")
	current = m.CurrentCombatant()
	assert.NotNil(t, current)
	assert.Equal(t, "pc2", current.ID)
	assert.True(t, current.IsCurrent)

	for _, c := range m.Combatants() {
		if c.ID == "pc1" {
			assert.False(t, c.IsCurrent)
		}
	}
}

func TestCurrentCombatantNone(t *testing.T) {
	m := New(80)
	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 18, CurrentHP: 50, MaxHP: 60},
	})

	current := m.CurrentCombatant()
	assert.Nil(t, current)
}

func TestRenderEmpty(t *testing.T) {
	m := New(80)
	out := m.Render()
	assert.Empty(t, out)
}

func TestRenderWithCombatants(t *testing.T) {
	m := New(80)
	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 18, CurrentHP: 50, MaxHP: 60, IsPlayer: true, IsCurrent: true},
		{ID: "enemy1", Name: "Goblin", Initiative: 14, CurrentHP: 10, MaxHP: 10},
	})

	out := m.Render()
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "Fighter")
	assert.Contains(t, out, "Goblin")
	assert.Contains(t, out, "先攻顺序")
}

func TestRenderHPColors(t *testing.T) {
	m := New(80)
	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Healthy", Initiative: 18, CurrentHP: 50, MaxHP: 60, IsPlayer: true, IsCurrent: true},
	})
	out := m.Render()
	assert.Contains(t, out, "50/60")

	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Wounded", Initiative: 18, CurrentHP: 10, MaxHP: 60, IsPlayer: true, IsCurrent: true},
	})
	out = m.Render()
	assert.Contains(t, out, "10/60")
}

func TestRenderDeadCombatant(t *testing.T) {
	m := New(80)
	m.SetCombatants([]Combatant{
		{ID: "pc1", Name: "Dead", Initiative: 18, CurrentHP: 0, MaxHP: 60, IsPlayer: true, IsCurrent: true},
	})
	out := m.Render()
	assert.NotEmpty(t, out)
	assert.True(t, strings.Contains(out, "✗"))
}

func TestWidth(t *testing.T) {
	m := New(100)
	assert.Equal(t, 100, m.Width())

	m.SetWidth(120)
	assert.Equal(t, 120, m.Width())
}
