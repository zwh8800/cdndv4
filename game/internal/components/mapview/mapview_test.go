package mapview

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestNewGrid(t *testing.T) {
	g := NewGrid(10, 8, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "··"})
	if g.Width != 10 {
		t.Fatalf("expected width 10, got %d", g.Width)
	}
	if g.Height != 8 {
		t.Fatalf("expected height 8, got %d", g.Height)
	}
	if len(g.Cells) != 80 {
		t.Fatalf("expected 80 cells, got %d", len(g.Cells))
	}
}

func TestGridInBounds(t *testing.T) {
	g := NewGrid(10, 8, Tile{})
	tests := []struct {
		x, y     int
		expected bool
	}{
		{0, 0, true},
		{9, 7, true},
		{-1, 0, false},
		{0, -1, false},
		{10, 0, false},
		{0, 8, false},
		{5, 5, true},
	}
	for _, tt := range tests {
		if got := g.InBounds(tt.x, tt.y); got != tt.expected {
			t.Errorf("InBounds(%d, %d) = %v, want %v", tt.x, tt.y, got, tt.expected)
		}
	}
}

func TestGridGetSet(t *testing.T) {
	g := NewGrid(10, 8, Tile{Type: Floor, Walkable: true})
	tile := Tile{Type: Wall, Walkable: false, Transparent: false, Symbol: "██"}
	g.Set(3, 4, tile)
	got := g.Get(3, 4)
	if got.Type != Wall {
		t.Fatalf("expected Wall, got %v", got.Type)
	}
	if got.Walkable {
		t.Fatal("expected Walkable false")
	}
}

func TestGridNeighbors4(t *testing.T) {
	g := NewGrid(10, 8, Tile{})
	neighbors := g.Neighbors4(5, 5)
	if len(neighbors) != 4 {
		t.Fatalf("expected 4 neighbors, got %d", len(neighbors))
	}
}

func TestGridNeighbors4Corner(t *testing.T) {
	g := NewGrid(10, 8, Tile{})
	neighbors := g.Neighbors4(0, 0)
	if len(neighbors) != 2 {
		t.Fatalf("expected 2 neighbors at corner, got %d", len(neighbors))
	}
}

func TestGridNeighbors8(t *testing.T) {
	g := NewGrid(10, 8, Tile{})
	neighbors := g.Neighbors8(5, 5)
	if len(neighbors) != 8 {
		t.Fatalf("expected 8 neighbors, got %d", len(neighbors))
	}
}

func TestCameraCenterOn(t *testing.T) {
	c := NewCamera(20, 15)
	c.CenterOn(40, 30)
	if c.X != 30 {
		t.Fatalf("expected X=30, got %d", c.X)
	}
	if c.Y != 23 {
		t.Fatalf("expected Y=23, got %d", c.Y)
	}
}

func TestCameraCenterOnClampMin(t *testing.T) {
	c := NewCamera(20, 15)
	c.CenterOn(0, 0)
	c.Clamp(80, 60)
	if c.X != 0 {
		t.Fatalf("expected X=0, got %d", c.X)
	}
	if c.Y != 0 {
		t.Fatalf("expected Y=0, got %d", c.Y)
	}
}

func TestCameraCenterOnClampMax(t *testing.T) {
	c := NewCamera(20, 15)
	c.CenterOn(80, 60)
	c.Clamp(80, 60)
	if c.X != 60 {
		t.Fatalf("expected X=60, got %d", c.X)
	}
	if c.Y != 45 {
		t.Fatalf("expected Y=45, got %d", c.Y)
	}
}

func TestCameraScroll(t *testing.T) {
	c := NewCamera(20, 15)
	c.CenterOn(40, 30)
	c.Scroll(5, 3)
	if c.X != 35 {
		t.Fatalf("expected X=35, got %d", c.X)
	}
	if c.Y != 26 {
		t.Fatalf("expected Y=26, got %d", c.Y)
	}
}

