# Multiplayer Architecture: ErosionCascade

## Current Implementation (Phase 1: Complete ✅)

**Multiplayer game with KCP/UDP networking:**
- **Server**: Headless CPU physics simulation (1,000×1,000 - 5,000×5,000 maps)
- **Clients**: Client-side prediction with server reconciliation
- **Multiple concurrent players** in a shared, simulated physics world
- **KCP/UDP**: 15-20ms latency, reliable transport
- **Non-blocking architecture**: Fire-and-forget broadcasts

---

## Current Performance

| Metric | Target | Current | Status |
|--------|--------|---------|--------|
| Server world size | 5Kx5K | 1Kx1K - 5Kx5K | ✅ |
| Server FPS | 60 FPS | 60 FPS @ 1Kx1K | ✅ |
| Client FPS | 60 FPS | 60 FPS | ✅ |
| Network latency | <50ms | **15-20ms** | ✅✅ |
| Concurrent players | 10+ | 2-10 tested | ✅ |
| Connection timeout | <2s | 1-2s | ✅ |

**Networking:** KCP/UDP with viewport-based updates (bandwidth efficient)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    SERVER (Authoritative)                    │
│                    bin/ecserver (Headless)                   │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │         Full World: 1,000 × 1,000 tiles               │ │
│  │              (1 million cells)                          │ │
│  │                                                         │ │
│  │  CPU Physics (pkg/shared/physics):                     │ │
│  │  • Water flow physics (parallel)                       │ │
│  │  • Falling tile physics (parallel)                     │ │
│  │  • Player movement & collision                         │ │
│  │  • Smart spawning (near water sources)                │ │
│  │                                                         │ │
│  │  Performance: 16ms per frame @ 60 FPS                  │ │
│  └────────────────────────────────────────────────────────┘ │
│                           ▼                                  │
│  ┌────────────────────────────────────────────────────────┐ │
│  │     KCP/UDP Network (pkg/server/network)               │ │
│  │  • Per-player viewport tracking                        │ │
│  │  • Viewport-based updates (visible tiles only)         │ │
│  │  • Binary protocol encoding                            │ │
│  │  • Player state broadcast (non-blocking)               │ │
│  │  • Automatic timeout detection (1-2s)                  │ │
│  │                                                         │ │
│  │  Latency: 15-20ms (KCP/UDP)                            │ │
│  └────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
                             ▼
                    KCP/UDP (15-20ms latency)
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                  CLIENT (Predictive)                         │
│                    bin/ecclient (Ebitengine)                 │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │    Viewport Buffer (dynamic, server-provided)          │ │
│  │                                                         │ │
│  │  CPU Simulation (pkg/client/game):                     │ │
│  │  • Client-side prediction (local player)               │ │
│  │  • Server reconciliation (position sync)               │ │
│  │  • Smooth 60 FPS gameplay                              │ │
│  │  • Remote player interpolation                         │ │
│  │                                                         │ │
│  │  Performance: <1ms physics per frame                   │ │
│  └────────────────────────────────────────────────────────┘ │
│                           ▼                                  │
│  ┌────────────────────────────────────────────────────────┐ │
│  │         Rendering (Ebitengine pkg/client/game)         │ │
│  │  • 1920×1080 @ 60 FPS                                   │ │
│  │  • Tile rendering (viewport-based)                     │ │
│  │  • Player rendering (all players)                      │ │
│  │  • Camera follow                                        │ │
│  └────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

---

## Server Design

### Implementation (`pkg/server/game/server.go`)

```go
type Server struct {
    // World state
    worldWidth  int
    worldHeight int
    physics     *physics.PhysicsManager  // Shared deterministic physics

    // Networking (KCP/UDP)
    kcpListener *network.KCPListener

    // Players
    players      map[uint32]*PlayerState
    playersMutex sync.RWMutex

    // Per-player cameras (viewports)
    cameras      map[uint32]*ServerCamera

    // Game loop
    running      bool
    tickRate     time.Duration  // 60 FPS (16.67ms)
    frameCount   uint64
}

type PlayerState struct {
    ID       uint32
    Position types.Vec2
    Velocity types.Vec2
    Input    protocol.InputState
    Camera   *ServerCamera
    Name     string
}
```

### Server Game Loop (60 FPS)

