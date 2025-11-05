package physics

import "fmt"

// Tile types (constants from main package)
const (
	TileEmpty   = 0
	TileSolid   = 1
	TileFalling = 2
)

// Constants
const (
	TileSize     = 16
	FallingSpeed = 10.0
)

// FallingTile represents a tile that's currently falling
type FallingTile struct {
	GridX   int
	GridY   int
	OffsetY float64
	Falling bool
}

// TileManager manages falling tiles
type TileManager struct {
	fallingTiles map[string]*FallingTile
}

// NewTileManager creates a new tile manager
func NewTileManager() *TileManager {
	return &TileManager{
		fallingTiles: make(map[string]*FallingTile),
	}
}

// ActivateFallingTile activates a falling tile at the given grid position
func (tm *TileManager) ActivateFallingTile(gridX, gridY int) {
	key := fmt.Sprintf("%d,%d", gridX, gridY)
	if _, exists := tm.fallingTiles[key]; !exists {
		tm.fallingTiles[key] = &FallingTile{
			GridX:   gridX,
			GridY:   gridY,
			OffsetY: 0,
			Falling: true,
		}
	}
}

// CheckPlayerOnFallingTiles checks if player is standing on falling tiles and activates them
func (tm *TileManager) CheckPlayerOnFallingTiles(playerX, playerY, playerWidth, playerHeight float64, playerOnGround bool, level [][]int) {
	if !playerOnGround {
		return
	}

	// Check tiles directly under player's feet (one pixel below)
	feetY := int(playerY+playerHeight+1) / TileSize
	leftX := int(playerX) / TileSize
	rightX := int(playerX+playerWidth-1) / TileSize

	for x := leftX; x <= rightX; x++ {
		if feetY >= 0 && feetY < len(level) && x >= 0 && x < len(level[0]) {
			if level[feetY][x] == TileFalling {
				tm.ActivateFallingTile(x, feetY)
			}
		}
	}
}

// Update updates all falling tiles
func (tm *TileManager) Update(level [][]int) {
	for key, tile := range tm.fallingTiles {
		if tile.Falling {
			// Remove tile from level after it starts falling
			if tile.OffsetY > TileSize/4 {
				level[tile.GridY][tile.GridX] = TileEmpty
			}

			tile.OffsetY += FallingSpeed

			// Calculate the current grid position based on offset
			currentGridY := tile.GridY + int(tile.OffsetY)/TileSize

			// Check if there's a solid tile below
			belowGridY := currentGridY + 1
			if belowGridY >= len(level) {
				// Reached bottom of map - convert to solid at current position
				if currentGridY >= 0 && currentGridY < len(level) && tile.GridX >= 0 && tile.GridX < len(level[0]) {
					level[currentGridY][tile.GridX] = TileSolid
				}
				delete(tm.fallingTiles, key)
			} else if tile.GridX >= 0 && tile.GridX < len(level[0]) && belowGridY >= 0 && belowGridY < len(level) {
				// Check if there's a solid tile below
				if level[belowGridY][tile.GridX] == TileSolid {
					// Stop falling and place tile on top of the solid block
					if currentGridY >= 0 && currentGridY < len(level) {
						level[currentGridY][tile.GridX] = TileSolid
					}
					delete(tm.fallingTiles, key)
				}
			}
		}
	}
}

// GetFallingTiles returns the map of falling tiles for rendering
func (tm *TileManager) GetFallingTiles() map[string]*FallingTile {
	return tm.fallingTiles
}
