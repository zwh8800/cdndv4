package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/engine"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/model"
)

func newTestAdapter(t *testing.T) *Adapter {
	t.Helper()
	a, err := New(engine.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(func() { a.Close() })
	return a
}

func TestAdapterCreateAndListGames(t *testing.T) {
	a := newTestAdapter(t)

	id1, err := a.CreateGame("Game One")
	require.NoError(t, err)
	assert.True(t, id1.IsValid())

	id2, err := a.CreateGame("Game Two")
	require.NoError(t, err)
	assert.True(t, id2.IsValid())

	games, err := a.ListGames()
	require.NoError(t, err)
	assert.Len(t, games, 2)

	names := map[string]bool{}
	for _, g := range games {
		names[g.Name] = true
	}
	assert.True(t, names["Game One"])
	assert.True(t, names["Game Two"])
}

func TestAdapterCreatePCAndGetActor(t *testing.T) {
	a := newTestAdapter(t)

	gameID, err := a.CreateGame("PC Test")
	require.NoError(t, err)

	pcID, err := a.CreatePC(gameID, "Aragorn", "人类", "战士", model.AbilityScores{
		Strength:     16,
		Dexterity:    14,
		Constitution: 14,
		Intelligence: 10,
		Wisdom:       12,
		Charisma:     10,
	})
	require.NoError(t, err)
	assert.True(t, pcID.IsValid())

	actor, err := a.GetActor(gameID, pcID)
	require.NoError(t, err)
	assert.Equal(t, "Aragorn", actor.Name)
	assert.Equal(t, model.ActorTypePC, actor.Type)

	pc, err := a.GetPC(gameID, pcID)
	require.NoError(t, err)
	assert.Equal(t, "Aragorn", pc.Name)
	assert.Equal(t, "人类", pc.Race)
	assert.Equal(t, 1, pc.TotalLevel)
}

func TestAdapterSceneOperations(t *testing.T) {
	a := newTestAdapter(t)

	gameID, err := a.CreateGame("Scene Test")
	require.NoError(t, err)

	sceneID, err := a.CreateScene(gameID, "Tavern", "A cozy tavern", model.SceneTypeIndoor)
	require.NoError(t, err)
	assert.True(t, sceneID.IsValid())

	err = a.SetCurrentScene(gameID, sceneID)
	require.NoError(t, err)

	scene, err := a.GetCurrentScene(gameID)
	require.NoError(t, err)
	assert.Equal(t, "Tavern", scene.Name)
}

func TestAdapterPhaseOperations(t *testing.T) {
	a := newTestAdapter(t)

	gameID, err := a.CreateGame("Phase Test")
	require.NoError(t, err)

	phase, err := a.GetPhase(gameID)
	require.NoError(t, err)
	assert.Equal(t, model.PhaseCharacterCreation, phase)

	_, err = a.SetPhase(gameID, model.PhaseExploration, "ready to explore")
	require.NoError(t, err)

	phase, err = a.GetPhase(gameID)
	require.NoError(t, err)
	assert.Equal(t, model.PhaseExploration, phase)
}
