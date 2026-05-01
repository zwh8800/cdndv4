package state

import (
	"testing"
)

func TestScreenStateString(t *testing.T) {
	tests := []struct {
		state    ScreenState
		expected string
	}{
		{Title, "Title"},
		{LoadGame, "LoadGame"},
		{CharCreate, "CharCreate"},
		{Exploration, "Exploration"},
		{Combat, "Combat"},
		{Inventory, "Inventory"},
		{QuestLog, "QuestLog"},
		{Rest, "Rest"},
		{Dialog, "Dialog"},
		{ScreenState(255), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.state.String(); got != tt.expected {
			t.Errorf("ScreenState(%d).String() = %q, want %q", tt.state, got, tt.expected)
		}
	}
}

func TestScreenStateValues(t *testing.T) {
	if Title != 0 {
		t.Errorf("Title = %d, want 0", Title)
	}
	if LoadGame != 1 {
		t.Errorf("LoadGame = %d, want 1", LoadGame)
	}
	if Dialog != 8 {
		t.Errorf("Dialog = %d, want 8", Dialog)
	}
}
