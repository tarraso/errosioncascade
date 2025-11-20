# Ebitgame - 2D Platformer

A 2D platformer game built with [Ebitengine](https://ebitengine.org/) featuring event-driven physics simulation.

## Features

- Player movement and platforming mechanics
- Event-driven physics system with chunk-based parallel processing
- Dynamic water simulation (sources and flow)
- Fallable tiles that activate when stepped on
- Camera following system

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Building

```bash
go build -o ebitgame
```

### Running

```bash
./ebitgame
```

## Controls

- Arrow keys / WASD: Move player
- Space: Jump

## Architecture

The game uses a modular time-scheduled physics system where different physics rules (water flow, falling tiles) run at their own frequencies (10-60 passes per second). Physics are processed in parallel by dividing the level into row ranges, with double buffering for thread safety.

For detailed architecture documentation, see:
- [CLAUDE.md](CLAUDE.md) - Quick overview and guidance for Claude Code
- [PHYSICS_ARCHITECTURE.md](PHYSICS_ARCHITECTURE.md) - In-depth physics system documentation
