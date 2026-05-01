package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStubDMImplementsInterface(t *testing.T) {
	var _ DMInterface = &StubDM{}
}

func TestStubDMNarrate(t *testing.T) {
	dm := NewStubDM()
	result := dm.Narrate("dragon appears")
	assert.Contains(t, result, "dragon appears")
	assert.Contains(t, result, "[DM]")
}

func TestStubDMHandlePlayerAction(t *testing.T) {
	dm := NewStubDM()
	result := dm.HandlePlayerAction("open the chest")
	assert.Contains(t, result, "open the chest")
	assert.Contains(t, result, "[DM]")
}

func TestStubDMGenerateEncounter(t *testing.T) {
	dm := NewStubDM()
	result := dm.GenerateEncounter("dark cave")
	assert.Contains(t, result, "dark cave")
	assert.Contains(t, result, "[DM]")
}
