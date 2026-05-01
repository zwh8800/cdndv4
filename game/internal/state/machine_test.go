package state

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

type mockScreen struct {
	initCalled bool
	lastMsg    tea.Msg
	width      int
	height     int
	viewText   string
}

func newMockScreen(viewText string) *mockScreen {
	return &mockScreen{viewText: viewText}
}

func (m *mockScreen) Init() tea.Cmd {
	m.initCalled = true
	return nil
}

func (m *mockScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	m.lastMsg = msg
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m *mockScreen) View() string {
	return m.viewText
}

func TestMachineRegisterAndSwitchTo(t *testing.T) {
	m := NewMachine()
	title := newMockScreen("title")
	load := newMockScreen("load")

	m.Register(Title, title)
	m.Register(LoadGame, load)

	if m.Current() != Title {
		t.Fatalf("initial current = %v, want Title", m.Current())
	}

	m.SwitchTo(LoadGame)
	if m.Current() != LoadGame {
		t.Fatalf("after SwitchTo, current = %v, want LoadGame", m.Current())
	}
	if !load.initCalled {
		t.Fatal("SwitchTo should call Init on the target screen")
	}
}

func TestMachineViewDelegates(t *testing.T) {
	m := NewMachine()
	title := newMockScreen("Title Screen")
	m.Register(Title, title)

	if got := m.View(); got != "Title Screen" {
		t.Errorf("View() = %q, want %q", got, "Title Screen")
	}

	m.Register(LoadGame, newMockScreen("Load Screen"))
	m.SwitchTo(LoadGame)
	if got := m.View(); got != "Load Screen" {
		t.Errorf("View() after switch = %q, want %q", got, "Load Screen")
	}
}

func TestMachineWindowSizePropagation(t *testing.T) {
	m := NewMachine()
	title := newMockScreen("title")
	load := newMockScreen("load")
	m.Register(Title, title)
	m.Register(LoadGame, load)

	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	if title.width != 120 || title.height != 40 {
		t.Errorf("title screen: got size %dx%d, want 120x40", title.width, title.height)
	}
	if load.width != 120 || load.height != 40 {
		t.Errorf("load screen: got size %dx%d, want 120x40", load.width, load.height)
	}
	if m.Width() != 120 || m.Height() != 40 {
		t.Errorf("machine: got size %dx%d, want 120x40", m.Width(), m.Height())
	}
}

func TestMachineUpdateDelegates(t *testing.T) {
	m := NewMachine()
	title := newMockScreen("title")
	m.Register(Title, title)

	type customMsg string
	msg := customMsg("hello")
	m.Update(msg)

	if title.lastMsg != msg {
		t.Error("Update should delegate to current screen")
	}
}

func TestMachineViewUnregistered(t *testing.T) {
	m := NewMachine()
	if got := m.View(); got != "" {
		t.Errorf("View() with no screens = %q, want empty", got)
	}
}