func TestCameraScrollClamp(t *testing.T) {
	c := NewCamera(20, 15)
	c.Scroll(-100, -100)
	c.Clamp(80, 60)
	if c.X != 0 {
		t.Fatalf("expected X=0, got %d", c.X)
	}
	if c.Y != 0 {
		t.Fatalf("expected Y=0, got %d", c.Y)
	}
	c.Scroll(200, 200)
	c.Clamp(80, 60)
	if c.X != 60 {
		t.Fatalf("expected X=60, got %d", c.X)
	}
	if c.Y != 45 {
		t.Fatalf("expected Y=45, got %d", c.Y)
	}
}

func TestCameraVisibleBounds(t *testing.T) {
	c := NewCamera(20, 15)
	c.CenterOn(40, 30)
	x1, y1, x2, y2 := c.VisibleBounds()
	if x1 != 30 {
		t.Fatalf("expected x1=30, got %d", x1)
	}
	if y1 != 23 {
		t.Fatalf("expected y1=23, got %d", y1)
	}
	if x2 != 50 {
		t.Fatalf("expected x2=50, got %d", x2)
	}
	if y2 != 38 {
		t.Fatalf("expected y2=38, got %d", y2)
	}
}

func TestDefaultTileSet(t *testing.T) {
	ts := DefaultTileSet()
	if len(ts) != 10 {
		t.Fatalf("expected 10 tile types, got %d", len(ts))
	}
	if !ts[Floor].Walkable {
		t.Fatal("Floor should be walkable")
	}
	if ts[Wall].Walkable {
		t.Fatal("Wall should not be walkable")
	}
	if ts[Door].Symbol != "[]" {
		t.Fatalf("expected Door symbol '[]', got %q", ts[Door].Symbol)
	}
}

func TestMapViewModelNew(t *testing.T) {
	grid := NewGrid(80, 60, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "··"})
	camera := NewCamera(20, 15)
	m := New(grid, camera, 40)
	if m == nil {
		t.Fatal("New returned nil")
	}
}

func TestMapViewModelRenderWithPlayer(t *testing.T) {
	grid := NewGrid(80, 60, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "··"})
	camera := NewCamera(20, 15)
	camera.CenterOn(10, 10)
	m := New(grid, camera, 40)
	out := m.RenderWithPlayer(10, 10)
	if !strings.Contains(out, "@") {
		t.Fatal("rendered output missing player '@'")
	}
}

func TestMapViewModelSetVisible(t *testing.T) {
	grid := NewGrid(80, 60, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "··"})
	camera := NewCamera(20, 15)
	m := New(grid, camera, 40)
	m.SetVisible(5, 5)
	if !m.visible[Point{5, 5}] {
		t.Fatal("expected point (5,5) to be visible")
	}
}

func TestMapViewModelSetHighlight(t *testing.T) {
	grid := NewGrid(80, 60, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "··"})
	camera := NewCamera(20, 15)
	m := New(grid, camera, 40)
	m.SetHighlight(5, 5, lipgloss.Color("#ff0000"))
	if _, ok := m.highlights[Point{5, 5}]; !ok {
		t.Fatal("expected point (5,5) to be highlighted")
	}
	m.ClearHighlight(5, 5)
	if _, ok := m.highlights[Point{5, 5}]; ok {
		t.Fatal("expected point (5,5) to not be highlighted after clear")
	}
}

func TestMapViewModelSetSize(t *testing.T) {
	grid := NewGrid(80, 60, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "··"})
	camera := NewCamera(20, 15)
	m := New(grid, camera, 40)
	m.SetSize(60)
	if m.width != 60 {
		t.Fatalf("expected width 60, got %d", m.width)
	}
}

func TestGenerateDungeon(t *testing.T) {
	g := GenerateDungeon(80, 60, 10)
	if g.Width != 80 {
		t.Fatalf("expected width 80, got %d", g.Width)
	}
	if g.Height != 60 {
		t.Fatalf("expected height 60, got %d", g.Height)
	}

	floorCount := 0
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			tile := g.Get(x, y)
			if tile.Type == Floor || tile.Type == Door {
				floorCount++
			}
		}
	}
	if floorCount == 0 {
		t.Fatal("dungeon has no floor tiles")
	}
}

func TestFindPlayerStart(t *testing.T) {
	g := GenerateDungeon(80, 60, 10)
	p := FindPlayerStart(g)
	tile := g.Get(p.X, p.Y)
	if tile.Type != Floor {
		t.Fatalf("expected Floor at start position, got %v", tile.Type)
	}
}
