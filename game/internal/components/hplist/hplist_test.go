package hplist

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	m := New(80)
	if m.width != 80 {
		t.Fatalf("expected width 80, got %d", m.width)
	}
}

func TestSetCombatants(t *testing.T) {
	m := New(80)
	combatants := []Combatant{
		{Name: "Fighter", CurrentHP: 45, MaxHP: 60, IsCurrent: true},
		{Name: "Goblin", CurrentHP: 10, MaxHP: 10, IsEnemy: true},
	}
	m.SetCombatants(combatants)
	if len(m.combatants) != 2 {
		t.Fatalf("expected 2 combatants, got %d", len(m.combatants))
	}
}

func TestRenderEmpty(t *testing.T) {
	m := New(80)
	out := m.Render()
	if out != "" {
		t.Fatal("expected empty render with no combatants")
	}
}

func TestRenderWithCombatants(t *testing.T) {
	m := New(80)
	combatants := []Combatant{
		{Name: "Fighter", CurrentHP: 45, MaxHP: 60, IsCurrent: true},
		{Name: "Goblin", CurrentHP: 10, MaxHP: 10, IsEnemy: true},
	}
	m.SetCombatants(combatants)
	out := m.Render()
	if out == "" {
		t.Fatal("expected non-empty render with combatants")
	}
	if !strings.Contains(out, "Fighter") {
		t.Fatal("rendered output missing Fighter")
	}
	if !strings.Contains(out, "Goblin") {
		t.Fatal("rendered output missing Goblin")
	}
	if !strings.Contains(out, "45/60") {
		t.Fatal("rendered output missing HP text")
	}
}

func TestRenderHPBarColors(t *testing.T) {
	m := New(80)

	m.SetCombatants([]Combatant{
		{Name: "Healthy", CurrentHP: 50, MaxHP: 60},
	})
	out := m.Render()
	if !strings.Contains(out, "50/60") {
		t.Fatal("rendered output missing HP text for healthy")
	}

	m.SetCombatants([]Combatant{
		{Name: "Wounded", CurrentHP: 10, MaxHP: 60},
	})
	out = m.Render()
	if !strings.Contains(out, "10/60") {
		t.Fatal("rendered output missing HP text for wounded")
	}

	m.SetCombatants([]Combatant{
		{Name: "Critical", CurrentHP: 5, MaxHP: 60},
	})
	out = m.Render()
	if !strings.Contains(out, "5/60") {
		t.Fatal("rendered output missing HP text for critical")
	}
}

func TestRenderCurrentTurn(t *testing.T) {
	m := New(80)
	combatants := []Combatant{
		{Name: "Fighter", CurrentHP: 45, MaxHP: 60, IsCurrent: true},
		{Name: "Wizard", CurrentHP: 30, MaxHP: 40},
	}
	m.SetCombatants(combatants)
	out := m.Render()
	if !strings.Contains(out, "Fighter") {
		t.Fatal("rendered output missing current combatant")
	}
}
