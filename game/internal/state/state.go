package state

import (
	tea "charm.land/bubbletea/v2"
)

type ScreenState uint8

const (
	Title ScreenState = iota
	LoadGame
	CharCreate
	Exploration
	Combat
	Inventory
	QuestLog
	Rest
	Dialog
)

func (s ScreenState) String() string {
	switch s {
	case Title:
		return "Title"
	case LoadGame:
		return "LoadGame"
	case CharCreate:
		return "CharCreate"
	case Exploration:
		return "Exploration"
	case Combat:
		return "Combat"
	case Inventory:
		return "Inventory"
	case QuestLog:
		return "QuestLog"
	case Rest:
		return "Rest"
	case Dialog:
		return "Dialog"
	default:
		return "Unknown"
	}
}

type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Screen, tea.Cmd)
	View() string
}
