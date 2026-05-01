package mapview

import "math/rand/v2"

type room struct {
	x, y, w, h int
	cx, cy     int
}

func GenerateDungeon(width, height int, rooms int) Grid[Tile] {
	emptyTile := Tile{Type: Hidden, Walkable: false, Transparent: false, Symbol: "  "}
	g := NewGrid[Tile](width, height, emptyTile)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			g.Set(x, y, Tile{Type: Wall, Walkable: false, Transparent: false, Symbol: "\u2588\u2588"})
		}
	}

	var placed []room
	for i := 0; i < rooms*5 && len(placed) < rooms; i++ {
		rw := 3 + rand.IntN(5)
		rh := 3 + rand.IntN(5)
		rx := 1 + rand.IntN(width-rw-2)
		ry := 1 + rand.IntN(height-rh-2)

		overlap := false
		for _, r := range placed {
			if rx < r.x+r.w+1 && rx+rw+1 > r.x && ry < r.y+r.h+1 && ry+rh+1 > r.y {
				overlap = true
				break
			}
		}
		if overlap {
			continue
		}

		for dy := 0; dy < rh; dy++ {
			for dx := 0; dx < rw; dx++ {
				g.Set(rx+dx, ry+dy, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "\u00B7\u00B7"})
			}
		}

		placed = append(placed, room{
			x: rx, y: ry, w: rw, h: rh,
			cx: rx + rw/2, cy: ry + rh/2,
		})
	}

	for i := 1; i < len(placed); i++ {
		r1 := placed[i-1]
		r2 := placed[i]

		cx, cy := r1.cx, r1.cy
		for cx != r2.cx {
			if g.InBounds(cx, cy) {
				g.Set(cx, cy, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "\u00B7\u00B7"})
			}
			if cx < r2.cx {
				cx++
			} else {
				cx--
			}
		}
		for cy != r2.cy {
			if g.InBounds(cx, cy) {
				g.Set(cx, cy, Tile{Type: Floor, Walkable: true, Transparent: true, Symbol: "\u00B7\u00B7"})
			}
			if cy < r2.cy {
				cy++
			} else {
				cy--
			}
		}
	}

	for _, r := range placed {
		for dy := 0; dy < r.h; dy++ {
			for dx := 0; dx < r.w; dx++ {
				x, y := r.x+dx, r.y+dy
				if dx == 0 || dx == r.w-1 || dy == 0 || dy == r.h-1 {
					tile := g.Get(x, y)
					if tile.Type == Floor {
						isCorridor := false
						neighbors := []Point{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}}
						for _, n := range neighbors {
							if g.InBounds(n.X, n.Y) {
								nt := g.Get(n.X, n.Y)
								if nt.Type == Floor {
									isCorridor = true
									break
								}
							}
						}
						if isCorridor && rand.IntN(3) == 0 {
							g.Set(x, y, Tile{Type: Door, Walkable: true, Transparent: true, Symbol: "[]"})
						}
					}
				}
			}
		}
	}

	return g
}

func FindPlayerStart(g Grid[Tile]) Point {
	for y := 0; y < g.Height; y++ {
		for x := 0; x < g.Width; x++ {
			if g.Get(x, y).Type == Floor {
				return Point{x, y}
			}
		}
	}
	return Point{1, 1}
}
