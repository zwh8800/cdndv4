package combat

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zwh8800/cdndv4/game/internal/components/actionbar"
	"github.com/zwh8800/cdndv4/game/internal/components/initiative"
	"github.com/zwh8800/cdndv4/game/internal/components/mapview"
)

func TestCombatGridCreation(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	assert.NotNil(t, grid)
	assert.Equal(t, 20, grid.GridWidth())
	assert.Equal(t, 15, grid.GridHeight())
}

func TestCombatGridAddCombatant(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 5, 7, true)

	combatants := grid.Combatants()
	assert.Len(t, combatants, 1)
	assert.Equal(t, "pc1", combatants[0].ID)
	assert.Equal(t, "Fighter", combatants[0].Name)
	assert.Equal(t, 5, combatants[0].X)
	assert.Equal(t, 7, combatants[0].Y)
	assert.True(t, combatants[0].IsPlayer)
	assert.True(t, combatants[0].IsAlive)
}

func TestCombatGridGetCombatantAt(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 5, 7, true)

	c := grid.GetCombatantAt(5, 7)
	assert.NotNil(t, c)
	assert.Equal(t, "pc1", c.ID)

	c = grid.GetCombatantAt(6, 7)
	assert.Nil(t, c)
}

func TestCombatGridMoveCombatant(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 5, 7, true)

	ok := grid.MoveCombatant("pc1", 6, 7)
	assert.True(t, ok)

	c := grid.GetCombatantByID("pc1")
	assert.NotNil(t, c)
	assert.Equal(t, 6, c.X)
	assert.Equal(t, 7, c.Y)
}

func TestCombatGridMoveCombatantInvalid(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 5, 7, true)

	ok := grid.MoveCombatant("pc1", 25, 7)
	assert.False(t, ok)

	ok = grid.MoveCombatant("pc1", -1, 7)
	assert.False(t, ok)

	ok = grid.MoveCombatant("nonexistent", 6, 7)
	assert.False(t, ok)
}

func TestCombatGridMoveCombatantBlocked(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 5, 7, true)
	grid.AddCombatant("pc2", "Wizard", 6, 7, true)

	ok := grid.MoveCombatant("pc1", 6, 7)
	assert.False(t, ok)
}

func TestCombatGridMoveRange(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 10, 7, true)

	moveRange := grid.CalculateMoveRange("pc1", 6)
	assert.NotEmpty(t, moveRange)

	found := false
	for _, p := range moveRange {
		if p.X == 16 && p.Y == 7 {
			found = true
			break
		}
	}
	assert.True(t, found, "should be able to reach (16,7) with speed 6")

	found = false
	for _, p := range moveRange {
		if p.X == 17 && p.Y == 7 {
			found = true
			break
		}
	}
	assert.False(t, found, "should not be able to reach (17,7) with speed 6")
}

func TestCombatGridAttackRange(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 10, 7, true)

	attackRange := grid.CalculateAttackRange("pc1", 5)
	assert.NotEmpty(t, attackRange)

	found := false
	for _, p := range attackRange {
		if p.X == 15 && p.Y == 7 {
			found = true
			break
		}
	}
	assert.True(t, found, "should be able to attack (15,7) with range 5")

	found = false
	for _, p := range attackRange {
		if p.X == 10 && p.Y == 7 {
			found = true
			break
		}
	}
	assert.False(t, found, "should not include own position")
}

func TestInitiativeOrdering(t *testing.T) {
	m := initiative.New(80)
	m.SetCombatants([]initiative.Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 10, CurrentHP: 50, MaxHP: 60, IsPlayer: true},
		{ID: "pc2", Name: "Wizard", Initiative: 18, CurrentHP: 30, MaxHP: 40, IsPlayer: true},
		{ID: "enemy1", Name: "Goblin", Initiative: 14, CurrentHP: 10, MaxHP: 10},
	})

	combatants := m.Combatants()
	assert.Len(t, combatants, 3)
	assert.Equal(t, 18, combatants[0].Initiative)
	assert.Equal(t, 14, combatants[1].Initiative)
	assert.Equal(t, 10, combatants[2].Initiative)
	assert.Equal(t, "Wizard", combatants[0].Name)
	assert.Equal(t, "Goblin", combatants[1].Name)
	assert.Equal(t, "Fighter", combatants[2].Name)
}

