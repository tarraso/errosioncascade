package main

import (
	"ebitgame/physics"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// Renderer handles all drawing operations
type Renderer struct{}

// NewRenderer creates a new renderer
func NewRenderer() *Renderer {
	return &Renderer{}
}

// DrawBackground fills the screen with the sky color
func (r *Renderer) DrawBackground(screen *ebiten.Image) {
	screen.Fill(ColorSky)
}

// DrawTiles draws all level tiles with camera offset
func (r *Renderer) DrawTiles(screen *ebiten.Image, level [][]int, cameraX, cameraY float64) {
	for y, row := range level {
		for x, tile := range row {
			if tile == TileSolid {
				tileX := float64(x*TileSize) - cameraX
				tileY := float64(y*TileSize) - cameraY

				// Only draw tiles visible on screen
				if tileX+TileSize >= 0 && tileX < ScreenWidth && tileY+TileSize >= 0 && tileY < ScreenHeight {
					ebitenutil.DrawRect(screen, tileX, tileY, TileSize, TileSize, ColorTileSolid)
				}
			} else if tile == TileFallable {
				tileX := float64(x*TileSize) - cameraX
				tileY := float64(y*TileSize) - cameraY

				// Only draw tiles visible on screen
				if tileX+TileSize >= 0 && tileX < ScreenWidth && tileY+TileSize >= 0 && tileY < ScreenHeight {
					ebitenutil.DrawRect(screen, tileX, tileY, TileSize, TileSize, ColorTileFallable)
				}
			} else if tile == TileWater {
				tileX := float64(x*TileSize) - cameraX
				tileY := float64(y*TileSize) - cameraY

				// Only draw tiles visible on screen
				if tileX+TileSize >= 0 && tileX < ScreenWidth && tileY+TileSize >= 0 && tileY < ScreenHeight {
					ebitenutil.DrawRect(screen, tileX, tileY, TileSize, TileSize, ColorWater)
				}
			} else if tile == TileWaterSource {
				tileX := float64(x*TileSize) - cameraX
				tileY := float64(y*TileSize) - cameraY

				// Only draw tiles visible on screen
				if tileX+TileSize >= 0 && tileX < ScreenWidth && tileY+TileSize >= 0 && tileY < ScreenHeight {
					ebitenutil.DrawRect(screen, tileX, tileY, TileSize, TileSize, ColorWaterSource)
				}
			} else if tile == TileFallenSolid {
				tileX := float64(x*TileSize) - cameraX
				tileY := float64(y*TileSize) - cameraY

				// Only draw tiles visible on screen
				if tileX+TileSize >= 0 && tileX < ScreenWidth && tileY+TileSize >= 0 && tileY < ScreenHeight {
					ebitenutil.DrawRect(screen, tileX, tileY, TileSize, TileSize, ColorTileFallenSolid)
				}
			}
		}
	}
}

// DrawFallableTiles draws animated fallable tiles
func (r *Renderer) DrawFallableTiles(screen *ebiten.Image, fallableTiles map[string]*physics.FallingTile, cameraX, cameraY float64) {
	for _, tile := range fallableTiles {
		tileX := float64(tile.GridX*TileSize) - cameraX
		tileY := float64(tile.GridY*TileSize) + tile.OffsetY - cameraY

		// Only draw tiles visible on screen
		if tileX+TileSize >= 0 && tileX < ScreenWidth && tileY+TileSize >= 0 && tileY < ScreenHeight {
			ebitenutil.DrawRect(screen, tileX, tileY, TileSize, TileSize, ColorTileFallable)
		}
	}
}

// DrawPlayer draws the player with camera offset
func (r *Renderer) DrawPlayer(screen *ebiten.Image, playerX, playerY, playerWidth, playerHeight, cameraX, cameraY float64) {
	screenX := playerX - cameraX
	screenY := playerY - cameraY
	ebitenutil.DrawRect(screen, screenX, screenY, playerWidth, playerHeight, ColorPlayer)
}

// DrawDebugInfo draws debug information
func (r *Renderer) DrawDebugInfo(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "Arrow Keys / AD to move, Hold Space / W for rocket thrust")
}
