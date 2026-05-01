package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/model"
)

func TestGameContextAddAndGetNarrative(t *testing.T) {
	gc := NewGameContext(model.NewID(), 80, 24)

	gc.AddNarrative(NarrativeSystem, "Game started")
	gc.AddNarrative(NarrativeCombat, "Goblin attacks!")
	gc.AddNarrative(NarrativeDice, "Rolled 18 on attack")

	assert.Len(t, gc.NarrativeLog, 3)

	recent := gc.GetRecentNarrative(2)
	assert.Len(t, recent, 2)
	assert.Equal(t, "Goblin attacks!", recent[0].Text)
	assert.Equal(t, NarrativeCombat, recent[0].EntryType)
	assert.Equal(t, "Rolled 18 on attack", recent[1].Text)
	assert.Equal(t, NarrativeDice, recent[1].EntryType)
}

func TestGameContextGetRecentNarrativeExceedsLength(t *testing.T) {
	gc := NewGameContext(model.NewID(), 120, 40)

	gc.AddNarrative(NarrativeSystem, "First")
	gc.AddNarrative(NarrativeDialog, "Hello traveler")

	recent := gc.GetRecentNarrative(10)
	assert.Len(t, recent, 2)
	assert.Equal(t, "First", recent[0].Text)
	assert.Equal(t, NarrativeSystem, recent[0].EntryType)
	assert.Equal(t, "Hello traveler", recent[1].Text)
	assert.Equal(t, NarrativeDialog, recent[1].EntryType)
}

func TestGameContextGetRecentNarrativeEmpty(t *testing.T) {
	gc := NewGameContext(model.NewID(), 80, 24)

	recent := gc.GetRecentNarrative(5)
	assert.Len(t, recent, 0)
}

func TestGameContextFields(t *testing.T) {
	gameID := model.NewID()
	partyID := model.NewID()
	sceneID := model.NewID()

	gc := NewGameContext(gameID, 100, 50)
	gc.PartyIDs = append(gc.PartyIDs, partyID)
	gc.CurrentSceneID = sceneID

	assert.Equal(t, gameID, gc.GameID)
	assert.Len(t, gc.PartyIDs, 1)
	assert.Equal(t, partyID, gc.PartyIDs[0])
	assert.Equal(t, sceneID, gc.CurrentSceneID)
	assert.Equal(t, 100, gc.Width)
	assert.Equal(t, 50, gc.Height)
	assert.Empty(t, gc.CurrentCombatID)
}
