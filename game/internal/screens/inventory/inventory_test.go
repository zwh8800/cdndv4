package inventory

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
)

func TestNew(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	if m == nil {
		t.Fatal("New returned nil")
	}
	if m.width != 120 {
		t.Fatalf("expected width 120, got %d", m.width)
	}
	if m.height != 40 {
		t.Fatalf("expected height 40, got %d", m.height)
	}
	if len(m.items) == 0 {
		t.Fatal("expected mock items, got empty")
	}
}

func TestInit(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	cmd := m.Init()
	if cmd != nil {
		t.Fatal("Init should return nil cmd")
	}
}

func TestView(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	v := m.View()
	if v == "" {
		t.Fatal("View returned empty string")
	}
}

func TestViewContainsTabs(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	v := m.View()
	for _, expected := range []string{"[1]", "[2]", "[3]", "[4]", "[5]"} {
		if !contains(v, expected) {
			t.Fatalf("View missing tab %s", expected)
		}
	}
}

func TestViewContainsItems(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	v := m.View()
	if !contains(v, "长剑") {
		t.Fatal("View missing Longsword item")
	}
}

func TestViewContainsStatusBar(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	v := m.View()
	if !contains(v, "[E] 装备") {
		t.Fatal("View missing equip action in status bar")
	}
	if !contains(v, "[B] 返回") {
		t.Fatal("View missing back action in status bar")
	}
}

func TestUpdateWindowSize(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)
	msg := tea.WindowSizeMsg{Width: 100, Height: 30}
	result, _ := m.Update(msg)
	if result == nil {
		t.Fatal("Update should return screen")
	}
}

func TestTabSwitching(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	if m.ActiveTab() != tabAll {
		t.Fatalf("expected tabAll, got %d", m.ActiveTab())
	}

	m.Update(tea.KeyPressMsg{Code: '2'})
	if m.ActiveTab() != tabWeapons {
		t.Fatalf("expected tabWeapons after pressing 2, got %d", m.ActiveTab())
	}

	m.Update(tea.KeyPressMsg{Code: '3'})
	if m.ActiveTab() != tabArmor {
		t.Fatalf("expected tabArmor after pressing 3, got %d", m.ActiveTab())
	}

	m.Update(tea.KeyPressMsg{Code: '4'})
	if m.ActiveTab() != tabConsumables {
		t.Fatalf("expected tabConsumables after pressing 4, got %d", m.ActiveTab())
	}

	m.Update(tea.KeyPressMsg{Code: '5'})
	if m.ActiveTab() != tabMagic {
		t.Fatalf("expected tabMagic after pressing 5, got %d", m.ActiveTab())
	}

	m.Update(tea.KeyPressMsg{Code: '1'})
	if m.ActiveTab() != tabAll {
		t.Fatalf("expected tabAll after pressing 1, got %d", m.ActiveTab())
	}
}

func TestTabFiltering(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: '2'})
	filtered := m.filteredItems()
	for _, item := range filtered {
		if item.Type != "武器" {
			t.Fatalf("expected weapon type in weapons tab, got %s", item.Type)
		}
	}

	m.Update(tea.KeyPressMsg{Code: '3'})
	filtered = m.filteredItems()
	for _, item := range filtered {
		if item.Type != "护甲" {
			t.Fatalf("expected armor type in armor tab, got %s", item.Type)
		}
	}
}

func TestItemSelection(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	initial := m.menuList.Cursor()
	m.Update(tea.KeyPressMsg{Code: 'j'})
	afterDown := m.menuList.Cursor()
	if afterDown != initial+1 {
		t.Fatalf("expected cursor to move down: initial=%d, after=%d", initial, afterDown)
	}

	m.Update(tea.KeyPressMsg{Code: 'k'})
	afterUp := m.menuList.Cursor()
	if afterUp != initial {
		t.Fatalf("expected cursor to move back up: initial=%d, after=%d", initial, afterUp)
	}
}

func TestItemSelectionArrowKeys(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	initial := m.menuList.Cursor()
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	afterDown := m.menuList.Cursor()
	if afterDown != initial+1 {
		t.Fatalf("expected cursor to move down with arrow: initial=%d, after=%d", initial, afterDown)
	}

	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	afterUp := m.menuList.Cursor()
	if afterUp != initial {
		t.Fatalf("expected cursor to move back up with arrow: initial=%d, after=%d", initial, afterUp)
	}
}

func TestEquipItem(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	m.Update(tea.KeyPressMsg{Code: 'j'})

	found := false
	for _, item := range m.Items() {
		if item.ID == "3" && item.Type == "消耗品" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Healing Potion in items")
	}

	m.Update(tea.KeyPressMsg{Code: 'e'})
}

func TestUnequipItem(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	equipped := false
	for _, item := range m.Items() {
		if item.ID == "1" && item.Equipped {
			equipped = true
			break
		}
	}
	if !equipped {
		t.Fatal("expected Longsword to be equipped initially")
	}

	m.Update(tea.KeyPressMsg{Code: 'u'})

	unequipped := true
	for _, item := range m.Items() {
		if item.ID == "1" && item.Equipped {
			unequipped = false
			break
		}
	}
	if !unequipped {
		t.Fatal("expected Longsword to be unequipped after pressing u")
	}
}

