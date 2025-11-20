# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Run

```bash
# Build both client and server
make all

# Run server (headless)
make run-server

# Run client (in separate terminal)
make run-client

# Or build individually
make client   # builds bin/ecclient
make server   # builds bin/ecserver
```

## Architecture Overview

**ErosionCascade** is a multiplayer 2D platformer with dynamic terrain physics (water flow, falling tiles) built on a client-server architecture using KCP/UDP networking.

### Core Components

**Client (`cmd/client/`, `pkg/client/`):**
- **main.go**: Client entry point, initializes Ebitengine window
- **game/game.go**: Main game loop with rendering and client-side prediction
- **game/networkclient.go**: KCP network client, handles server communication
- **game/player.go**: Player physics and input handling
- **game/renderer.go**: Tile and player rendering

**Server (`cmd/server/`, `pkg/server/`):**
- **main.go**: Server entry point, generates terrain and runs headless simulation
- **game/server.go**: Server game loop, physics simulation, player management
- **game/spawn.go**: Smart spawning system (near water sources)
- **network/kcp_listener.go**: KCP/UDP server with timeout detection

**Shared (`pkg/shared/`):**
- **physics/**: Deterministic physics engine (water flow, falling tiles)
- **protocol/**: Binary network protocol encoding/decoding
- **types/**: Common types (Vec2, PlayerState, etc.)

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
