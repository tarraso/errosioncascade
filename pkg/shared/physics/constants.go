package physics

// Import constants from main config
// These are re-exported here for convenience within the physics package

// Tile types
const (
	TileEmpty       = 0
	TileSolid       = 1
	TileFallable    = 2
	TileWater       = 3
	TileWaterSource = 4
	TileFallenSolid = 5
)

// Tile dimensions
const (
	TileSize = 16
)

// Physics speeds
const (
	FallableSpeed = 10.0
)
