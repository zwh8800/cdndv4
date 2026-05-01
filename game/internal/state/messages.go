package state

type SwitchToMsg struct {
	State ScreenState
}

type LoadGameMsg struct {
	SlotID int
}

type GameCreatedMsg struct {
	GameID string
	PCID   string
}

type RestCompleteMsg struct {
	RestType string
}

type LevelUpMsg struct {
	ActorID string
	NewLevel int
}
