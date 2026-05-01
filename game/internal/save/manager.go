package save

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	autoSaveSlot = 0
)

type saveFile struct {
	Metadata SaveSlot `json:"metadata"`
	Data     []byte   `json:"data"`
}

type Manager struct {
	saveDir string
	slots   []SaveSlot
}

func NewManager() *Manager {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	saveDir := filepath.Join(home, ".cdndv4", "saves")
	os.MkdirAll(saveDir, 0o755)
	return &Manager{saveDir: saveDir}
}

func NewManagerWithDir(dir string) *Manager {
	os.MkdirAll(dir, 0o755)
	return &Manager{saveDir: dir}
}

func (m *Manager) ListSlots() ([]SaveSlot, error) {
	entries, err := os.ReadDir(m.saveDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read saves dir: %w", err)
	}

	var slots []SaveSlot
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "slot_") || !strings.HasSuffix(name, ".json") {
			continue
		}
		if strings.HasSuffix(name, "_data.json") {
			continue
		}
		var slotID int
		if _, err := fmt.Sscanf(name, "slot_%d.json", &slotID); err != nil {
			continue
		}
		slot, err := m.loadSlotMetadata(slotID)
		if err != nil {
			continue
		}
		slots = append(slots, slot)
	}

	sort.Slice(slots, func(i, j int) bool {
		return slots[i].ID < slots[j].ID
	})

	m.slots = slots
	return slots, nil
}

func (m *Manager) Save(slotID int, name string, data []byte) error {
	if err := os.MkdirAll(m.saveDir, 0o755); err != nil {
		return fmt.Errorf("create saves dir: %w", err)
	}

	slot := SaveSlot{
		ID:        slotID,
		Name:      name,
		Timestamp: time.Now(),
	}

	sf := saveFile{Metadata: slot, Data: data}

	raw, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal save: %w", err)
	}

	path := filepath.Join(m.saveDir, fmt.Sprintf("slot_%d.json", slotID))
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("write save file: %w", err)
	}

	return nil
}

func (m *Manager) Load(slotID int) ([]byte, error) {
	path := filepath.Join(m.saveDir, fmt.Sprintf("slot_%d.json", slotID))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read save file: %w", err)
	}

	var sf saveFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		return nil, fmt.Errorf("unmarshal save: %w", err)
	}

	return sf.Data, nil
}

func (m *Manager) Delete(slotID int) error {
	path := filepath.Join(m.saveDir, fmt.Sprintf("slot_%d.json", slotID))
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("delete save file: %w", err)
	}
	return nil
}

func (m *Manager) AutoSave(data []byte) error {
	return m.Save(autoSaveSlot, "自动保存", data)
}

func (m *Manager) loadSlotMetadata(slotID int) (SaveSlot, error) {
	path := filepath.Join(m.saveDir, fmt.Sprintf("slot_%d.json", slotID))
	raw, err := os.ReadFile(path)
	if err != nil {
		return SaveSlot{}, fmt.Errorf("read save file: %w", err)
	}

	var sf saveFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		return SaveSlot{}, fmt.Errorf("unmarshal save: %w", err)
	}

	return sf.Metadata, nil
}

type SceneTransitionMsg struct {
	From string
	To   string
}

type CombatEndMsg struct {
	Victory bool
}

type RestCompleteMsg struct {
	RestType string
}

type LevelUpMsg struct {
	ActorID  string
	NewLevel int
}

func ShouldAutoSave(msg tea.Msg) bool {
	switch msg := msg.(type) {
	case SceneTransitionMsg:
		// 排除不应该触发自动保存的场景转换
		switch msg.To {
		case "Title", "LoadGame", "CharCreate":
			return false
		}
		return true
	case CombatEndMsg, RestCompleteMsg, LevelUpMsg:
		return true
	}
	return false
}
