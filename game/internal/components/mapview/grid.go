package mapview

type Point struct {
	X, Y int
}

type Grid[T any] struct {
	Width  int
	Height int
	Cells  []T
}

func NewGrid[T any](w, h int, defaultVal T) Grid[T] {
	cells := make([]T, w*h)
	for i := range cells {
		cells[i] = defaultVal
	}
	return Grid[T]{
		Width:  w,
		Height: h,
		Cells:  cells,
	}
}

func (g *Grid[T]) Get(x, y int) T {
	return g.Cells[y*g.Width+x]
}

func (g *Grid[T]) Set(x, y int, val T) {
	g.Cells[y*g.Width+x] = val
}

func (g *Grid[T]) InBounds(x, y int) bool {
	return x >= 0 && x < g.Width && y >= 0 && y < g.Height
}

func (g *Grid[T]) Neighbors4(x, y int) []Point {
	dirs := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	var result []Point
	for _, d := range dirs {
		nx, ny := x+d.X, y+d.Y
		if g.InBounds(nx, ny) {
			result = append(result, Point{nx, ny})
		}
	}
	return result
}

func (g *Grid[T]) Neighbors8(x, y int) []Point {
	var result []Point
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if g.InBounds(nx, ny) {
				result = append(result, Point{nx, ny})
			}
		}
	}
	return result
}