func TestDropItem(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	initialCount := len(m.Items())

	m.Update(tea.KeyPressMsg{Code: 'd'})

	if len(m.Items()) != initialCount-1 {
		t.Fatalf("expected item count to decrease: initial=%d, after=%d", initialCount, len(m.Items()))
	}
}

func TestDropItemQuantity(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'j'})
	m.Update(tea.KeyPressMsg{Code: 'j'})

	var potionQty int
	for _, item := range m.Items() {
		if item.ID == "3" {
			potionQty = item.Quantity
			break
		}
	}
	if potionQty != 3 {
		t.Fatalf("expected Healing Potion quantity 3, got %d", potionQty)
	}

	m.Update(tea.KeyPressMsg{Code: 'd'})

	var newQty int
	for _, item := range m.Items() {
		if item.ID == "3" {
			newQty = item.Quantity
			break
		}
	}
	if newQty != 2 {
		t.Fatalf("expected Healing Potion quantity 2 after drop, got %d", newQty)
	}
}

func TestToggleCharSheet(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	if m.ShowCharSheet() {
		t.Fatal("expected char sheet to be hidden initially")
	}

	m.Update(tea.KeyPressMsg{Code: 'c'})
	if !m.ShowCharSheet() {
		t.Fatal("expected char sheet to be visible after pressing c")
	}

	m.Update(tea.KeyPressMsg{Code: 'c'})
	if m.ShowCharSheet() {
		t.Fatal("expected char sheet to be hidden after pressing c again")
	}
}

func TestCharSheetInView(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	m.Update(tea.KeyPressMsg{Code: 'c'})
	v := m.View()

	if !contains(v, "奥尔德里克·索恩希尔德") {
		t.Fatal("View missing character name in char sheet mode")
	}
	if !contains(v, "属性值") {
		t.Fatal("View missing Ability Scores section")
	}
	if !contains(v, "战斗") {
		t.Fatal("View missing Combat section")
	}
	if !contains(v, "技能") {
		t.Fatal("View missing Skills section")
	}
	if !contains(v, "法术位") {
		t.Fatal("View missing Spell Slots section")
	}
}

func TestBackToExploration(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'b'})
	if cmd == nil {
		t.Fatal("expected cmd for back navigation")
	}

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	if !ok {
		t.Fatalf("expected SwitchToMsg, got %T", msg)
	}
	if switchMsg.State != state.Exploration {
		t.Fatalf("expected Exploration state, got %d", switchMsg.State)
	}
}

func TestEscBackToExploration(t *testing.T) {
	gc := engine.NewGameContext("test", 120, 40)
	m := New(nil, gc, 120, 40)

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("expected cmd for esc navigation")
	}

	msg := cmd()
	switchMsg, ok := msg.(state.SwitchToMsg)
	if !ok {
		t.Fatalf("expected SwitchToMsg, got %T", msg)
	}
	if switchMsg.State != state.Exploration {
		t.Fatalf("expected Exploration state, got %d", switchMsg.State)
	}
}

func TestFilterByType(t *testing.T) {
	items := []InventoryItem{
		{ID: "1", Type: "武器"},
		{ID: "2", Type: "护甲"},
		{ID: "3", Type: "武器"},
	}

	weapons := filterByType(items, "武器")
	if len(weapons) != 2 {
		t.Fatalf("expected 2 weapons, got %d", len(weapons))
	}

	armor := filterByType(items, "护甲")
	if len(armor) != 1 {
		t.Fatalf("expected 1 armor, got %d", len(armor))
	}

	consumables := filterByType(items, "消耗品")
	if len(consumables) != 0 {
		t.Fatalf("expected 0 consumables, got %d", len(consumables))
	}
}

func TestAbilityModifier(t *testing.T) {
	tests := []struct {
		score    int
		expected int
	}{
		{10, 0},
		{8, -1},
		{16, 3},
		{20, 5},
		{1, -5},
	}
	for _, tt := range tests {
		mod := abilityModifier(tt.score)
		if mod != tt.expected {
			t.Fatalf("abilityModifier(%d) = %d, want %d", tt.score, mod, tt.expected)
		}
	}
}

func TestMockItemsNotEmpty(t *testing.T) {
	items := mockItems()
	if len(items) == 0 {
		t.Fatal("mockItems returned empty")
	}
	for _, item := range items {
		if item.ID == "" {
			t.Fatal("mock item has empty ID")
		}
		if item.Name == "" {
			t.Fatal("mock item has empty Name")
		}
	}
}

func TestMockCharacterSheet(t *testing.T) {
	cs := mockCharacterSheet()
	if cs.Name == "" {
		t.Fatal("mock char sheet has empty name")
	}
	if cs.Level == 0 {
		t.Fatal("mock char sheet has zero level")
	}
	if len(cs.AbilityScores) == 0 {
		t.Fatal("mock char sheet has no ability scores")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
