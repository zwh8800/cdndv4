package save

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	return NewManagerWithDir(t.TempDir())
}

func TestSaveLoadRoundtrip(t *testing.T) {
	m := newTestManager(t)
	data := []byte(`{"game":"test","level":5}`)

	err := m.Save(1, "Test Save", data)
	require.NoError(t, err)

	loaded, err := m.Load(1)
	require.NoError(t, err)
	assert.Equal(t, data, loaded)
}

func TestListSlots(t *testing.T) {
	m := newTestManager(t)

	err := m.Save(1, "Save One", []byte(`{"a":1}`))
	require.NoError(t, err)
	err = m.Save(2, "Save Two", []byte(`{"b":2}`))
	require.NoError(t, err)

	slots, err := m.ListSlots()
	require.NoError(t, err)
	assert.Len(t, slots, 2)
	assert.Equal(t, 1, slots[0].ID)
	assert.Equal(t, "Save One", slots[0].Name)
	assert.Equal(t, 2, slots[1].ID)
	assert.Equal(t, "Save Two", slots[1].Name)
}

func TestDelete(t *testing.T) {
	m := newTestManager(t)

	err := m.Save(1, "To Delete", []byte(`{}`))
	require.NoError(t, err)

	slots, err := m.ListSlots()
	require.NoError(t, err)
	assert.Len(t, slots, 1)

	err = m.Delete(1)
	require.NoError(t, err)

	slots, err = m.ListSlots()
	require.NoError(t, err)
	assert.Len(t, slots, 0)
}

func TestLoadNonExistent(t *testing.T) {
	m := newTestManager(t)

	_, err := m.Load(99)
	assert.Error(t, err)
}

func TestDeleteNonExistent(t *testing.T) {
	m := newTestManager(t)

	err := m.Delete(99)
	assert.Error(t, err)
}

func TestAutoSave(t *testing.T) {
	m := newTestManager(t)
	data := []byte(`{"auto":true}`)

	err := m.AutoSave(data)
	require.NoError(t, err)

	loaded, err := m.Load(0)
	require.NoError(t, err)
	assert.Equal(t, data, loaded)

	slots, err := m.ListSlots()
	require.NoError(t, err)
	require.Len(t, slots, 1)
	assert.Equal(t, "自动保存", slots[0].Name)
}

func TestListSlotsEmpty(t *testing.T) {
	m := newTestManager(t)

	slots, err := m.ListSlots()
	require.NoError(t, err)
	assert.Empty(t, slots)
}

func TestSaveOverwrite(t *testing.T) {
	m := newTestManager(t)

	err := m.Save(1, "Original", []byte(`{"v":1}`))
	require.NoError(t, err)

	err = m.Save(1, "Updated", []byte(`{"v":2}`))
	require.NoError(t, err)

	loaded, err := m.Load(1)
	require.NoError(t, err)
	assert.Equal(t, []byte(`{"v":2}`), loaded)

	slots, err := m.ListSlots()
	require.NoError(t, err)
	assert.Len(t, slots, 1)
	assert.Equal(t, "Updated", slots[0].Name)
}

func TestNewManagerCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "saves")
	m := NewManagerWithDir(dir)

	err := m.Save(1, "Test", []byte(`{}`))
	require.NoError(t, err)

	_, err = os.Stat(dir)
	assert.NoError(t, err)
}

func TestListSlotsNonExistentDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nonexistent")
	m := &Manager{saveDir: dir}

	slots, err := m.ListSlots()
	require.NoError(t, err)
	assert.Nil(t, slots)
}

func TestShouldAutoSaveSceneTransition(t *testing.T) {
	msg := SceneTransitionMsg{From: "Title", To: "Exploration"}
	assert.True(t, ShouldAutoSave(msg))
}

func TestShouldAutoSaveCombatEnd(t *testing.T) {
	msg := CombatEndMsg{Victory: true}
	assert.True(t, ShouldAutoSave(msg))
}

func TestShouldAutoSaveRestComplete(t *testing.T) {
	msg := RestCompleteMsg{RestType: "long"}
	assert.True(t, ShouldAutoSave(msg))
}

func TestShouldAutoSaveLevelUp(t *testing.T) {
	msg := LevelUpMsg{ActorID: "pc1", NewLevel: 2}
	assert.True(t, ShouldAutoSave(msg))
}

func TestShouldAutoSaveOtherMsg(t *testing.T) {
	assert.False(t, ShouldAutoSave(nil))
}
