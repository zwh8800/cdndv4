package toast

import (
	"testing"
)

func TestNew(t *testing.T) {
	m := New(40)
	if m.width != 40 {
		t.Fatalf("expected width 40, got %d", m.width)
	}
	if m.ActiveCount() != 0 {
		t.Fatalf("expected 0 toasts, got %d", m.ActiveCount())
	}
}

func TestShow(t *testing.T) {
	m := New(40)
	m.Show("Hello", ToastInfo, 3)
	if m.ActiveCount() != 1 {
		t.Fatalf("expected 1 toast, got %d", m.ActiveCount())
	}
}

func TestExpiry(t *testing.T) {
	m := New(40)
	m.Show("Hello", ToastInfo, 2)

	m.Update(TickMsg{})
	if m.ActiveCount() != 1 {
		t.Fatalf("expected 1 toast after 1 tick, got %d", m.ActiveCount())
	}

	m.Update(TickMsg{})
	if m.ActiveCount() != 0 {
		t.Fatalf("expected 0 toasts after 2 ticks, got %d", m.ActiveCount())
	}
}

func TestMultipleToasts(t *testing.T) {
	m := New(40)
	m.Show("First", ToastInfo, 3)
	m.Show("Second", ToastSuccess, 2)
	m.Show("Third", ToastError, 1)

	if m.ActiveCount() != 3 {
		t.Fatalf("expected 3 toasts, got %d", m.ActiveCount())
	}

	m.Update(TickMsg{})
	if m.ActiveCount() != 2 {
		t.Fatalf("expected 2 toasts after 1 tick, got %d", m.ActiveCount())
	}

	m.Update(TickMsg{})
	if m.ActiveCount() != 1 {
		t.Fatalf("expected 1 toast after 2 ticks, got %d", m.ActiveCount())
	}

	m.Update(TickMsg{})
	if m.ActiveCount() != 0 {
		t.Fatalf("expected 0 toasts after 3 ticks, got %d", m.ActiveCount())
	}
}

func TestRenderEmpty(t *testing.T) {
	m := New(40)
	out := m.Render()
	if out != "" {
		t.Fatal("expected empty render with no toasts")
	}
}

func TestRenderWithToasts(t *testing.T) {
	m := New(40)
	m.Show("Test message", ToastInfo, 3)
	out := m.Render()
	if out == "" {
		t.Fatal("expected non-empty render with toast")
	}
}

func TestUpdateReturnsTickCmd(t *testing.T) {
	m := New(40)
	m.Show("Test", ToastInfo, 3)
	cmd := m.Update(TickMsg{})
	if cmd == nil {
		t.Fatal("expected non-nil cmd when toasts remain")
	}
}

func TestUpdateReturnsNilWhenEmpty(t *testing.T) {
	m := New(40)
	cmd := m.Update(TickMsg{})
	if cmd != nil {
		t.Fatal("expected nil cmd when no toasts")
	}
}
