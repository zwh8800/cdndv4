package dialogbox

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNew(t *testing.T) {
	m := New(50)
	if m.width != 50 {
		t.Fatalf("expected width 50, got %d", m.width)
	}
	if m.IsVisible() {
		t.Fatal("expected not visible initially")
	}
}

func TestShowHide(t *testing.T) {
	m := New(50)
	m.Show("Confirm", "Are you sure?", []string{"Yes", "No"})
	if !m.IsVisible() {
		t.Fatal("expected visible after Show")
	}
	m.Hide()
	if m.IsVisible() {
		t.Fatal("expected not visible after Hide")
	}
}

func TestSelected(t *testing.T) {
	m := New(50)
	m.Show("Confirm", "Are you sure?", []string{"Yes", "No"})
	if m.Selected() != "Yes" {
		t.Fatalf("expected selected Yes, got %s", m.Selected())
	}
}

func TestNavigateButtons(t *testing.T) {
	m := New(50)
	m.Show("Confirm", "Are you sure?", []string{"Yes", "No", "Cancel"})

	m.Update(tea.KeyPressMsg{Code: 'l'})
	if m.Selected() != "No" {
		t.Fatalf("expected selected No, got %s", m.Selected())
	}

	m.Update(tea.KeyPressMsg{Code: 'l'})
	if m.Selected() != "Cancel" {
		t.Fatalf("expected selected Cancel, got %s", m.Selected())
	}

	m.Update(tea.KeyPressMsg{Code: 'h'})
	if m.Selected() != "No" {
		t.Fatalf("expected selected No, got %s", m.Selected())
	}
}

func TestNavigateAtBoundaries(t *testing.T) {
	m := New(50)
	m.Show("Confirm", "Are you sure?", []string{"Yes", "No"})

	m.Update(tea.KeyPressMsg{Code: 'h'})
	if m.Selected() != "Yes" {
		t.Fatalf("expected selected Yes at left boundary, got %s", m.Selected())
	}

	m.Update(tea.KeyPressMsg{Code: 'l'})
	m.Update(tea.KeyPressMsg{Code: 'l'})
	if m.Selected() != "No" {
		t.Fatalf("expected selected No at right boundary, got %s", m.Selected())
	}
}

func TestEnterReturnsResult(t *testing.T) {
	m := New(50)
	m.Show("Confirm", "Are you sure?", []string{"Yes", "No"})
	cmd := m.Update(tea.KeyPressMsg{Code: '\r'})
	if cmd == nil {
		t.Fatal("expected non-nil cmd on enter")
	}
	msg := cmd()
	result, ok := msg.(DialogResultMsg)
	if !ok {
		t.Fatalf("expected DialogResultMsg, got %T", msg)
	}
	if result.Button != "Yes" {
		t.Fatalf("expected button Yes, got %s", result.Button)
	}
}

func TestUpdateWhenHidden(t *testing.T) {
	m := New(50)
	cmd := m.Update(tea.KeyPressMsg{Code: 'l'})
	if cmd != nil {
		t.Fatal("expected nil cmd when hidden")
	}
}

func TestRenderWhenHidden(t *testing.T) {
	m := New(50)
	out := m.Render()
	if out != "" {
		t.Fatal("expected empty render when hidden")
	}
}

func TestRenderWhenVisible(t *testing.T) {
	m := New(50)
	m.Show("Confirm", "Are you sure?", []string{"Yes", "No"})
	out := m.Render()
	if out == "" {
		t.Fatal("expected non-empty render when visible")
	}
}
