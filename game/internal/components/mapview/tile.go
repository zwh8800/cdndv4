package mapview

import "charm.land/lipgloss/v2"

type TileType uint8

const (
	Floor TileType = iota
	Wall
	Door
	Stairs
	Water
	Tree
	Mountain
	Trap
	Hidden
	Difficult
)

type Tile struct {
	Type        TileType
	Walkable    bool
	Transparent bool
	Symbol      string
	Style       lipgloss.Style
}

func DefaultTileSet() map[TileType]Tile {
	floorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))
	wallStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Bold(true)
	doorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#cd853f"))
	stairsStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#ffd700"))
	waterStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#4dabf7"))
	treeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#2d6a2d"))
	mountainStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#808080")).Bold(true)
	trapStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))
	hiddenStyle := lipgloss.NewStyle()
	difficultStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#6b6b4b"))

	return map[TileType]Tile{
		Floor: {
			Type:        Floor,
			Walkable:    true,
			Transparent: true,
			Symbol:      "\u00B7\u00B7",
			Style:       floorStyle,
		},
		Wall: {
			Type:        Wall,
			Walkable:    false,
			Transparent: false,
			Symbol:      "\u2588\u2588",
			Style:       wallStyle,
		},
		Door: {
			Type:        Door,
			Walkable:    true,
			Transparent: true,
			Symbol:      "[]",
			Style:       doorStyle,
		},
		Stairs: {
			Type:        Stairs,
			Walkable:    true,
			Transparent: true,
			Symbol:      "\u2227\u2228",
			Style:       stairsStyle,
		},
		Water: {
			Type:        Water,
			Walkable:    false,
			Transparent: true,
			Symbol:      "\u2248\u2248",
			Style:       waterStyle,
		},
		Tree: {
			Type:        Tree,
			Walkable:    false,
			Transparent: false,
			Symbol:      "\u2663\u2663",
			Style:       treeStyle,
		},
		Mountain: {
			Type:        Mountain,
			Walkable:    false,
			Transparent: false,
			Symbol:      "\u25B2\u25B2",
			Style:       mountainStyle,
		},
		Trap: {
			Type:        Trap,
			Walkable:    true,
			Transparent: true,
			Symbol:      "..",
			Style:       trapStyle,
		},
		Hidden: {
			Type:        Hidden,
			Walkable:    false,
			Transparent: false,
			Symbol:      "  ",
			Style:       hiddenStyle,
		},
		Difficult: {
			Type:        Difficult,
			Walkable:    true,
			Transparent: true,
			Symbol:      " \u2591",
			Style:       difficultStyle,
		},
	}
}
