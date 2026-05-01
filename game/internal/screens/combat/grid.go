package combat

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type TileType int

const (
	TileFloor TileType = iota
	TileWall
	TileDifficult
	TileWater
)

type HighlightType int

const (
	HighlightNone HighlightType = iota
	HighlightMovement
	HighlightAttack
	HighlightSelection
	HighlightCurrent
)

type GridTile struct {
	Type      TileType
	Occupant  string
	Highlight HighlightType
}

type GridPosition struct {
	X int
	Y int
}

type CombatGrid struct {
	tiles      [][]GridTile
	width      int
	height     int
	cellWidth  int
	cellHeight int
	cursor     GridPosition
	styles     theme.Styles
	icons      theme.Icons
	showCoords bool
}

func NewCombatGrid(width, height int, styles theme.Styles, icons theme.Icons) *CombatGrid {
	g := &CombatGrid{
		width:      width,
		height:     height,
		cellWidth:  3,
		cellHeight: 1,
		styles:     styles,
		icons:      icons,
		showCoords: false,
	}

	g.tiles = make([][]GridTile, height)
	for y := 0; y < height; y++ {
		g.tiles[y] = make([]GridTile, width)
		for x := 0; x < width; x++ {
			g.tiles[y][x] = GridTile{Type: TileFloor}
		}
	}

	return g
}

func (g *CombatGrid) SetTile(x, y int, tileType TileType) {
	if x >= 0 && x < g.width && y >= 0 && y < g.height {
		g.tiles[y][x].Type = tileType
	}
}

func (g *CombatGrid) SetOccupant(x, y int, symbol string) {
	if x >= 0 && x < g.width && y >= 0 && y < g.height {
		g.tiles[y][x].Occupant = symbol
	}
}

func (g *CombatGrid) ClearOccupant(x, y int) {
	if x >= 0 && x < g.width && y >= 0 && y < g.height {
		g.tiles[y][x].Occupant = ""
	}
}

func (g *CombatGrid) SetHighlight(x, y int, ht HighlightType) {
	if x >= 0 && x < g.width && y >= 0 && y < g.height {
		g.tiles[y][x].Highlight = ht
	}
}

func (g *CombatGrid) ClearHighlights() {
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			g.tiles[y][x].Highlight = HighlightNone
		}
	}
}

func (g *CombatGrid) SetCursor(pos GridPosition) {
	g.cursor = pos
}

func (g *CombatGrid) MoveCursor(dx, dy int) {
	newX := g.cursor.X + dx
	newY := g.cursor.Y + dy

	if newX >= 0 && newX < g.width {
		g.cursor.X = newX
	}
	if newY >= 0 && newY < g.height {
		g.cursor.Y = newY
	}
}

func (g *CombatGrid) Cursor() GridPosition {
	return g.cursor
}

func (g *CombatGrid) ToggleCoords() {
	g.showCoords = !g.showCoords
}

func (g *CombatGrid) Width() int {
	return g.width
}

func (g *CombatGrid) Height() int {
	return g.height
}

func (g *CombatGrid) Render() string {
	var lines []string

	if g.showCoords {
		coordLine := g.renderCoordHeader()
		lines = append(lines, coordLine)
	}

	for y := 0; y < g.height; y++ {
		line := g.renderRow(y)
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func (g *CombatGrid) renderCoordHeader() string {
	var parts []string
	parts = append(parts, "   ")
	for x := 0; x < g.width; x++ {
		parts = append(parts, fmt.Sprintf("%2d ", x))
	}
	return g.styles.Dim.Render(strings.Join(parts, ""))
}

func (g *CombatGrid) renderRow(y int) string {
	var parts []string

	if g.showCoords {
		parts = append(parts, g.styles.Dim.Render(fmt.Sprintf("%2d ", y)))
	}

	for x := 0; x < g.width; x++ {
		cell := g.renderCell(x, y)
		parts = append(parts, cell)
	}

	return strings.Join(parts, "")
}

func (g *CombatGrid) renderCell(x, y int) string {
	tile := g.tiles[y][x]

	isCursor := x == g.cursor.X && y == g.cursor.Y

	var content string
	if tile.Occupant != "" {
		content = tile.Occupant
	} else {
		content = g.getTileChar(tile.Type)
	}

	style := g.getCellStyle(tile, isCursor)

	return style.Render(fmt.Sprintf(" %s ", content))
}

func (g *CombatGrid) getTileChar(tt TileType) string {
	switch tt {
	case TileFloor:
		return g.icons.Floor
	case TileWall:
		return g.icons.Wall
	case TileDifficult:
		return "~"
	case TileWater:
		return g.icons.Water
	default:
		return " "
	}
}

func (g *CombatGrid) getCellStyle(tile GridTile, isCursor bool) lipgloss.Style {
	base := lipgloss.NewStyle()

	switch tile.Highlight {
	case HighlightMovement:
		base = base.Background(lipgloss.Color("#1a5276")).Foreground(lipgloss.Color("#85c1e9"))
	case HighlightAttack:
		base = base.Background(lipgloss.Color("#641e16")).Foreground(lipgloss.Color("#f1948a"))
	case HighlightSelection:
		base = base.Background(lipgloss.Color("#7d6608")).Foreground(lipgloss.Color("#f9e79f"))
	case HighlightCurrent:
		base = base.Background(lipgloss.Color("#1e8449")).Foreground(lipgloss.Color("#abebc6"))
	default:
		switch tile.Type {
		case TileWall:
			base = base.Foreground(lipgloss.Color("#808080"))
		case TileDifficult:
			base = base.Foreground(lipgloss.Color("#d4ac0d"))
		case TileWater:
			base = base.Foreground(lipgloss.Color("#3498db"))
		default:
			base = base.Foreground(lipgloss.Color("#566573"))
		}
	}

	if isCursor {
		base = base.Bold(true).Underline(true)
	}

	if tile.Occupant != "" {
		base = base.Bold(true).Foreground(theme.ColorGold)
	}

	return base
}

func GetCombatantSymbol(name string, isPlayer bool) string {
	if isPlayer {
		return "@"
	}
	if len(name) > 0 {
		return strings.ToUpper(name[:1])
	}
	return "?"
}
