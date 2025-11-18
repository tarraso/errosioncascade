package physics

import "fmt"

// PhysicsManager manages all physics using a single event-driven scheduler
type PhysicsManager struct {
	scheduler        *PhysicsScheduler
	fallableTileRule *FallableTileRule
	fallableTiles    map[string]*FallingTile // For fallable tile rendering
}

// NewPhysicsManager creates a new unified physics manager
func NewPhysicsManager(levelWidth, levelHeight int) *PhysicsManager {
	scheduler := NewPhysicsScheduler(16, 60.0) // 16x16 chunks, 60 FPS

	// Create and register all physics rules
	waterSourceRule := NewWaterSourceRule()
	waterFlowRule := NewWaterFlowRule()
	fallableTileRule := NewFallableTileRule()

	scheduler.AddRule(waterSourceRule, levelWidth, levelHeight)
	scheduler.AddRule(waterFlowRule, levelWidth, levelHeight)
	// Don't add fallableTileRule to scheduler - we'll call it directly

	return &PhysicsManager{
		scheduler:        scheduler,
		fallableTileRule: fallableTileRule,
		fallableTiles:    fallableTileRule.tiles,
	}
}

// Init initializes the physics manager with level data
func (pm *PhysicsManager) Init(level [][]int) {
	if len(level) == 0 {
		return
	}
	levelWidth := len(level[0])
	levelHeight := len(level)

	pm.scheduler.Init(levelWidth, levelHeight)

	// Copy initial level data into scheduler's buffer
	schedulerLevel := pm.scheduler.GetLevel()
	for y := range level {
		copy(schedulerLevel[y], level[y])
	}
}

// Update updates all physics
func (pm *PhysicsManager) Update() {
	level := pm.scheduler.GetLevel()

	// Process fallable tiles directly (not through scheduler)
	fallableTileActions := pm.fallableTileRule.Update(level)

	// Apply fallable tile actions immediately
	for _, action := range fallableTileActions {
		if action.Y >= 0 && action.Y < len(level) &&
		   action.X >= 0 && action.X < len(level[0]) {
			level[action.Y][action.X] = action.NewValue
		}
	}

	// Run scheduler to process water physics
	pm.scheduler.Tick()
}

// GetLevel returns the current level buffer for reading
func (pm *PhysicsManager) GetLevel() [][]int {
	return pm.scheduler.GetLevel()
}

// ActivateFallableTile activates a fallable tile at the given grid position
func (pm *PhysicsManager) ActivateFallableTile(gridX, gridY int) {
	key := fmt.Sprintf("%d,%d", gridX, gridY)
	if _, exists := pm.fallableTiles[key]; !exists {
		pm.fallableTiles[key] = &FallingTile{
			GridX:   gridX,
			GridY:   gridY,
			OffsetY: 0,
			Falling: true,
		}
	}
}

// CheckPlayerOnFallableTiles checks if player is standing on fallable tiles and activates them
func (pm *PhysicsManager) CheckPlayerOnFallableTiles(playerX, playerY, playerWidth, playerHeight float64, playerOnGround bool, level [][]int) {
	if !playerOnGround {
		return
	}

	// Check tiles directly under player's feet (one pixel below)
	feetY := int(playerY+playerHeight+1) / TileSize
	leftX := int(playerX) / TileSize
	rightX := int(playerX+playerWidth-1) / TileSize

	for x := leftX; x <= rightX; x++ {
		if feetY >= 0 && feetY < len(level) && x >= 0 && x < len(level[0]) {
			if level[feetY][x] == TileFallable {
				pm.ActivateFallableTile(x, feetY)
			}
		}
	}
}

// GetFallableTiles returns the map of fallable tiles for rendering
func (pm *PhysicsManager) GetFallableTiles() map[string]*FallingTile {
	return pm.fallableTiles
}
