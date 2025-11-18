package physics

import "math/rand"

// WaterSourceRule generates water from water source tiles
type WaterSourceRule struct {
	*BaseRule
}

// NewWaterSourceRule creates a new water source rule
func NewWaterSourceRule() *WaterSourceRule {
	return &WaterSourceRule{
		BaseRule: NewBaseRule([]int{TileWaterSource}, 10.0),
	}
}

// CanCellBeActivated checks if water can be spawned below the source
func (r *WaterSourceRule) CanCellBeActivated(x, y int, cellType int, level [][]int) bool {
	if y+1 >= len(level) {
		return false
	}
	return level[y+1][x] == TileEmpty
}

// ExecuteCell spawns water below the source
func (r *WaterSourceRule) ExecuteCell(x, y int, cellType int, level [][]int) []PhysicsAction {
	if y+1 >= len(level) {
		return nil
	}
	if level[y+1][x] == TileEmpty {
		return []PhysicsAction{
			{X: x, Y: y + 1, NewValue: TileWater},
		}
	}
	return nil
}

// WaterFlowRule handles water flow physics
type WaterFlowRule struct {
	*BaseRule
}

// NewWaterFlowRule creates a new water flow rule
func NewWaterFlowRule() *WaterFlowRule {
	return &WaterFlowRule{
		BaseRule: NewBaseRule([]int{TileWater}, 30.0),
	}
}

// CanCellBeActivated checks if water can move
func (r *WaterFlowRule) CanCellBeActivated(x, y int, cellType int, level [][]int) bool {
	if cellType != TileWater {
		return false
	}

	// Can activate if can move down
	if y+1 < len(level) && level[y+1][x] == TileEmpty {
		return true
	}

	// Can activate if can spread horizontally
	if x > 0 && level[y][x-1] == TileEmpty {
		return true
	}
	if x < len(level[0])-1 && level[y][x+1] == TileEmpty {
		return true
	}

	return false
}

// ExecuteCell performs water movement
func (r *WaterFlowRule) ExecuteCell(x, y int, cellType int, level [][]int) []PhysicsAction {
	if cellType != TileWater {
		return nil
	}

	// Try to flow down first
	if y+1 < len(level) && level[y+1][x] == TileEmpty {
		return []PhysicsAction{
			{X: x, Y: y + 1, NewValue: TileWater}, // destination
			{X: x, Y: y, NewValue: TileEmpty},     // source
		}
	}

	// If can't go down, try to spread horizontally
	canSpreadLeft := x > 0 && level[y][x-1] == TileEmpty
	canSpreadRight := x < len(level[0])-1 && level[y][x+1] == TileEmpty

	if canSpreadLeft && canSpreadRight {
		// Randomly choose left or right
		if rand.Intn(2) == 0 {
			return []PhysicsAction{
				{X: x - 1, Y: y, NewValue: TileWater},
				{X: x, Y: y, NewValue: TileEmpty},
			}
		} else {
			return []PhysicsAction{
				{X: x + 1, Y: y, NewValue: TileWater},
				{X: x, Y: y, NewValue: TileEmpty},
			}
		}
	} else if canSpreadLeft {
		return []PhysicsAction{
			{X: x - 1, Y: y, NewValue: TileWater},
			{X: x, Y: y, NewValue: TileEmpty},
		}
	} else if canSpreadRight {
		return []PhysicsAction{
			{X: x + 1, Y: y, NewValue: TileWater},
			{X: x, Y: y, NewValue: TileEmpty},
		}
	}

	return nil
}
