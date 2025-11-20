package physics

import (
	"fmt"
	"sync"
)

// FallingTile represents a tile that's currently falling
type FallingTile struct {
	GridX   int
	GridY   int
	OffsetY float64
	Falling bool
}

// FallableTileRule handles fallable tile physics
type FallableTileRule struct {
	*BaseRule
	tiles   map[string]*FallingTile
	tilesMu sync.RWMutex // Protects tiles map
}

// NewFallableTileRule creates a new fallable tile rule
func NewFallableTileRule() *FallableTileRule {
	return &FallableTileRule{
		// We don't use cell-based processing, we process all active tiles directly
		BaseRule: NewBaseRule([]int{}, 60.0),
		tiles:    make(map[string]*FallingTile),
	}
}

// CanCellBeActivated not used for fallable tiles
func (r *FallableTileRule) CanCellBeActivated(x, y int, cellType int, level [][]int) bool {
	return false
}

// ExecuteCell processes a single falling tile
func (r *FallableTileRule) ExecuteCell(x, y int, cellType int, level [][]int) []PhysicsAction {
	// This won't be called by the scheduler, we handle tiles directly in Update
	return nil
}

// Update processes all active falling tiles
func (r *FallableTileRule) Update(level [][]int) []PhysicsAction {
	r.tilesMu.RLock()
	tilesToProcess := make([]*FallingTile, 0, len(r.tiles))
	for _, tile := range r.tiles {
		tilesToProcess = append(tilesToProcess, tile)
	}
	r.tilesMu.RUnlock()

	allActions := make([]PhysicsAction, 0)

	for _, tile := range tilesToProcess {
		if !tile.Falling {
			continue
		}

		actions := r.processTile(tile, level)
		allActions = append(allActions, actions...)
	}

	return allActions
}

// processTile handles physics for a single falling tile
func (r *FallableTileRule) processTile(tile *FallingTile, level [][]int) []PhysicsAction {
	key := fmt.Sprintf("%d,%d", tile.GridX, tile.GridY)

	// Clear the original tile position when it starts falling (only once at offset=0)
	if tile.OffsetY == 0 && level[tile.GridY][tile.GridX] == TileFallable {
		// Don't increment offset yet - will do it next frame
		return []PhysicsAction{
			{X: tile.GridX, Y: tile.GridY, NewValue: TileEmpty},
		}
	}

	// Update tile offset based on environment
	if tile.GridY >= 0 && tile.GridY < len(level) &&
		tile.GridX >= 0 && tile.GridX < len(level[0]) &&
		level[tile.GridY][tile.GridX] == TileWater {
		// In water - slow down by 2x
		tile.OffsetY += FallableSpeed / 2.0
	} else {
		// Normal speed
		tile.OffsetY += FallableSpeed
	}

	// Check if tile has fallen far enough to move to next grid cell
	if tile.OffsetY >= TileSize {
		// Move to next grid cell
		newGridY := tile.GridY + 1

		// Check bounds - if fallen off world, land at current position
		if newGridY >= len(level) {
			r.tilesMu.Lock()
			delete(r.tiles, key)
			r.tilesMu.Unlock()
			return []PhysicsAction{
				{X: tile.GridX, Y: tile.GridY, NewValue: TileFallenSolid},
			}
		}

		// Check what's in the next cell
		nextCell := level[newGridY][tile.GridX]

		// Can fall through empty, water, and other fallable tiles
		if nextCell == TileEmpty || nextCell == TileWater || nextCell == TileFallable {
			// Move down one cell - update position and key in map
			r.tilesMu.Lock()
			oldKey := key
			delete(r.tiles, oldKey)

			tile.GridY = newGridY
			tile.OffsetY -= TileSize

			newKey := fmt.Sprintf("%d,%d", tile.GridX, tile.GridY)
			r.tiles[newKey] = tile
			r.tilesMu.Unlock()
			return nil
		} else {
			// Hit something solid (TileSolid, TileFallable, TileFallenSolid, etc) - land here
			r.tilesMu.Lock()
			delete(r.tiles, key)
			r.tilesMu.Unlock()
			return []PhysicsAction{
				{X: tile.GridX, Y: tile.GridY, NewValue: TileFallenSolid},
			}
		}
	}

	return nil
}