func TestInitiativeSetCurrent(t *testing.T) {
	m := initiative.New(80)
	m.SetCombatants([]initiative.Combatant{
		{ID: "pc1", Name: "Fighter", Initiative: 10, CurrentHP: 50, MaxHP: 60, IsPlayer: true},
		{ID: "pc2", Name: "Wizard", Initiative: 18, CurrentHP: 30, MaxHP: 40, IsPlayer: true},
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
}

func TestInitiativeRender(t *testing.T) {
	m := initiative.New(80)
	m.SetCombatants([]initiative.Combatant{
		{ID: "pc1", Name: "战士", Initiative: 18, CurrentHP: 50, MaxHP: 60, IsPlayer: true, IsCurrent: true},
		{ID: "enemy1", Name: "地精", Initiative: 14, CurrentHP: 10, MaxHP: 10},
	})

	out := m.Render()
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "战士")
	assert.Contains(t, out, "地精")
	assert.Contains(t, out, "先攻顺序")
}

func TestInitiativeRenderEmpty(t *testing.T) {
	m := initiative.New(80)
	out := m.Render()
	assert.Empty(t, out)
}

func TestActionMenuRender(t *testing.T) {
	am := actionbar.NewActionMenu(80)
	am.SetActions([]actionbar.Action{
		{ID: "attack", Label: "[A] 攻击", Available: true},
		{ID: "move", Label: "[M] 移动", Available: true},
		{ID: "spell", Label: "[S] 法术", Available: false},
	})

	out := am.Render()
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "攻击")
	assert.Contains(t, out, "移动")
	assert.Contains(t, out, "法术")
	assert.Contains(t, out, "行动")
}

func TestCombatGridRemoveCombatant(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 5, 7, true)

	grid.RemoveCombatant("pc1")
	c := grid.GetCombatantAt(5, 7)
	assert.Nil(t, c)

	c = grid.GetCombatantByID("pc1")
	assert.NotNil(t, c)
	assert.False(t, c.IsAlive)
}

func TestCombatGridDistance(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)

	d := grid.Distance(mapview.Point{0, 0}, mapview.Point{3, 4})
	assert.Equal(t, 7, d)

	d = grid.Distance(mapview.Point{5, 5}, mapview.Point{5, 5})
	assert.Equal(t, 0, d)
}

func TestCombatGridSetTile(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)

	grid.SetTile(5, 5, mapview.Tile{Type: mapview.Wall, Walkable: false})
	tile := grid.GetTile(5, 5)
	assert.Equal(t, mapview.Wall, tile.Type)
	assert.False(t, tile.Walkable)

	tile = grid.GetTile(6, 6)
	assert.Equal(t, mapview.Floor, tile.Type)
	assert.True(t, tile.Walkable)
}

func TestCombatGridMoveRangeWithWall(t *testing.T) {
	grid := mapview.NewCombatGrid(20, 15)
	grid.AddCombatant("pc1", "Fighter", 10, 7, true)

	grid.SetTile(11, 7, mapview.Tile{Type: mapview.Wall, Walkable: false})

	moveRange := grid.CalculateMoveRange("pc1", 6)
	assert.NotEmpty(t, moveRange)

	found := false
	for _, p := range moveRange {
		if p.X == 11 && p.Y == 7 {
			found = true
			break
		}
	}
	assert.False(t, found, "should not be able to move into wall")

	found = false
	for _, p := range moveRange {
		if p.X == 12 && p.Y == 7 {
			found = true
			break
		}
	}
	assert.True(t, found, "should be able to move around wall")
}
