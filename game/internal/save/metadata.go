package save

import "time"

type SaveSlot struct {
	ID         int           `json:"id"`
	Name       string        `json:"name"`
	Timestamp  time.Time     `json:"timestamp"`
	PlayTime   time.Duration `json:"play_time"`
	SceneName  string        `json:"scene_name"`
	PartyLevel int           `json:"party_level"`
}
