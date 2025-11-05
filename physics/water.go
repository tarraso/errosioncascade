package physics

import (
	"fmt"
	"math/rand"
)

// Additional tile types for water
const (
	TileWater       = 3
	TileWaterSource = 4
)

// WaterTile represents a water tile with flow state
type WaterTile struct {
	GridX   int
	GridY   int
	OffsetY float64
	Flowing bool
}

// WaterManager manages water physics
type WaterManager struct {
	waterTiles map[string]*WaterTile
	updateCounter int
}

// NewWaterManager creates a new water manager
func NewWaterManager() *WaterManager {
	return &WaterManager{
		waterTiles: make(map[string]*WaterTile),
	}
}

// AddWater adds a water tile at the given grid position
func (wm *WaterManager) AddWater(gridX, gridY int) {
	key := fmt.Sprintf("%d,%d", gridX, gridY)
	if _, exists := wm.waterTiles[key]; !exists {
		wm.waterTiles[key] = &WaterTile{
			GridX:   gridX,
			GridY:   gridY,
			OffsetY: 0,
			Flowing: true,
		}
	}
}

// Update updates water physics
func (wm *WaterManager) Update(level [][]int) {
	// Only update every other frame for more controlled flow
	wm.updateCounter++
	if wm.updateCounter%2 != 0 {
		return
	}

	// Generate water from sources only every 20 frames (much slower)
	if wm.updateCounter%20 == 0 {
		for y := 0; y < len(level); y++ {
			for x := 0; x < len(level[y]); x++ {
				if level[y][x] == TileWaterSource {
					// Try to spawn water below the source
					belowY := y + 1
					if belowY < len(level) && level[belowY][x] == TileEmpty {
						level[belowY][x] = TileWater
						wm.AddWater(x, belowY)
					}
				}
			}
		}
	}

	// Process existing water tiles
	processedThisFrame := make(map[string]bool)

	// Process from bottom to top so water settles correctly
	for y := len(level) - 1; y >= 0; y-- {
		for x := 0; x < len(level[y]); x++ {
			if level[y][x] == TileWater {
				key := fmt.Sprintf("%d,%d", x, y)
				if processedThisFrame[key] {
					continue
				}
				processedThisFrame[key] = true

				// Try to flow down first
				if y+1 < len(level) {
					belowTile := level[y+1][x]
					if belowTile == TileEmpty {
						// Move water down
						level[y][x] = TileEmpty
						level[y+1][x] = TileWater
						wm.AddWater(x, y+1)
						delete(wm.waterTiles, key)
						continue
					}
				}

				// If can't go down, try to spread horizontally to ONE direction only
				canSpreadLeft := x > 0 && level[y][x-1] == TileEmpty
				canSpreadRight := x < len(level[y])-1 && level[y][x+1] == TileEmpty

				// Only move to one direction, choose randomly
				if canSpreadLeft && canSpreadRight {
					// Randomly choose left or right
					if rand.Intn(2) == 0 {
						level[y][x] = TileEmpty
						level[y][x-1] = TileWater
						wm.AddWater(x-1, y)
						delete(wm.waterTiles, key)
					} else {
						level[y][x] = TileEmpty
						level[y][x+1] = TileWater
						wm.AddWater(x+1, y)
						delete(wm.waterTiles, key)
					}
				} else if canSpreadLeft {
					level[y][x] = TileEmpty
					level[y][x-1] = TileWater
					wm.AddWater(x-1, y)
					delete(wm.waterTiles, key)
				} else if canSpreadRight {
					level[y][x] = TileEmpty
					level[y][x+1] = TileWater
					wm.AddWater(x+1, y)
					delete(wm.waterTiles, key)
				}
			}
		}
	}

	// Clean up water tiles that are no longer water in the level
	for key, tile := range wm.waterTiles {
		if tile.GridY >= 0 && tile.GridY < len(level) &&
		   tile.GridX >= 0 && tile.GridX < len(level[0]) {
			if level[tile.GridY][tile.GridX] != TileWater {
				delete(wm.waterTiles, key)
			}
		} else {
			// Remove water that's outside the map
			delete(wm.waterTiles, key)
		}
	}
}

// GetWaterTiles returns the map of water tiles for rendering
func (wm *WaterManager) GetWaterTiles() map[string]*WaterTile {
	return wm.waterTiles
}
