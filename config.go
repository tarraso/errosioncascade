package main

import "image/color"

// Screen constants
const (
	ScreenWidth  = 1280
	ScreenHeight = 720
)

// Tile constants
const (
	TileSize = 32
)

// Tile types
const (
	TileEmpty   = 0
	TileSolid   = 1
	TileFalling = 2
)

// Physics constants
const (
	Gravity       = 0.5
	RocketThrust  = -0.8
	MoveSpeed     = 3.0
	MaxFallSpeed  = 10.0
	MaxRiseSpeed  = -12.0
	FallingSpeed  = 10.0
)

// Colors
var (
	ColorSky          = color.RGBA{135, 206, 235, 255}
	ColorTileSolid    = color.RGBA{139, 69, 19, 255}
	ColorTileFalling  = color.RGBA{128, 128, 128, 255}
	ColorPlayer       = color.RGBA{255, 0, 0, 255}
)
