# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Run

```bash
# Build the game
go build -o ebitgame

# Run the game
./ebitgame
```

## Architecture Overview

This is a 2D platformer game built with Ebitengine (formerly Ebiten) featuring a time-scheduled parallel physics system.

### Core Components

- **main.go**: Entry point that initializes and runs the game loop
- **game.go**: Main `Game` struct that coordinates all components (player, camera, level, physics, renderer) and implements Ebitengine's `Game` interface (`Update()`, `Draw()`, `Layout()`)

### Physics System Architecture

The physics system uses a **time-scheduled, row-based parallel processing model** located in the `physics/` package:

**Key Design Principles:**
- **PhysicsScheduler** (`physics/scheduler.go`): Central coordinator that manages multiple physics rules and executes them in parallel using goroutines and worker pools
- **PhysicsRule Interface** (`physics/rule.go`): All physics behaviors implement this interface. Rules define which cell types they handle, activation conditions, and execution logic
- **Time-Based Scheduling**: Each rule runs at its preferred frequency (passes per second) - only rules whose time has come are executed each frame
- **RuleRunner** (`physics/scheduler.go`): Wraps each rule with timing info to control execution frequency

**Concurrency Model:**
- `processAllCellsParallel()` spawns worker goroutines (based on CPU count) to process rows in parallel
- Each worker scans all cells in its assigned rows, checking if each cell can be activated by the current rule
- **Double Buffering**: Physics reads from current level state, writes to `nextBuffer`, then swaps at frame end
- **Thread Safety**: Double buffering eliminates need for mutex during level reads/writes - workers read from stable `level` and write to separate `nextBuffer`
- **No Lock Contention**: Workers process different row ranges with no shared state

**Double Buffering Flow:**
1. Frame start: Copy `current` → `next` buffer (baseline state)
2. All rules read from `current` (stable, consistent state)
3. All actions write to `next` (no conflicts)
4. Frame end: Swap buffer pointers `current` ↔ `next` (no copying!)

**Physics Rules:**
- **WaterSourceRule** (`physics/waterrules.go`): Spawns water below water source tiles (10 passes/sec)
- **WaterFlowRule** (`physics/waterrules.go`): Handles water movement (down, then horizontal spread) (30 passes/sec)
- **FallableTileRule** (`physics/fallabletilesrule.go`): Manages falling tile physics with animation offsets (60 passes/sec)

**Manager Layer:**
- **PhysicsManager** (`physics/manager.go`): High-level API that creates the scheduler, registers all rules, and provides game-specific methods like `CheckPlayerOnFallableTiles()`

### Tile System

Tile constants defined in `physics/constants.go`:
- `TileEmpty = 0`
- `TileWall = 1`
- `TileWater = 2`
- `TileWaterSource = 3`
- `TileFallable = 4`
