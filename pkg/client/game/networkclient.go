package game

import (
	"erosioncascade/pkg/client/network"
	"erosioncascade/pkg/shared/protocol"
	"erosioncascade/pkg/shared/types"
	"fmt"
	"log"
	"sync"
	"time"
)

// NetworkClient manages the connection to the game server
type NetworkClient struct {
	conn *network.KCPConnection

	// Connection state
	connected    bool
	playerID     uint32
	connMutex    sync.RWMutex
	reconnecting bool
	reconnMutex  sync.Mutex

	// World state from server
	worldWidth  int
	worldHeight int
	viewport    types.Rect
	tileData    [][]int32
	stateMutex  sync.RWMutex

	// Players
	players      map[uint32]protocol.PlayerUpdate
	playersMutex sync.RWMutex

	// Interpolation buffer
	snapshots       []Snapshot
	snapshotMutex   sync.RWMutex
	interpolationMs int64

	// Frame tracking
	lastServerFrame uint64

	// Callbacks
	OnConnected    func(playerID uint32, worldWidth, worldHeight int)
	OnDisconnected func()
	OnStateUpdate  func()
}

// Snapshot represents the world state at a specific point in time
type Snapshot struct {
	Timestamp int64
	Players   map[uint32]protocol.PlayerUpdate
}

// NewNetworkClient creates a new network client
func NewNetworkClient(serverAddr string) *NetworkClient {
	nc := &NetworkClient{
		conn:            network.NewKCPConnection(serverAddr),
		players:         make(map[uint32]protocol.PlayerUpdate),
		snapshots:       make([]Snapshot, 0),
		interpolationMs: 100, // 100ms interpolation delay
	}

	// Setup connection callbacks
	nc.conn.OnConnected = nc.onConnected
	nc.conn.OnDisconnected = nc.onDisconnected
	nc.conn.OnMessage = nc.onMessage

	return nc
}

// Connect connects to the server
func (nc *NetworkClient) Connect(playerName string) error {
	if err := nc.conn.Connect(); err != nil {
		return err
	}

	// Send connect packet
	packet := &protocol.ClientConnectPacket{
		Type:       protocol.MsgClientConnect,
		PlayerName: playerName,
		Version:    protocol.ProtocolVersion,
	}

	data, err := protocol.EncodeClientConnect(packet)
	if err != nil {
		return err
	}

	return nc.conn.Send(data)
}

// Disconnect disconnects from the server
func (nc *NetworkClient) Disconnect() {
	nc.conn.Disconnect()
}

// TryReconnect attempts to reconnect to the server
func (nc *NetworkClient) TryReconnect(playerName string) error {
	// Prevent concurrent reconnection attempts
	nc.reconnMutex.Lock()
	if nc.reconnecting {
		nc.reconnMutex.Unlock()
		return fmt.Errorf("reconnection already in progress")
	}
	nc.reconnecting = true
	nc.reconnMutex.Unlock()

	defer func() {
		nc.reconnMutex.Lock()
		nc.reconnecting = false
		nc.reconnMutex.Unlock()
	}()

	// Ensure we are fully disconnected first
	nc.Disconnect()

	// Small delay to ensure cleanup
	time.Sleep(100 * time.Millisecond)

	// Create a new connection instance since the old one is closed
	// We need to preserve the address
	addr := nc.conn.GetAddress()
	if addr == "" {
		return fmt.Errorf("no server address configured")
	}

	nc.conn = network.NewKCPConnection(addr)

	// Re-setup callbacks
	nc.conn.OnConnected = nc.onConnected
	nc.conn.OnDisconnected = nc.onDisconnected
	nc.conn.OnMessage = nc.onMessage

	return nc.Connect(playerName)
}

// SendInput sends player input to the server
func (nc *NetworkClient) SendInput(input *protocol.InputState, frame uint64) error {
	packet := &protocol.ClientInputPacket{
		Type:      protocol.MsgClientInput,
		Frame:     frame,
		Timestamp: 0, // Will be set by protocol if needed
		Keys:      *input,
	}

	data, err := protocol.EncodeClientInput(packet)
	if err != nil {
		return err
	}

	return nc.conn.Send(data)
}

