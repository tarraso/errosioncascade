package physics

// TileCollisionChecker provides collision detection for tile-based worlds
type TileCollisionChecker struct {
	tileData [][]int32
	viewport struct {
		X, Y int
	}
}

// NewTileCollisionChecker creates a collision checker for viewport-based tile data
func NewTileCollisionChecker(tileData [][]int32, viewportX, viewportY int) *TileCollisionChecker {
	return &TileCollisionChecker{
		tileData: tileData,
		viewport: struct{ X, Y int }{X: viewportX, Y: viewportY},
	}
}

// CheckCollision checks if a world position collides with solid tiles
func (c *TileCollisionChecker) CheckCollision(worldX, worldY float64) bool {
	// Convert world position to tile position
	tileX := int(worldX / 16)
	tileY := int(worldY / 16)

	// Check if tile data is available
	if len(c.tileData) == 0 || len(c.tileData[0]) == 0 {
		return false
	}

	// Convert world tile to viewport tile
	viewportTileX := tileX - c.viewport.X
	viewportTileY := tileY - c.viewport.Y

	// Check bounds
	if viewportTileY < 0 || viewportTileY >= len(c.tileData) ||
		viewportTileX < 0 || viewportTileX >= len(c.tileData[0]) {
		return false
	}

	// Check if tile is solid (1 = TileSolid)
	tile := c.tileData[viewportTileY][viewportTileX]
	return tile == 1
}

// FullWorldCollisionChecker provides collision detection for full world data
type FullWorldCollisionChecker struct {
	levelData [][]int
}

// NewFullWorldCollisionChecker creates a collision checker for full world data
func NewFullWorldCollisionChecker(levelData [][]int) *FullWorldCollisionChecker {
	return &FullWorldCollisionChecker{
		levelData: levelData,
	}
}

// CheckCollision checks if a world position collides with solid tiles
func (c *FullWorldCollisionChecker) CheckCollision(worldX, worldY float64) bool {
	// Convert world position to tile position
	tileX := int(worldX / 16)
	tileY := int(worldY / 16)

	// Check bounds
	if tileY < 0 || tileY >= len(c.levelData) ||
		tileX < 0 || tileX >= len(c.levelData[0]) {
		return false
	}

	// Check if tile is solid (1 = TileSolid)
	return c.levelData[tileY][tileX] == 1
}
