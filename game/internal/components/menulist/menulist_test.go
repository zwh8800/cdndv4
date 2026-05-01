package menulist

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNew(t *testing.T) {
	m := New("Actions", 40)
	if m.title != "Actions" {
		t.Fatalf("expected title Actions, got %s", m.title)
	}
	if m.width != 40 {
		t.Fatalf("expected width 40, got %d", m.width)
	}
}

func TestSetItems(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
		{ID: "defend", Label: "Defend"},
		{ID: "flee", Label: "Flee", Disabled: true},
	}
	m.SetItems(items)
	if len(m.items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(m.items))
	}
}

func TestSelected(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
		{ID: "defend", Label: "Defend"},
	}
	m.SetItems(items)
	sel := m.Selected()
	if sel.ID != "attack" {
		t.Fatalf("expected selected ID attack, got %s", sel.ID)
	}
}

func TestMoveDown(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
		{ID: "defend", Label: "Defend"},
		{ID: "flee", Label: "Flee"},
	}
	m.SetItems(items)
	m.MoveDown()
	if m.Cursor() != 1 {
		t.Fatalf("expected cursor 1, got %d", m.Cursor())
	}
	sel := m.Selected()
	if sel.ID != "defend" {
		t.Fatalf("expected selected ID defend, got %s", sel.ID)
	}
}

func TestMoveUp(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
		{ID: "defend", Label: "Defend"},
	}
	m.SetItems(items)
	m.MoveDown()
	m.MoveUp()
	if m.Cursor() != 0 {
		t.Fatalf("expected cursor 0, got %d", m.Cursor())
	}
}

func TestMoveUpAtTop(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
	}
	m.SetItems(items)
	m.MoveUp()
	if m.Cursor() != 0 {
		t.Fatalf("expected cursor 0, got %d", m.Cursor())
	}
}

func TestMoveDownAtBottom(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
	}
	m.SetItems(items)
	m.MoveDown()
	if m.Cursor() != 0 {
		t.Fatalf("expected cursor 0, got %d", m.Cursor())
	}
}

func TestUpdateKeyPress(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
		{ID: "defend", Label: "Defend"},
	}
	m.SetItems(items)
	m.Update(tea.KeyPressMsg{Code: 'j'})
	if m.Cursor() != 1 {
		t.Fatalf("expected cursor 1 after 'j', got %d", m.Cursor())
	}
}

func TestRender(t *testing.T) {
	m := New("Actions", 40)
	items := []Item{
		{ID: "attack", Label: "Attack"},
		{ID: "defend", Label: "Defend"},
	}
	m.SetItems(items)
	out := m.Render()
	if !strings.Contains(out, "Actions") {
		t.Fatal("rendered output missing title")
	}
	if !strings.Contains(out, "Attack") {
		t.Fatal("rendered output missing Attack")
	}
}
