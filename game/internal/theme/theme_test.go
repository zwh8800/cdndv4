package theme

import (
	"image/color"
	"testing"
)

func TestNewStylesDoesNotPanic(t *testing.T) {
	s := NewStyles()
	_ = s.Title.Render("test")
	_ = s.Subtitle.Render("test")
	_ = s.Body.Render("test")
	_ = s.Highlight.Render("test")
	_ = s.Dim.Render("test")
	_ = s.Success.Render("test")
	_ = s.Danger.Render("test")
	_ = s.Warning.Render("test")
	_ = s.MenuItem.Render("test")
	_ = s.MenuItemSelected.Render("test")
	_ = s.StatusBar.Render("test")
	_ = s.Sidebar.Render("test")
	_ = s.Panel.Render("test")
	_ = s.PanelTitle.Render("test")
}

func TestDefaultStylesReturnsSameAsNewStyles(t *testing.T) {
	d := DefaultStyles()
	n := NewStyles()
	if d.Title.GetForeground() != n.Title.GetForeground() {
		t.Fatal("DefaultStyles and NewStyles should produce identical styles")
	}
}

func TestColorConstantsNonZero(t *testing.T) {
	colors := []struct {
		name  string
		color color.Color
	}{
		{"ColorBgDark", ColorBgDark},
		{"ColorPrimary", ColorPrimary},
		{"ColorGold", ColorGold},
		{"ColorText", ColorText},
		{"ColorSuccess", ColorSuccess},
		{"ColorDanger", ColorDanger},
		{"ColorHP", ColorHP},
		{"ColorMP", ColorMP},
		{"ColorXP", ColorXP},
	}
	for _, c := range colors {
		if c.color == nil {
			t.Fatalf("color %s is nil", c.name)
		}
	}
}
