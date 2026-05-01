package engine

import (
	"time"

	"github.com/zwh8800/cdndv4/dnd-core/pkg/model"
)

type NarrativeType int

const (
	NarrativeSystem NarrativeType = iota
	NarrativeCombat
	NarrativeDialog
	NarrativeDice
)

type NarrativeEntry struct {
	Timestamp time.Time
	Text      string
	EntryType NarrativeType
}

type GameContext struct {
	GameID         model.ID
	PartyIDs       []model.ID
	CurrentSceneID model.ID
	CurrentCombatID model.ID
	NarrativeLog   []NarrativeEntry
	Width          int
	Height         int
}

func NewGameContext(gameID model.ID, width, height int) *GameContext {
	return &GameContext{
		GameID:       gameID,
		PartyIDs:     make([]model.ID, 0),
		NarrativeLog: make([]NarrativeEntry, 0),
		Width:        width,
		Height:       height,
	}
}

func (gc *GameContext) AddNarrative(entryType NarrativeType, text string) {
	gc.NarrativeLog = append(gc.NarrativeLog, NarrativeEntry{
		Timestamp: time.Now(),
		Text:      text,
		EntryType: entryType,
	})
}

func (gc *GameContext) GetRecentNarrative(n int) []NarrativeEntry {
	total := len(gc.NarrativeLog)
	if n >= total {
		result := make([]NarrativeEntry, total)
		copy(result, gc.NarrativeLog)
		return result
	}
	result := make([]NarrativeEntry, n)
	copy(result, gc.NarrativeLog[total-n:])
	return result
}
