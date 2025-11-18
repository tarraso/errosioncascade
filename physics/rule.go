package physics

// CellCoord represents a cell coordinate
type CellCoord struct {
	X, Y int
}

// PhysicsAction represents a change to be applied to the level
type PhysicsAction struct {
	X, Y     int
	NewValue int
}

// ChunkID identifies a chunk in the grid
type ChunkID struct {
	ChunkX, ChunkY int
}

// PhysicsRule defines the interface for physics rules
type PhysicsRule interface {
	// GetCellTypes returns which cell types this rule handles
	GetCellTypes() []int

	// IsCellType checks if a cell type is handled by this rule
	IsCellType(cellType int) bool

	// CanCellBeActivated checks if a cell should be processed
	CanCellBeActivated(x, y int, cellType int, level [][]int) bool

	// ExecuteCell performs physics simulation for one cell
	ExecuteCell(x, y int, cellType int, level [][]int) []PhysicsAction

	// GetPreferredPassesPerSecond returns desired execution frequency
	GetPreferredPassesPerSecond() float64

	// Init initializes the rule with level dimensions
	Init(levelWidth, levelHeight int)
}

// BaseRule provides common functionality for physics rules
type BaseRule struct {
	cellTypes             []int
	isCellType            []bool // Fast lookup: is this cell type handled by this rule?
	preferredPassesPerSec float64

	levelWidth  int
	levelHeight int
}

// NewBaseRule creates a new base rule
func NewBaseRule(cellTypes []int, preferredPPS float64) *BaseRule {
	return &BaseRule{
		cellTypes:             cellTypes,
		preferredPassesPerSec: preferredPPS,
	}
}

// Init initializes the rule with level dimensions
func (r *BaseRule) Init(levelWidth, levelHeight int) {
	r.levelWidth = levelWidth
	r.levelHeight = levelHeight

	// Build fast lookup table for cell types
	maxCellType := 0
	for _, ct := range r.cellTypes {
		if ct > maxCellType {
			maxCellType = ct
		}
	}
	r.isCellType = make([]bool, maxCellType+1)
	for _, ct := range r.cellTypes {
		r.isCellType[ct] = true
	}
}

// GetCellTypes returns the cell types this rule handles
func (r *BaseRule) GetCellTypes() []int {
	return r.cellTypes
}

// GetPreferredPassesPerSecond returns desired frequency
func (r *BaseRule) GetPreferredPassesPerSecond() float64 {
	return r.preferredPassesPerSec
}

// GetChunkID returns the chunk ID for a given coordinate
func GetChunkID(x, y, chunkSize int) ChunkID {
	return ChunkID{
		ChunkX: x / chunkSize,
		ChunkY: y / chunkSize,
	}
}

// IsCellType checks if a cell type is handled by this rule
func (r *BaseRule) IsCellType(cellType int) bool {
	if cellType < 0 || cellType >= len(r.isCellType) {
		return false
	}
	return r.isCellType[cellType]
}
