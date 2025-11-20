package game

import "image/color"

// Screen constants
const (
	ScreenWidth  = 1920
	ScreenHeight = 1080
)

// Tile constants
const (
	TileSize = 16
)

// Tile types
const (
	TileEmpty       = 0
	TileSolid       = 1
	TileFallable    = 2
	TileWater       = 3
	TileWaterSource = 4
	TileFallenSolid = 5 // Solid tile created from a fallen tile
)

// Physics constants
const (
	Gravity       = 0.5
	RocketThrust  = -0.8
	MoveSpeed     = 3.0
	MaxFallSpeed  = 10.0
	MaxRiseSpeed  = -12.0
	FallableSpeed = 10.0
	WaterFlowSpeed = 2.0
)

// Colors
var (
	ColorSky            = color.RGBA{135, 206, 235, 255}
	ColorTileSolid      = color.RGBA{139, 69, 19, 255}
	ColorTileFallable   = color.RGBA{128, 128, 128, 255}
	ColorTileFallenSolid = color.RGBA{100, 100, 100, 255} // Darker grey for fallen tiles
	ColorPlayer         = color.RGBA{255, 0, 0, 255}
	ColorWater          = color.RGBA{30, 144, 255, 180}
	ColorWaterSource    = color.RGBA{0, 100, 200, 255}
)