// IsConnected returns whether we're connected to the server
func (nc *NetworkClient) IsConnected() bool {
	nc.connMutex.RLock()
	defer nc.connMutex.RUnlock()
	return nc.connected
}

// GetPlayerID returns our player ID
func (nc *NetworkClient) GetPlayerID() uint32 {
	nc.connMutex.RLock()
	defer nc.connMutex.RUnlock()
	return nc.playerID
}

// GetStats returns current network statistics
func (nc *NetworkClient) GetStats() network.NetworkStats {
	return nc.conn.GetStats()
}

// GetWorldSize returns the world dimensions
func (nc *NetworkClient) GetWorldSize() (int, int) {
	nc.stateMutex.RLock()
	defer nc.stateMutex.RUnlock()
	return nc.worldWidth, nc.worldHeight
}

// GetViewport returns the current viewport
func (nc *NetworkClient) GetViewport() types.Rect {
	nc.stateMutex.RLock()
	defer nc.stateMutex.RUnlock()
	return nc.viewport
}

// GetTileData returns the current tile data
func (nc *NetworkClient) GetTileData() [][]int32 {
	nc.stateMutex.RLock()
	defer nc.stateMutex.RUnlock()
	return nc.tileData
}

// GetPlayers returns all players
func (nc *NetworkClient) GetPlayers() []protocol.PlayerUpdate {
	nc.playersMutex.RLock()
	defer nc.playersMutex.RUnlock()

	players := make([]protocol.PlayerUpdate, 0, len(nc.players))
	for _, p := range nc.players {
		players = append(players, p)
	}
	return players
}

// GetPlayer returns a specific player by ID
func (nc *NetworkClient) GetPlayer(id uint32) (protocol.PlayerUpdate, bool) {
	nc.playersMutex.RLock()
	defer nc.playersMutex.RUnlock()
	p, ok := nc.players[id]
	return p, ok
}

// GetInterpolatedPlayer returns the interpolated position for a player at the given render time
func (nc *NetworkClient) GetInterpolatedPlayer(id uint32, renderTime int64) (types.Vec2, bool) {
	nc.snapshotMutex.RLock()
	defer nc.snapshotMutex.RUnlock()

	if len(nc.snapshots) < 2 {
		return types.Vec2{}, false
	}

	// Find the two snapshots surrounding renderTime
	// Snapshots are sorted by timestamp (oldest first)
	
	// 1. If renderTime is older than our oldest snapshot, use the oldest
	if renderTime <= nc.snapshots[0].Timestamp {
		if p, ok := nc.snapshots[0].Players[id]; ok {
			return p.Position, true
		}
		return types.Vec2{}, false
	}

	// 2. If renderTime is newer than our newest snapshot, use the newest
	if renderTime >= nc.snapshots[len(nc.snapshots)-1].Timestamp {
		if p, ok := nc.snapshots[len(nc.snapshots)-1].Players[id]; ok {
			return p.Position, true
		}
		return types.Vec2{}, false
	}

	// 3. Find the two snapshots we are between
	for i := 0; i < len(nc.snapshots)-1; i++ {
		snapA := nc.snapshots[i]
		snapB := nc.snapshots[i+1]

		if renderTime >= snapA.Timestamp && renderTime < snapB.Timestamp {
			// We are between A and B
			playerA, okA := snapA.Players[id]
			playerB, okB := snapB.Players[id]

			if !okA || !okB {
				// Player missing in one of the snapshots, can't interpolate
				if okB {
					return playerB.Position, true
				}
				if okA {
					return playerA.Position, true
				}
				return types.Vec2{}, false
			}

			// Interpolate
			delta := float64(renderTime - snapA.Timestamp)
			total := float64(snapB.Timestamp - snapA.Timestamp)
			t := delta / total

			// Linear interpolation
			return types.Vec2{
				X: playerA.Position.X + (playerB.Position.X-playerA.Position.X)*t,
				Y: playerA.Position.Y + (playerB.Position.Y-playerA.Position.Y)*t,
			}, true
		}
	}

	return types.Vec2{}, false
}

// Connection callbacks

func (nc *NetworkClient) onConnected() {
	log.Println("Connected to server")
}

func (nc *NetworkClient) onDisconnected() {
	log.Println("Disconnected from server")

	nc.connMutex.Lock()
	nc.connected = false
	nc.connMutex.Unlock()

	if nc.OnDisconnected != nil {
		nc.OnDisconnected()
	}
}