```go
func (s *Server) Run() {
    ticker := time.NewTicker(16 * time.Millisecond) // ~60 FPS

    for s.running {
        <-ticker.C
        s.tick()
    }
}

func (s *Server) tick() {
    s.frameCount++

    // 1. Run physics simulation on entire world
    s.physics.Tick()

    // 2. Update all players with their inputs
    s.playersMutex.Lock()
    for _, player := range s.players {
        s.updatePlayerPhysics(player)
    }
    s.playersMutex.Unlock()

    // 3. Broadcast updates to all players (non-blocking)
    s.broadcastUpdates()
}

// Non-blocking broadcast using fire-and-forget goroutines
func (s *Server) broadcastUpdates() {
    s.playersMutex.RLock()
    sessionIDs := make([]uint32, 0, len(s.players))
    for sessionID := range s.players {
        sessionIDs = append(sessionIDs, sessionID)
    }
    s.playersMutex.RUnlock()

    // Send viewport updates to each player
    for _, sessionID := range sessionIDs {
        player := s.players[sessionID]
        camera := s.cameras[sessionID]

        // Get viewport tiles
        viewport := camera.GetViewport(player.Position.X, player.Position.Y,
                                      s.worldWidth, s.worldHeight)
        tileData := s.physics.GetViewportTiles(viewport)

        // Encode update packet
        update := protocol.ServerUpdatePacket{
            Frame:    s.frameCount,
            Viewport: viewport,
            TileData: tileData,
            Players:  s.getAllPlayerUpdates(),
        }

        data, _ := protocol.EncodeServerUpdate(&update)

        // Fire-and-forget send (non-blocking)
        go s.kcpListener.Send(sessionID, data)
    }
}
```

### Connection Management (`pkg/server/network/kcp_listener.go`)

**Timeout Detection:**
- Read deadline: 2 seconds (detects dead connections)
- Timeout checker: Runs every 500ms, disconnects clients with no messages for >1s
- Non-blocking sends: 100ms write deadline to prevent blocking on slow clients

```go
func (l *KCPListener) timeoutChecker() {
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()

    for l.running {
        <-ticker.C
        now := time.Now()

        // Find timed-out sessions
        l.mutex.RLock()
        timedOutSessions := make([]*KCPSession, 0)
        for _, session := range l.sessions {
            session.readMutex.RLock()
            lastRead := session.lastReadAt
            session.readMutex.RUnlock()

            if now.Sub(lastRead) > 1*time.Second {
                timedOutSessions = append(timedOutSessions, session)
            }
        }
        l.mutex.RUnlock()

        // Close timed out sessions
        for _, session := range timedOutSessions {
            log.Printf("Client timeout: session %d", session.ID)
            session.Close()
        }
    }
}
```

---

## Network Protocol

### Binary Protocol (`pkg/shared/protocol/`)

**Message Types:**
```go
const (
    MsgClientInput      MessageType = iota  // Client → Server
    MsgClientConnect                        // Client → Server
    MsgServerFullState                      // Server → Client (on connect)
    MsgServerUpdate                         // Server → Client (every frame)
)
```

**Packet Structures:**

```go
// Client sends input every frame
type ClientInputPacket struct {
    Type      MessageType
    Frame     uint64
    Timestamp int64
    Keys      InputState  // Left, Right, Jump
}

// Server sends full state on connect
type ServerFullStatePacket struct {
    Type      MessageType
    YourID    uint32
    Frame     uint64
    WorldSize Dimensions
    Viewport  Rect
    TileData  [][]int32    // Full viewport
    Players   []PlayerUpdate
}

// Server sends incremental updates
type ServerUpdatePacket struct {
    Type        MessageType
    Frame       uint64
    Viewport    Rect
    TileData    [][]int32      // Updated viewport (if changed)
    DeltaCount  uint16
    Deltas      []TileDelta    // Changed tiles
    PlayerCount uint8
    Players     []PlayerUpdate // All visible players
}
```

**Binary Encoding:**
- Little-endian byte order
- Fixed-size headers for fast parsing
- Length-prefixed messages (4 bytes uint32)
- Typical packet sizes:
  - Input: ~20 bytes
  - Full state: ~100KB (initial viewport)
  - Update: ~1-5KB (deltas + player states)

---

## Client Design

### Implementation (`pkg/client/game/`)

```go
type Game struct {
    // Networking
    netClient *NetworkClient
    connected bool

    // Local player state (for prediction)
    player *Player
    camera *Camera

    // Server state
    playerID    uint32
    levelWidth  int
    levelHeight int
    frameCount  uint64

    // Rendering
    renderer *Renderer
}
```

### Client Game Loop (60 FPS)

```go
func (g *Game) Update() error {
    if !g.connected {
        return nil
    }

    g.frameCount++

    // 1. Read local input
    input := ReadInput()

    // 2. Send input to server
    inputState := &protocol.InputState{
        Left:  input.Left,
        Right: input.Right,
        Jump:  input.Thrust,
    }
    g.netClient.SendInput(inputState, g.frameCount)

    // 3. Client-side prediction: apply input locally
    tileData := g.netClient.GetTileData()
    viewport := g.netClient.GetViewport()
    collisionChecker := physics.NewTileCollisionChecker(tileData, viewport.X, viewport.Y)

    g.player.Update(input, collisionChecker.CheckCollision)

    // 4. Update camera to follow predicted position
    px, py := g.player.GetPosition()
    g.camera.Follow(px, py, g.levelWidth, g.levelHeight)

    // 5. Update predictions for remote players
    g.netClient.UpdatePredictions()

    return nil
}
```

### Client-Side Prediction

**Why it's needed:**
- Network latency (15-20ms) would make controls feel sluggish
- Player would see their character lagging behind their inputs
- Game would feel unresponsive

