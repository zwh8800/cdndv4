package state

import (
	tea "charm.land/bubbletea/v2"
)

type Machine struct {
	current  ScreenState
	screens  map[ScreenState]Screen
	width    int
	height   int
}

func NewMachine() *Machine {
	return &Machine{
		screens: make(map[ScreenState]Screen),
	}
}

func (m *Machine) Register(state ScreenState, screen Screen) {
	m.screens[state] = screen
}

func (m *Machine) SwitchTo(state ScreenState) tea.Cmd {
	m.current = state
	if screen, ok := m.screens[state]; ok {
		return screen.Init()
	}
	return nil
}

func (m *Machine) Current() ScreenState {
	return m.current
}

func (m *Machine) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		for _, screen := range m.screens {
			screen.Update(msg)
		}
		return nil
	}

	if screen, ok := m.screens[m.current]; ok {
		_, cmd := screen.Update(msg)
		return cmd
	}
	return nil
}

func (m *Machine) View() string {
	if screen, ok := m.screens[m.current]; ok {
		return screen.View()
	}
	return ""
}

func (m *Machine) Width() int {
	return m.width
}

func (m *Machine) Height() int {
	return m.height
}
