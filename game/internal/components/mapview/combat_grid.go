package mapview

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type CombatantPos struct {
	ID       string
	Name     string
	X, Y     int
	IsPlayer bool
	IsAlive  bool
}

type CombatGrid struct {
	grid        Grid[Tile]
	combatants  []CombatantPos
	selectedX   int
	selectedY   int
	moveRange   []Point
	attackRange []Point
}

func NewCombatGrid(width, height int) *CombatGrid {
	emptyTile := Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "\u00B7\u00B7"}
	return &CombatGrid{
		grid:       NewGrid[Tile](width, height, emptyTile),
		combatants: make([]CombatantPos, 0),
	}
}

func (cg *CombatGrid) AddCombatant(id, name string, x, y int, isPlayer bool) {
	cg.combatants = append(cg.combatants, CombatantPos{
		ID:       id,
		Name:     name,
		X:        x,
		Y:        y,
		IsPlayer: isPlayer,
		IsAlive:  true,
	})
}

func (cg *CombatGrid) MoveCombatant(id string, x, y int) bool {
	for i := range cg.combatants {
		if cg.combatants[i].ID == id {
			if !cg.grid.InBounds(x, y) {
				return false
			}
			if !cg.grid.Get(x, y).Walkable {
				return false
			}
			for _, other := range cg.combatants {
				if other.ID != id && other.X == x && other.Y == y && other.IsAlive {
					return false
				}
			}
			cg.combatants[i].X = x
			cg.combatants[i].Y = y
			return true
		}
	}
	return false
}

func (cg *CombatGrid) GetCombatantAt(x, y int) *CombatantPos {
	for i := range cg.combatants {
		if cg.combatants[i].X == x && cg.combatants[i].Y == y && cg.combatants[i].IsAlive {
			return &cg.combatants[i]
		}
	}
	return nil
}

func (cg *CombatGrid) GetCombatantByID(id string) *CombatantPos {
	for i := range cg.combatants {
		if cg.combatants[i].ID == id {
			return &cg.combatants[i]
		}
	}
	return nil
}

func (cg *CombatGrid) Combatants() []CombatantPos {
	return cg.combatants
}

func (cg *CombatGrid) GridWidth() int {
	return cg.grid.Width
}

func (cg *CombatGrid) GridHeight() int {
	return cg.grid.Height
}

func (cg *CombatGrid) CalculateMoveRange(id string, speed int) []Point {
	c := cg.GetCombatantByID(id)
	if c == nil {
		return nil
	}

	visited := make(map[Point]bool)
	queue := []struct {
		x, y, dist int
	}{{c.X, c.Y, 0}}
	visited[Point{c.X, c.Y}] = true

	var result []Point
	dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.dist > 0 {
			result = append(result, Point{cur.x, cur.y})
		}

		if cur.dist >= speed {
			continue
		}

		for _, d := range dirs {
			nx, ny := cur.x+d.X, cur.y+d.Y
			p := Point{nx, ny}
			if !cg.grid.InBounds(nx, ny) {
				continue
			}
			if visited[p] {
				continue
			}
			if !cg.grid.Get(nx, ny).Walkable {
				continue
			}
			blocked := false
			for _, other := range cg.combatants {
				if other.ID != id && other.X == nx && other.Y == ny && other.IsAlive {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
			visited[p] = true
			queue = append(queue, struct {
				x, y, dist int
			}{nx, ny, cur.dist + 1})
		}
	}

	cg.moveRange = result
	return result
}

func (cg *CombatGrid) CalculateAttackRange(id string, weaponRange int) []Point {
	c := cg.GetCombatantByID(id)
	if c == nil {
		return nil
	}

	var result []Point
	for dy := -weaponRange; dy <= weaponRange; dy++ {
		for dx := -weaponRange; dx <= weaponRange; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			dist := abs(dx) + abs(dy)
			if dist > weaponRange {
				continue
			}
			nx, ny := c.X+dx, c.Y+dy
			if !cg.grid.InBounds(nx, ny) {
				continue
			}
			result = append(result, Point{nx, ny})
		}
	}

	cg.attackRange = result
	return result
}

