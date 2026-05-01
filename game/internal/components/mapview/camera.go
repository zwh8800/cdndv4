package mapview

type Camera struct {
	X, Y       int
	ViewWidth  int
	ViewHeight int
}

func NewCamera(viewW, viewH int) *Camera {
	return &Camera{
		ViewWidth:  viewW,
		ViewHeight: viewH,
	}
}

func (c *Camera) CenterOn(x, y int) {
	c.X = x - c.ViewWidth/2
	c.Y = y - c.ViewHeight/2
}

func (c *Camera) Scroll(dx, dy int) {
	c.X += dx
	c.Y += dy
}

func (c *Camera) Clamp(gridW, gridH int) {
	if c.X < 0 {
		c.X = 0
	}
	if c.Y < 0 {
		c.Y = 0
	}
	maxX := gridW - c.ViewWidth
	maxY := gridH - c.ViewHeight
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	if c.X > maxX {
		c.X = maxX
	}
	if c.Y > maxY {
		c.Y = maxY
	}
}

func (c *Camera) VisibleBounds() (x1, y1, x2, y2 int) {
	x1 = c.X
	y1 = c.Y
	x2 = c.X + c.ViewWidth
	y2 = c.Y + c.ViewHeight
	return
}
