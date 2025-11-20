package physics

import (
	"fmt"
	"runtime"
	"testing"
)

// Benchmark helper: create a level filled with water
func createWaterLevel(width, height int) [][]int {
	level := make([][]int, height)
	for y := range level {
		level[y] = make([]int, width)
		for x := range level[y] {
			if y == 0 || y == height-1 || x == 0 || x == width-1 {
				level[y][x] = TileSolid
			} else if y < height/2 {
				level[y][x] = TileWater
			} else {
				level[y][x] = TileEmpty
			}
		}
	}
	return level
}

// Benchmark helper: create a level with fallable tiles
func createFallableLevel(width, height int) [][]int {
	level := make([][]int, height)
	for y := range level {
		level[y] = make([]int, width)
		for x := range level[y] {
			if y == height-1 {
				level[y][x] = TileSolid
			} else if y%3 == 0 {
				level[y][x] = TileFallable
			} else {
				level[y][x] = TileEmpty
			}
		}
	}
	return level
}

// BenchmarkWaterFlowSmall benchmarks water flow on a small level
func BenchmarkWaterFlowSmall(b *testing.B) {
	benchmarkWaterFlow(b, 64, 64)
}

// BenchmarkWaterFlowMedium benchmarks water flow on a medium level
func BenchmarkWaterFlowMedium(b *testing.B) {
	benchmarkWaterFlow(b, 256, 256)
}

// BenchmarkWaterFlowLarge benchmarks water flow on a large level
func BenchmarkWaterFlowLarge(b *testing.B) {
	benchmarkWaterFlow(b, 512, 512)
}

// BenchmarkWaterFlowHuge benchmarks water flow on a huge level
func BenchmarkWaterFlowHuge(b *testing.B) {
	benchmarkWaterFlow(b, 5000, 5000)
}

// BenchmarkWaterFlowMassive benchmarks water flow on a massive 20k x 20k level
func BenchmarkWaterFlowMassive(b *testing.B) {
	benchmarkWaterFlow(b, 20000, 20000)
}

func benchmarkWaterFlow(b *testing.B, width, height int) {
	level := createWaterLevel(width, height)

	scheduler := NewPhysicsScheduler(16, 60.0)
	waterFlowRule := NewWaterFlowRule()
	scheduler.AddRule(waterFlowRule, width, height)
	scheduler.Init(width, height)

	// Copy initial level data
	schedulerLevel := scheduler.GetLevel()
	for y := range level {
		copy(schedulerLevel[y], level[y])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scheduler.Tick()
	}
}

// BenchmarkWaterFlowParallelism benchmarks with different CPU counts
func BenchmarkWaterFlowParallelism(b *testing.B) {
	benchmarkParallelism(b, 256, 256)
}

// BenchmarkWaterFlowParallelismHuge benchmarks huge level with different CPU counts
func BenchmarkWaterFlowParallelismHuge(b *testing.B) {
	benchmarkParallelism(b, 5000, 5000)
}

// BenchmarkWaterFlowParallelismMassive benchmarks 20k x 20k level with different CPU counts
func BenchmarkWaterFlowParallelismMassive(b *testing.B) {
	benchmarkParallelism(b, 20000, 20000)
}

func benchmarkParallelism(b *testing.B, width, height int) {
	level := createWaterLevel(width, height)

	cpuCounts := []int{1, 2, 4, 8, runtime.NumCPU()}

	for _, numCPU := range cpuCounts {
		b.Run(fmt.Sprintf("CPUs=%d", numCPU), func(b *testing.B) {
			oldMaxProcs := runtime.GOMAXPROCS(numCPU)
			defer runtime.GOMAXPROCS(oldMaxProcs)

			scheduler := NewPhysicsScheduler(16, 60.0)
			waterFlowRule := NewWaterFlowRule()
			scheduler.AddRule(waterFlowRule, width, height)
			scheduler.Init(width, height)

			// Copy initial level data
			schedulerLevel := scheduler.GetLevel()
			for y := range level {
				copy(schedulerLevel[y], level[y])
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				scheduler.Tick()
			}
		})
	}
}

// BenchmarkFullPhysicsSystem benchmarks the complete physics system
func BenchmarkFullPhysicsSystem(b *testing.B) {
	benchmarkFullPhysics(b, 256, 256, 20)
}

// BenchmarkFullPhysicsSystemHuge benchmarks with a massive 5000x5000 level
func BenchmarkFullPhysicsSystemHuge(b *testing.B) {
	benchmarkFullPhysics(b, 5000, 5000, 100)
}

func benchmarkFullPhysics(b *testing.B, width, height, waterSourceSpacing int) {
	level := createWaterLevel(width, height)

	// Add water sources in a grid pattern
	for y := 10; y < height-10; y += waterSourceSpacing {
		for x := 10; x < width-10; x += waterSourceSpacing {
			level[y][x] = TileWaterSource
		}
	}

	scheduler := NewPhysicsScheduler(16, 60.0)

	// Add all rules
	waterSourceRule := NewWaterSourceRule()
	waterFlowRule := NewWaterFlowRule()

	scheduler.AddRule(waterSourceRule, width, height)
	scheduler.AddRule(waterFlowRule, width, height)
	scheduler.Init(width, height)

	// Copy initial level data
	schedulerLevel := scheduler.GetLevel()
	for y := range level {
		copy(schedulerLevel[y], level[y])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scheduler.Tick()
	}
}

// BenchmarkProcessAllCellsParallel directly benchmarks the parallel processing
func BenchmarkProcessAllCellsParallel(b *testing.B) {
	width, height := 256, 256
	level := createWaterLevel(width, height)

	scheduler := NewPhysicsScheduler(16, 60.0)
	waterFlowRule := NewWaterFlowRule()
	scheduler.AddRule(waterFlowRule, width, height)
	scheduler.Init(width, height)

	// Copy initial level data
	schedulerLevel := scheduler.GetLevel()
	for y := range level {
		copy(schedulerLevel[y], level[y])
	}

	runner := scheduler.runners[0]

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scheduler.processAllCellsParallel(runner, schedulerLevel)
	}
}

// BenchmarkMemoryAllocation benchmarks memory allocation overhead
func BenchmarkMemoryAllocation(b *testing.B) {
	width, height := 256, 256

	b.Run("CreateScheduler", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			scheduler := NewPhysicsScheduler(16, 60.0)
			waterFlowRule := NewWaterFlowRule()
			scheduler.AddRule(waterFlowRule, width, height)
			scheduler.Init(width, height)
		}
	})

	b.Run("CreateLevel", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = createWaterLevel(width, height)
		}
	})
}