func (cg *CombatGrid) SetMoveRange(points []Point) {
	cg.moveRange = points
}

func (cg *CombatGrid) SetAttackRange(points []Point) {
	cg.attackRange = points
}

func (cg *CombatGrid) Render(selectedX, selectedY int) string {
	s := theme.DefaultStyles()

	moveSet := make(map[Point]bool)
	for _, p := range cg.moveRange {
		moveSet[p] = true
	}
	attackSet := make(map[Point]bool)
	for _, p := range cg.attackRange {
		attackSet[p] = true
	}

	combatantMap := make(map[Point]*CombatantPos)
	for i := range cg.combatants {
		if cg.combatants[i].IsAlive {
			p := Point{cg.combatants[i].X, cg.combatants[i].Y}
			combatantMap[p] = &cg.combatants[i]
		}
	}

	var rows []string
	for y := 0; y < cg.grid.Height; y++ {
		var cells []string
		for x := 0; x < cg.grid.Width; x++ {
			p := Point{x, y}
			cell := "  "

			if c, ok := combatantMap[p]; ok {
				initials := getInitials(c.Name)
				if c.IsPlayer {
					cell = s.Success.Bold(true).Render(initials)
				} else {
					cell = s.Danger.Bold(true).Render(initials)
				}
			} else if x == selectedX && y == selectedY {
				cell = lipgloss.NewStyle().
					Background(theme.ColorPrimary).
					Foreground(lipgloss.Color("#ffffff")).
					Render("><")
			} else if moveSet[p] {
				cell = lipgloss.NewStyle().
					Foreground(theme.ColorSuccess).
					Render(" \u00B7")
			} else if attackSet[p] {
				cell = lipgloss.NewStyle().
					Foreground(theme.ColorDanger).
					Render(" \u00B7")
			} else {
				tile := cg.grid.Get(x, y)
				switch tile.Type {
				case Wall:
					cell = s.Dim.Render("\u2588\u2588")
				case Water:
					cell = lipgloss.NewStyle().Foreground(theme.ColorMP).Render("\u2248\u2248")
				case Difficult:
					cell = s.Dim.Render(" \u2591")
				default:
					cell = s.Dim.Render(" \u00B7")
				}
			}
			cells = append(cells, cell)
		}
		rows = append(rows, strings.Join(cells, ""))
	}

	border := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorSecondary)

	return border.Render(strings.Join(rows, "\n"))
}

func getInitials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "??"
	}
	if len(parts) == 1 {
		if len(parts[0]) >= 2 {
			return strings.ToUpper(parts[0][:2])
		}
		return strings.ToUpper(parts[0]) + " "
	}
	result := ""
	for _, p := range parts {
		if len(p) > 0 {
			result += string(p[0])
			if len(result) >= 2 {
				break
			}
		}
	}
	for len(result) < 2 {
		result += " "
	}
	return strings.ToUpper(result)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (cg *CombatGrid) SetTile(x, y int, t Tile) {
	if cg.grid.InBounds(x, y) {
		cg.grid.Set(x, y, t)
	}
}

func (cg *CombatGrid) GetTile(x, y int) Tile {
	if cg.grid.InBounds(x, y) {
		return cg.grid.Get(x, y)
	}
	return Tile{}
}

func (cg *CombatGrid) RemoveCombatant(id string) {
	for i := range cg.combatants {
		if cg.combatants[i].ID == id {
			cg.combatants[i].IsAlive = false
			return
		}
	}
}

func (cg *CombatGrid) Distance(a, b Point) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}

func (cg *CombatGrid) Width() int {
	return cg.grid.Width
}

func (cg *CombatGrid) Height() int {
	return cg.grid.Height
}

func (cg *CombatGrid) RenderToString() string {
	return cg.Render(-1, -1)
}

func (cg *CombatGrid) String() string {
	return fmt.Sprintf("CombatGrid(%dx%d, %d combatants)", cg.grid.Width, cg.grid.Height, len(cg.combatants))
}
