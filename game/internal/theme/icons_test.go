package theme

import "testing"

func TestDefaultIconsNonEmpty(t *testing.T) {
	icons := DefaultIcons()
	if icons.Player == "" {
		t.Fatal("Player icon is empty")
	}
	if icons.Enemy == "" {
		t.Fatal("Enemy icon is empty")
	}
	if icons.Sword == "" {
		t.Fatal("Sword icon is empty")
	}
	if icons.Heart == "" {
		t.Fatal("Heart icon is empty")
	}
	if icons.Gold == "" {
		t.Fatal("Gold icon is empty")
	}
	if icons.Wall == "" {
		t.Fatal("Wall icon is empty")
	}
}

func TestAllIconsNonEmpty(t *testing.T) {
	icons := DefaultIcons()
	checks := []struct {
		name string
		val  string
	}{
		{"Player", icons.Player},
		{"Enemy", icons.Enemy},
		{"NPC", icons.NPC},
		{"Companion", icons.Companion},
		{"Sword", icons.Sword},
		{"Shield", icons.Shield},
		{"Potion", icons.Potion},
		{"Scroll", icons.Scroll},
		{"Gold", icons.Gold},
		{"Heart", icons.Heart},
		{"Star", icons.Star},
		{"Skull", icons.Skull},
		{"Door", icons.Door},
		{"Stairs", icons.Stairs},
		{"Up", icons.Up},
		{"Down", icons.Down},
		{"Left", icons.Left},
		{"Right", icons.Right},
		{"Check", icons.Check},
		{"Cross", icons.Cross},
		{"Warning", icons.Warning},
		{"Info", icons.Info},
		{"Floor", icons.Floor},
		{"Wall", icons.Wall},
		{"Water", icons.Water},
		{"Tree", icons.Tree},
		{"Mountain", icons.Mountain},
	}
	for _, c := range checks {
		if c.val == "" {
			t.Fatalf("%s icon is empty", c.name)
		}
	}
}
