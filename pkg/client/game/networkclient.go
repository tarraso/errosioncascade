package game

import (
	"erosioncascade/pkg/client/network"
	"erosioncascade/pkg/shared/protocol"
	"erosioncascade/pkg/shared/types"
	"log"
	"sync"
)

// NetworkClient manages the connection to the game server
type NetworkClient struct {
	conn *network.KCPConnection

	// Connection state
	connected bool
	playerID  uint32
	connMutex sync.RWMutex

	// World state from server
	worldWidth  int
	worldHeight int
	viewport    types.Rect
	tileData    [][]int32
	stateMutex  sync.RWMutex

	// Players
	players      map[uint32]protocol.PlayerUpdate
	playersMutex sync.RWMutex

	// Predicted positions for smooth remote player movement
	predictedPositions map[uint32]types.Vec2
	predictionMutex    sync.RWMutex

	// Frame tracking
	lastServerFrame uint64

	// Callbacks
	OnConnected    func(playerID uint32, worldWidth, worldHeight int)
	OnDisconnected func()
	OnStateUpdate  func()
}

// NewNetworkClient creates a new network client
func NewNetworkClient(serverAddr string) *NetworkClient {
	nc := &NetworkClient{
		conn:               network.NewKCPConnection(serverAddr),
		players:            make(map[uint32]protocol.PlayerUpdate),
		predictedPositions: make(map[uint32]types.Vec2),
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

// GetPredictedPosition returns the predicted position for a player
func (nc *NetworkClient) GetPredictedPosition(id uint32) (types.Vec2, bool) {
	nc.predictionMutex.RLock()
	defer nc.predictionMutex.RUnlock()
	pos, ok := nc.predictedPositions[id]
	return pos, ok
}

// UpdatePredictions updates predicted positions for all remote players
func (nc *NetworkClient) UpdatePredictions() {
	nc.playersMutex.RLock()
	nc.predictionMutex.Lock()

	for id, player := range nc.players {
		// Update predicted position by applying velocity
		predicted, exists := nc.predictedPositions[id]
		if !exists {
			// Initialize with server position
			predicted = player.Position
		}

		// Apply velocity for prediction
		predicted.X += player.Velocity.X
		predicted.Y += player.Velocity.Y

		nc.predictedPositions[id] = predicted
	}

	nc.predictionMutex.Unlock()
	nc.playersMutex.RUnlock()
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
	nc.predictionMutex.Lock()
	for i := uint8(0); i < packet.PlayerCount; i++ {
		p := packet.Players[i]
		nc.players[p.ID] = p
		// Reset predicted position to server position
		nc.predictedPositions[p.ID] = p.Position
	}
	nc.predictionMutex.Unlock()
	nc.playersMutex.Unlock()

	if nc.OnStateUpdate != nil {
		nc.OnStateUpdate()
	}
}
