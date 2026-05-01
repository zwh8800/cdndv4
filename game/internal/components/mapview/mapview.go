package mapview

import (
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type highlightEntry struct {
	color color.Color
}

type MapViewModel struct {
	grid       Grid[Tile]
	camera     *Camera
	tileSet    map[TileType]Tile
	width      int
	visible    map[Point]bool
	highlights map[Point]highlightEntry
}

func New(grid Grid[Tile], camera *Camera, width int) *MapViewModel {
	return &MapViewModel{
		grid:       grid,
		camera:     camera,
		tileSet:    DefaultTileSet(),
		width:      width,
		visible:    make(map[Point]bool),
		highlights: make(map[Point]highlightEntry),
	}
}

func (m *MapViewModel) SetVisible(x, y int) {
	m.visible[Point{x, y}] = true
}

func (m *MapViewModel) SetHighlight(x, y int, color color.Color) {
	m.highlights[Point{x, y}] = highlightEntry{color: color}
}

func (m *MapViewModel) ClearHighlight(x, y int) {
	delete(m.highlights, Point{x, y})
}

func (m *MapViewModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	}
	return nil
}

func (m *MapViewModel) Render() string {
	x1, y1, x2, y2 := m.camera.VisibleBounds()

	var b strings.Builder
	for y := y1; y < y2; y++ {
		for x := x1; x < x2; x++ {
			p := Point{x, y}
			tile := m.grid.Get(x, y)

			if hl, ok := m.highlights[p]; ok {
				style := lipgloss.NewStyle().Foreground(hl.color).Bold(true)
				ts := m.tileSet[tile.Type]
				b.WriteString(style.Render(ts.Symbol))
				continue
			}

			ts := m.tileSet[tile.Type]
			b.WriteString(ts.Style.Render(ts.Symbol))
		}
		if y < y2-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (m *MapViewModel) RenderWithPlayer(playerX, playerY int) string {
	s := theme.DefaultStyles()
	x1, y1, x2, y2 := m.camera.VisibleBounds()

	var b strings.Builder
	for y := y1; y < y2; y++ {
		for x := x1; x < x2; x++ {
			if x == playerX && y == playerY {
				b.WriteString(s.Highlight.Render("@ "))
				continue
			}
			p := Point{x, y}
			tile := m.grid.Get(x, y)

			if hl, ok := m.highlights[p]; ok {
				style := lipgloss.NewStyle().Foreground(hl.color).Bold(true)
				ts := m.tileSet[tile.Type]
				b.WriteString(style.Render(ts.Symbol))
				continue
			}

			ts := m.tileSet[tile.Type]
			b.WriteString(ts.Style.Render(ts.Symbol))
		}
		if y < y2-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (m *MapViewModel) Grid() Grid[Tile] {
	return m.grid
}

func (m *MapViewModel) Camera() *Camera {
	return m.camera
}

func (m *MapViewModel) SetSize(width int) {
	m.width = width
}
