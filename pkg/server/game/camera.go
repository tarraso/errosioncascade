package game

import (
	"erosioncascade/pkg/shared/types"
)

// ServerCamera manages a player's viewport on the server
type ServerCamera struct {
	PlayerID     uint32
	Position     types.Vec2 // Center of camera in world coordinates
	ViewportSize types.Rect // Size of viewport in tiles
}

// NewServerCamera creates a new camera for a player
func NewServerCamera(playerID uint32, viewportWidth, viewportHeight int) *ServerCamera {
	return &ServerCamera{
		PlayerID: playerID,
		Position: types.Vec2{X: 0, Y: 0},
		ViewportSize: types.Rect{
			X: 0,
			Y: 0,
			W: viewportWidth,
			H: viewportHeight,
		},
	}
}

// Follow updates the camera to follow a target position (player position)
func (c *ServerCamera) Follow(targetX, targetY float64, worldWidth, worldHeight int) {
	// Center camera on target
	c.Position.X = targetX
	c.Position.Y = targetY

	// Note: Clamping to world bounds is done in GetViewportRect
}

// GetViewportRect returns the world tile coordinates of the visible area
func (c *ServerCamera) GetViewportRect(worldWidth, worldHeight int) types.Rect {
	// Calculate viewport in tile coordinates
	halfWidth := c.ViewportSize.W / 2
	halfHeight := c.ViewportSize.H / 2

	// Convert camera position (in pixels) to tile coordinates
	cameraTileX := int(c.Position.X) / 16 // TileSize = 16 TODO: Move to global constants
	cameraTileY := int(c.Position.Y) / 16

	viewportX := cameraTileX - halfWidth
	viewportY := cameraTileY - halfHeight

	// Clamp to world bounds
	if viewportX < 0 {
		viewportX = 0
	}
	if viewportY < 0 {
		viewportY = 0
	}
	if viewportX+c.ViewportSize.W > worldWidth {
		viewportX = worldWidth - c.ViewportSize.W
	}
	if viewportY+c.ViewportSize.H > worldHeight {
		viewportY = worldHeight - c.ViewportSize.H
	}

	return types.Rect{
		X: viewportX,
		Y: viewportY,
		W: c.ViewportSize.W,
		H: c.ViewportSize.H,
	}
}

// GetVisibleTiles extracts the tiles visible in the viewport
func (c *ServerCamera) GetVisibleTiles(level [][]int, worldWidth, worldHeight int) [][]int32 {
	viewport := c.GetViewportRect(worldWidth, worldHeight)

	tiles := make([][]int32, viewport.H)
	for y := 0; y < viewport.H; y++ {
		tiles[y] = make([]int32, viewport.W)
		for x := 0; x < viewport.W; x++ {
			worldX := viewport.X + x
			worldY := viewport.Y + y

			if worldY >= 0 && worldY < len(level) && worldX >= 0 && worldX < len(level[worldY]) {
				tiles[y][x] = int32(level[worldY][worldX])
			} else {
				tiles[y][x] = 0 // Empty if out of bounds
			}
		}
	}

	return tiles
}

// IsInViewport checks if a world tile position is visible in the viewport
func (c *ServerCamera) IsInViewport(tileX, tileY, worldWidth, worldHeight int) bool {
	viewport := c.GetViewportRect(worldWidth, worldHeight)
	return tileX >= viewport.X && tileX < viewport.X+viewport.W &&
		tileY >= viewport.Y && tileY < viewport.Y+viewport.H
}

// UpdatePosition sets the camera position directly (for teleporting, etc.)
func (c *ServerCamera) UpdatePosition(x, y float64) {
	c.Position.X = x
	c.Position.Y = y
}
