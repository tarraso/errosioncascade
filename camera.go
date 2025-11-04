package main

// Camera represents the game camera
type Camera struct {
	x, y float64
}

// NewCamera creates a new camera at the origin
func NewCamera() *Camera {
	return &Camera{x: 0, y: 0}
}

// Follow updates the camera to follow a target position with level bounds
func (c *Camera) Follow(targetX, targetY float64, levelWidth, levelHeight int) {
	// Center camera on target
	c.x = targetX - ScreenWidth/2
	c.y = targetY - ScreenHeight/2

	// Clamp camera to level bounds
	levelWidthPixels := float64(levelWidth * TileSize)
	levelHeightPixels := float64(levelHeight * TileSize)

	if c.x < 0 {
		c.x = 0
	}
	if c.x > levelWidthPixels-ScreenWidth {
		c.x = levelWidthPixels - ScreenWidth
	}
	if c.y < 0 {
		c.y = 0
	}
	if c.y > levelHeightPixels-ScreenHeight {
		c.y = levelHeightPixels - ScreenHeight
	}
}

// GetOffset returns the camera's offset for rendering
func (c *Camera) GetOffset() (x, y float64) {
	return c.x, c.y
}
