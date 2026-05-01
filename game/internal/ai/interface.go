package ai

type DMInterface interface {
	Narrate(event string) string
	HandlePlayerAction(action string) string
	GenerateEncounter(scene string) string
}

type StubDM struct{}

func NewStubDM() *StubDM {
	return &StubDM{}
}

func (d *StubDM) Narrate(event string) string {
	return "[DM] 故事继续... (" + event + ")"
}

func (d *StubDM) HandlePlayerAction(action string) string {
	return "[DM] 你尝试" + action + "。结果尚未确定。"
}

func (d *StubDM) GenerateEncounter(scene string) string {
	return "[DM] 新的遭遇等待在" + scene + "。"
}
