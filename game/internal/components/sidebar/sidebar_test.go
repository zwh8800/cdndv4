package sidebar

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNew(t *testing.T) {
	m := New(30, 20)
	if m.width != 30 {
		t.Fatalf("expected width 30, got %d", m.width)
	}
	if m.height != 20 {
		t.Fatalf("expected height 20, got %d", m.height)
	}
}

func TestSetTitleAndContent(t *testing.T) {
	m := New(30, 20)
	m.SetTitle("Inventory")
	m.SetContent("Sword\nShield\nPotion")
	if m.title != "Inventory" {
		t.Fatalf("expected title Inventory, got %s", m.title)
	}
	if m.content != "Sword\nShield\nPotion" {
		t.Fatalf("unexpected content: %s", m.content)
	}
}

func TestScrollDown(t *testing.T) {
	m := New(30, 20)
	m.SetContent("line1\nline2\nline3\nline4\nline5")
	m.ScrollDown()
	m.ScrollDown()
	if m.scrollOffset != 2 {
		t.Fatalf("expected scrollOffset 2, got %d", m.scrollOffset)
	}
}

func TestScrollUp(t *testing.T) {
	m := New(30, 20)
	m.scrollOffset = 3
	m.ScrollUp()
	if m.scrollOffset != 2 {
		t.Fatalf("expected scrollOffset 2, got %d", m.scrollOffset)
	}
}

func TestScrollUpAtZero(t *testing.T) {
	m := New(30, 20)
	m.ScrollUp()
	if m.scrollOffset != 0 {
		t.Fatalf("expected scrollOffset 0, got %d", m.scrollOffset)
	}
}

func TestUpdateWindowSize(t *testing.T) {
	m := New(30, 20)
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 30})
	if m.width != 50 {
		t.Fatalf("expected width 50, got %d", m.width)
	}
}

func TestRender(t *testing.T) {
	m := New(30, 10)
	m.SetTitle("Inventory")
	m.SetContent("Sword\nShield\nPotion")
	out := m.Render()
	if !strings.Contains(out, "Inventory") {
		t.Fatal("rendered output missing title")
	}
	if !strings.Contains(out, "Sword") {
		t.Fatal("rendered output missing content")
	}
}
