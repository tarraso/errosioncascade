# ErosionCascade - Multiplayer Physics Platformer

A 2D platformer game with dynamic terrain physics (water flow and falling tiles), built for multiplayer with optimized client-server architecture.

![Game Screenshot](docs/screenshot.png)

## Features

- **Multiplayer Networking**: KCP/UDP low-latency networking (15-20ms)
- **Client-Server Architecture**: Separated client and server codebases
- **Dynamic Physics**: Water flow, falling tiles, player movement
- **Parallel Processing**: Multi-core CPU physics with 40% parallel efficiency
- **Client Prediction**: Smooth gameplay with server reconciliation

## Project Structure

```
erosioncascade/
├── cmd/
│   ├── client/         # Client executable
│   └── server/         # Server executable
├── pkg/
│   ├── shared/         # Shared code (physics, protocol, types)
│   ├── client/         # Client-only code (rendering, input, networking)
│   └── server/         # Server-only code (networking, world management)
├── docs/              # Documentation
└── bin/               # Built binaries
```

## Quick Start

### Build

```bash
# Build both client and server
make all

# Build client only
make client

# Build server only
make server
```

### Run

```bash
# Run client
make run-client

# Run server
make run-server

# Or directly
./bin/ecclient
./bin/ecserver
```

### Development

```bash
# Run tests
make test

# Run benchmarks
make bench

# Clean build artifacts
make clean
```

## Documentation

- [PROJECT_STATUS.md](docs/PROJECT_STATUS.md) - Current status and roadmap
- [CLAUDE.md](docs/CLAUDE.md) - Project instructions for AI assistance
- [PHYSICS_ARCHITECTURE.md](docs/PHYSICS_ARCHITECTURE.md) - Physics system design
- [MULTIPLAYER_ARCHITECTURE.md](docs/MULTIPLAYER_ARCHITECTURE.md) - Multiplayer design

## Performance

Current performance:
- 1,000 x 1,000 map: **60 FPS** (smooth gameplay)
- 5,000 x 5,000 map: **51 FPS** (playable)
- 20,000 x 20,000 map: **3.7 FPS** (too slow)
- Network latency: **15-20ms** (KCP/UDP)
- Parallel efficiency: **40%** on massive workloads

## Controls

- **Arrow Keys / AD**: Move horizontally
- **Space / W**: Rocket thrust (hold)

## Requirements

- Go 1.21+
- Ebitengine v2.9+
- kcp-go v5 (for networking)

## License

MIT

## Architecture Highlights

### Multiplayer Networking (Complete ✅)
- KCP/UDP reliable transport (low latency)
- Non-blocking server architecture
- Client-side prediction with server reconciliation
- Viewport-based updates (bandwidth efficient)
- Automatic dead client cleanup

### Physics System
- Time-scheduled physics (60 FPS)
- Row-based parallel processing
- Double buffering for thread safety
- Multiple physics rules (water flow, falling tiles)

### Future Plans
- Bandwidth optimization (delta compression)
- Better interpolation for remote players
- CPU physics optimization for larger maps
- Regional world sharding for massive scale

See [PROJECT_STATUS.md](docs/PROJECT_STATUS.md) for current status and roadmap.
