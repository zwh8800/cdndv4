package statusbar

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNew(t *testing.T) {
	m := New(80)
	if m.width != 80 {
		t.Fatalf("expected width 80, got %d", m.width)
	}
}

func TestSetInfo(t *testing.T) {
	m := New(80)
	m.SetInfo("酒馆", "傍晚", "45/60", 3)
	if m.sceneName != "酒馆" {
		t.Fatalf("expected sceneName 酒馆, got %s", m.sceneName)
	}
	if m.gameTime != "傍晚" {
		t.Fatalf("expected gameTime 傍晚, got %s", m.gameTime)
	}
	if m.partyHP != "45/60" {
		t.Fatalf("expected partyHP 45/60, got %s", m.partyHP)
	}
	if m.level != 3 {
		t.Fatalf("expected level 3, got %d", m.level)
	}
}

func TestUpdateWindowSize(t *testing.T) {
	m := New(80)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if m.width != 120 {
		t.Fatalf("expected width 120, got %d", m.width)
	}
}

func TestRender(t *testing.T) {
	m := New(80)
	m.SetInfo("酒馆", "傍晚", "45/60", 3)
	out := m.Render()
	if !strings.Contains(out, "D&D 5e") {
		t.Fatal("rendered output missing 'D&D 5e'")
	}
	if !strings.Contains(out, "酒馆") {
		t.Fatal("rendered output missing scene name")
	}
	if !strings.Contains(out, "等级3") {
		t.Fatal("rendered output missing level")
	}
	if !strings.Contains(out, "场景:") {
		t.Fatal("rendered output missing scene label")
	}
	if !strings.Contains(out, "时间:") {
		t.Fatal("rendered output missing time label")
	}
	if !strings.Contains(out, "生命:") {
		t.Fatal("rendered output missing hp label")
	}
}
