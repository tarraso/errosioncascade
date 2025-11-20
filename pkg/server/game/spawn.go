package game

import (
	"erosioncascade/pkg/shared/physics"
	"log"
	"math/rand"
)

// SpawnConfig defines spawn location search parameters
type SpawnConfig struct {
	MaxAttempts  int // Maximum attempts to find spawn
	SafeRadius   int // Tiles around spawn that must be empty
	MinGroundDist int // Max distance to check for ground below
	MaxGroundDist int // Min distance for ground
}

// DefaultSpawnConfig returns default spawn configuration
func DefaultSpawnConfig() SpawnConfig {
	return SpawnConfig{
		MaxAttempts:  100,
		SafeRadius:   2,  // 5x5 area (2 tiles in each direction)
		MinGroundDist: 1,  // At least 1 tile below
		MaxGroundDist: 10, // Within 10 tiles below
	}
}

// FindEmptySpawnLocation finds a random empty location in the world near water sources
func (s *Server) FindEmptySpawnLocation() (float64, float64, bool) {
	config := DefaultSpawnConfig()
	level := s.physics.GetLevel()

	if len(level) == 0 || len(level[0]) == 0 {
		log.Println("Warning: Empty level, using default spawn")
		return 100.0, 100.0, false
	}

	worldWidth := len(level[0])
	worldHeight := len(level)

	// First, try to find water sources
	waterSources := s.findWaterSources(level)

	// If we have water sources, try spawning near them first
	if len(waterSources) > 0 {
		for attempt := 0; attempt < config.MaxAttempts; attempt++ {
			// Pick a random water source
			waterIdx := rand.Intn(len(waterSources))
			waterX, waterY := waterSources[waterIdx].X, waterSources[waterIdx].Y

			// Try to spawn within 20-50 tiles of this water source
			searchRadius := 20 + rand.Intn(30)
			offsetX := rand.Intn(searchRadius*2+1) - searchRadius
			offsetY := rand.Intn(searchRadius*2+1) - searchRadius

			x := waterX + offsetX
			y := waterY + offsetY

			// Bounds check
			if x < config.SafeRadius+5 || x >= worldWidth-(config.SafeRadius+5) ||
			   y < config.SafeRadius+5 || y >= worldHeight-(config.SafeRadius+5) {
				continue
			}

			// Check if this is a valid spawn location
			if s.isValidSpawnLocation(x, y, level, config) {
				worldX := float64(x*physics.TileSize + physics.TileSize/2)
				worldY := float64(y*physics.TileSize + physics.TileSize/2)
				log.Printf("Found spawn location near water at tile (%d, %d) = world (%.0f, %.0f)", x, y, worldX, worldY)
				return worldX, worldY, true
			}
		}
	}

	// Fallback: random spawn anywhere
	for attempt := 0; attempt < config.MaxAttempts; attempt++ {
		margin := config.SafeRadius + 5
		x := margin + rand.Intn(worldWidth-2*margin)
		y := margin + rand.Intn(worldHeight-2*margin)

		if s.isValidSpawnLocation(x, y, level, config) {
			worldX := float64(x*physics.TileSize + physics.TileSize/2)
			worldY := float64(y*physics.TileSize + physics.TileSize/2)
			log.Printf("Found spawn location at tile (%d, %d) = world (%.0f, %.0f)", x, y, worldX, worldY)
			return worldX, worldY, true
		}
	}

	// Fallback: return center of map if no valid spawn found
	log.Println("Warning: Could not find valid spawn location, using world center")
	centerX := float64(worldWidth/2) * physics.TileSize
	centerY := float64(worldHeight/2) * physics.TileSize
	return centerX, centerY, false
}

// WaterSourceLocation represents the position of a water source
type WaterSourceLocation struct {
	X, Y int
}

// findWaterSources scans the level and returns all water source locations
func (s *Server) findWaterSources(level [][]int) []WaterSourceLocation {
	sources := []WaterSourceLocation{}

	for y := 0; y < len(level); y++ {
		for x := 0; x < len(level[0]); x++ {
			if level[y][x] == physics.TileWaterSource {
				sources = append(sources, WaterSourceLocation{X: x, Y: y})
			}
		}
	}

	log.Printf("Found %d water sources in the world", len(sources))
	return sources
}

// isValidSpawnLocation checks if a tile location is safe for spawning
func (s *Server) isValidSpawnLocation(x, y int, level [][]int, config SpawnConfig) bool {
	worldHeight := len(level)
	worldWidth := len(level[0])

	// 1. Check safe radius around spawn point is empty
	for dy := -config.SafeRadius; dy <= config.SafeRadius; dy++ {
		for dx := -config.SafeRadius; dx <= config.SafeRadius; dx++ {
			checkX := x + dx
			checkY := y + dy

			// Out of bounds
			if checkY < 0 || checkY >= worldHeight || checkX < 0 || checkX >= worldWidth {
				return false
			}

			tileType := level[checkY][checkX]

			// Must be empty (no solid, water, fallable tiles)
			if tileType != physics.TileEmpty {
				return false
			}
		}
	}

	// 2. Check for ground below (within reasonable distance)
	foundGround := false
	for dy := config.MinGroundDist; dy <= config.MaxGroundDist; dy++ {
		checkY := y + dy

		if checkY >= worldHeight {
			break
		}

		tileType := level[checkY][x]

		// Found solid ground
		if tileType == physics.TileSolid || tileType == physics.TileFallenSolid {
			foundGround = true
			break
		}

		// Water or other tiles don't count as ground
		if tileType != physics.TileEmpty {
			return false
		}
	}

	if !foundGround {
		return false
	}

	// 3. Check no water sources or hazards above
	for dy := 1; dy <= 5; dy++ {
		checkY := y - dy

		if checkY < 0 {
			break
		}

		tileType := level[checkY][x]

		// Water source above is dangerous
		if tileType == physics.TileWaterSource {
			return false
		}
	}

	return true
}

// FindSpawnNearPosition finds a spawn location near a specific position (for respawn)
func (s *Server) FindSpawnNearPosition(targetX, targetY float64, radius int) (float64, float64, bool) {
	config := DefaultSpawnConfig()
	config.MaxAttempts = 50

	level := s.physics.GetLevel()
	worldWidth := len(level[0])
	worldHeight := len(level)

	// Convert world coordinates to tile coordinates
	targetTileX := int(targetX) / physics.TileSize
	targetTileY := int(targetY) / physics.TileSize

	for attempt := 0; attempt < config.MaxAttempts; attempt++ {
		// Random offset within radius
		offsetX := rand.Intn(radius*2+1) - radius
		offsetY := rand.Intn(radius*2+1) - radius

		x := targetTileX + offsetX
		y := targetTileY + offsetY

		// Bounds check
		if x < 0 || x >= worldWidth || y < 0 || y >= worldHeight {
			continue
		}

		if s.isValidSpawnLocation(x, y, level, config) {
			worldX := float64(x*physics.TileSize + physics.TileSize/2)
			worldY := float64(y*physics.TileSize + physics.TileSize/2)
			return worldX, worldY, true
		}
	}

	// Fallback to global random spawn
	return s.FindEmptySpawnLocation()
}