**How it works:**
1. Client applies player input **immediately** (no waiting for server)
2. Client runs same physics simulation as server on local player
3. Server sends back authoritative position
4. If client prediction is off by >5 pixels, snap to server position

```go
func (g *Game) onStateUpdate() {
    if player, ok := g.netClient.GetPlayer(g.playerID); ok {
        // Only reconcile if there's significant difference
        localX, localY := g.player.GetPosition()
        dx := player.Position.X - localX
        dy := player.Position.Y - localY
        distance := dx*dx + dy*dy

        // If prediction is off by more than 5 pixels, snap to server
        if distance > 25 {
            log.Printf("Reconciling: client=(%.0f,%.0f) server=(%.0f,%.0f)",
                      localX, localY, player.Position.X, player.Position.Y)
            g.player.SetPosition(player.Position.X, player.Position.Y)
            g.player.SetVelocity(player.Velocity.X, player.Velocity.Y)
        }
    }
}
```

---

## Spawn System

### Smart Spawning (`pkg/server/game/spawn.go`)

Players spawn **near water sources** to ensure interesting starting positions:

```go
func (s *Server) FindEmptySpawnLocation() (float64, float64, bool) {
    level := s.physics.GetLevel()

    // Find all water sources in the world
    waterSources := s.findWaterSources(level)

    if len(waterSources) > 0 {
        // Try to spawn within 20-50 tiles of a random water source
        for attempt := 0; attempt < 100; attempt++ {
            waterIdx := rand.Intn(len(waterSources))
            waterX, waterY := waterSources[waterIdx].X, waterSources[waterIdx].Y

            searchRadius := 20 + rand.Intn(30)
            offsetX := rand.Intn(searchRadius*2+1) - searchRadius
            offsetY := rand.Intn(searchRadius*2+1) - searchRadius

            x := waterX + offsetX
            y := waterY + offsetY

            if s.isValidSpawnLocation(x, y, level, config) {
                return float64(x*TileSize), float64(y*TileSize), true
            }
        }
    }

    // Fallback: random spawn anywhere
    // ...
}
```

**Spawn validation:**
- 5x5 area around spawn must be empty
- Solid ground within 1-10 tiles below
- No water sources directly above
- Not too close to world edges

---

## Future Optimizations

### Phase 2: Bandwidth & Polish (1-2 weeks)

**Bandwidth optimization:**
- Delta compression (only send changed tiles)
- Run-length encoding for repeated tile values
- Chunk-based updates (16×16 tile chunks)

**Better interpolation:**
- Smoother remote player movement
- Velocity-based extrapolation
- Lag compensation

**Network statistics:**
- Packet loss tracking
- Jitter measurement
- Round-trip time (RTT) display

**Reconnection handling:**
- Auto-reconnect on disconnect
- Session resume (don't lose player position)
- Graceful degradation on poor connections

### Phase 3: Scalability (3-4 weeks)

**CPU physics optimization:**
- Better parallel efficiency (currently 40%)
- Spatial partitioning for large worlds
- Dirty rectangle tracking (only simulate active areas)

**Larger maps:**
- Support 10,000×10,000 @ 60 FPS
- Chunk loading/unloading
- Persistent world storage (database)

**More players:**
- Regional sharding (divide world into regions)
- Load balancing across multiple servers
- Area-of-interest filtering (only send nearby players)

---

## Quick Start

### Running Locally

```bash
# Terminal 1: Start server
make run-server

# Terminal 2: Start first client
make run-client

# Terminal 3: Start second client
./bin/ecclient
```

### Building for Deployment

```bash
# Build server for Linux
GOOS=linux GOARCH=amd64 go build -o ecserver ./cmd/server

# Deploy to server
scp ecserver user@server:/path/to/deployment/
ssh user@server "./ecserver"
```

---

## Performance Analysis

### Current Bottlenecks

**1. Physics Simulation (16ms @ 1Kx1K)**
- Parallel efficiency: 40% on 10-core CPU
- Room for optimization with better work distribution

**2. Large Maps (270ms @ 20Kx20K)**
- Need spatial partitioning to avoid simulating inactive areas
- Chunk-based simulation (only active chunks)

**3. Bandwidth (low priority)**
- Current implementation is already efficient with viewport-based updates
- Delta compression would help with large player counts

### Scalability Targets

| Map Size | Current FPS | Target FPS | Status |
|----------|-------------|------------|--------|
| 1Kx1K | 60 FPS | 60 FPS | ✅ |
| 5Kx5K | 51 FPS | 60 FPS | Close |
| 10Kx10K | ~20 FPS | 60 FPS | Needs optimization |
| 20Kx20K | 3.7 FPS | 30+ FPS | Needs major optimization |

**Path to 60 FPS @ 10Kx10K:**
1. Spatial partitioning (only simulate active chunks)
2. Better parallel distribution
3. Chunk sleeping (freeze inactive areas)
4. Optimize memory access patterns

---

*Last Updated: 2025-11-20*
*Status: Multiplayer Networking Complete ✅*
*Next Phase: Optimization & Polish 📋*
