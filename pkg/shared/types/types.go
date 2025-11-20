package types

// Vec2 represents a 2D vector (position or velocity)
type Vec2 struct {
	X, Y float64
}

// PlayerState represents the state of a player
type PlayerState struct {
	ID       uint32
	Position Vec2
	Velocity Vec2
	OnGround bool
	Width    float64
	Height   float64
}

// Rect represents a rectangular area
type Rect struct {
	X, Y int
	W, H int
}

// Contains checks if a point is inside the rectangle
func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// WorldSize represents the dimensions of the game world
type WorldSize struct {
	Width  int
	Height int
}