func (nc *NetworkClient) onMessage(data []byte) {
	if len(data) == 0 {
		return
	}

	msgType := protocol.MessageType(data[0])
	log.Printf("onMessage: received message type %d (len=%d)", msgType, len(data))

	switch msgType {
	case protocol.MsgServerFullState:
		log.Printf("onMessage: routing to handleFullState")
		nc.handleFullState(data)
	case protocol.MsgServerUpdate:
		log.Printf("onMessage: routing to handleUpdate")
		nc.handleUpdate(data)
	default:
		log.Printf("Unknown message type: %d", msgType)
	}
}

func (nc *NetworkClient) handleFullState(data []byte) {
	packet, err := protocol.DecodeServerFullState(data)
	if err != nil {
		log.Printf("Failed to decode full state: %v", err)
		return
	}

	log.Printf("Connected! Received full state: playerID=%d, world=%dx%d, players=%d",
		packet.YourID, packet.WorldSize.Width, packet.WorldSize.Height, len(packet.Players))

	// Update connection state
	nc.connMutex.Lock()
	nc.connected = true
	nc.playerID = packet.YourID
	nc.connMutex.Unlock()

	// Update world state
	nc.stateMutex.Lock()
	nc.worldWidth = packet.WorldSize.Width
	nc.worldHeight = packet.WorldSize.Height
	nc.viewport = packet.Viewport
	nc.tileData = packet.TileData
	nc.lastServerFrame = packet.Frame
	nc.stateMutex.Unlock()

	// Update players
	nc.playersMutex.Lock()
	nc.players = make(map[uint32]protocol.PlayerUpdate)
	for _, p := range packet.Players {
		nc.players[p.ID] = p
	}
	nc.playersMutex.Unlock()

	// Notify callback
	if nc.OnConnected != nil {
		nc.OnConnected(packet.YourID, packet.WorldSize.Width, packet.WorldSize.Height)
	}

	if nc.OnStateUpdate != nil {
		nc.OnStateUpdate()
	}
}

func (nc *NetworkClient) handleUpdate(data []byte) {
	packet, err := protocol.DecodeServerUpdate(data)
	if err != nil {
		log.Printf("Failed to decode update: %v", err)
		return
	}

	nc.stateMutex.Lock()
	nc.lastServerFrame = packet.Frame

	// Update viewport if provided
	nc.viewport = packet.Viewport

	// Replace tile data if full viewport sent
	if len(packet.TileData) > 0 {
		nc.tileData = packet.TileData
		log.Printf("Received viewport update: (%d, %d) %dx%d", packet.Viewport.X, packet.Viewport.Y, packet.Viewport.W, packet.Viewport.H)
	}

	// Apply tile deltas
	for i := uint16(0); i < packet.DeltaCount; i++ {
		delta := packet.Deltas[i]
		// Delta coordinates are relative to viewport
		tileY := int(delta.Y)
		tileX := int(delta.X)

		if tileY >= 0 && tileY < len(nc.tileData) &&
			tileX >= 0 && tileX < len(nc.tileData[0]) {
			nc.tileData[tileY][tileX] = delta.NewValue
		}
	}
	nc.stateMutex.Unlock()

	// Update players
	nc.playersMutex.Lock()
	for i := uint8(0); i < packet.PlayerCount; i++ {
		p := packet.Players[i]
		nc.players[p.ID] = p
	}
	
	// Create snapshot for interpolation
	snapshot := Snapshot{
		Timestamp: time.Now().UnixMilli(),
		Players:   make(map[uint32]protocol.PlayerUpdate),
	}
	for _, p := range nc.players {
		snapshot.Players[p.ID] = p
	}
	nc.playersMutex.Unlock()
	
	// Add to snapshot buffer
	nc.snapshotMutex.Lock()
	nc.snapshots = append(nc.snapshots, snapshot)
	// Keep last 20 snapshots (approx 1 second at 20 updates/sec)
	if len(nc.snapshots) > 20 {
		nc.snapshots = nc.snapshots[len(nc.snapshots)-20:]
	}
	nc.snapshotMutex.Unlock()

	if nc.OnStateUpdate != nil {
		nc.OnStateUpdate()
	}
}
