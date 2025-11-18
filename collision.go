package main

// CheckTileCollision checks if a bounding box collides with solid tiles in the level
func CheckTileCollision(x, y, width, height float64, level [][]int) bool {
	// Check all four corners of the bounding box
	corners := []struct{ x, y float64 }{
		{x, y},                  // top-left
		{x + width, y},          // top-right
		{x, y + height},         // bottom-left
		{x + width, y + height}, // bottom-right
	}

	for _, corner := range corners {
		tileX := int(corner.x) / TileSize
		tileY := int(corner.y) / TileSize

		// Check bounds
		if tileY < 0 || tileY >= len(level) || tileX < 0 || tileX >= len(level[0]) {
			continue
		}

		tile := level[tileY][tileX]
		if tile == TileSolid || tile == TileFallable || tile == TileFallenSolid {
			return true
		}
	}

	return false
}
