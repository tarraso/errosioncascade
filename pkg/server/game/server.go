package game

import (
	"erosioncascade/pkg/server/network"
	"erosioncascade/pkg/shared/physics"
	"erosioncascade/pkg/shared/protocol"
	"erosioncascade/pkg/shared/types"
	"log"
	"sync"
	"time"
)

// Server represents the game server
type Server struct {
	// World state
	worldWidth  int
	worldHeight int
	physics     *physics.PhysicsManager

	// Networking (KCP/UDP)
	kcpListener *network.KCPListener

	// Player management
	players         map[uint32]*PlayerSession // playerID -> session
	sessionToPlayer map[uint32]uint32         // sessionID -> playerID
	playersMutex    sync.RWMutex
	nextPlayerID    uint32

	// Frame tracking
	currentFrame uint64
	tickRate     time.Duration

	// Bandwidth optimization
	accumulatedChanges map[types.Vec2]int32 // coord -> new value

	// Running state
	running bool
	done    chan struct{}
}

// PlayerSession represents a connected player
type PlayerSession struct {
	ID             uint32
	Name           string
	State          types.PlayerState
	Camera         *ServerCamera
	LastViewport   types.Rect // Track last sent viewport
	LastMessageAt  time.Time  // Track when last message received
	Ping           int64      // Ping in milliseconds
}

// NewServer creates a new game server
func NewServer(worldWidth, worldHeight int, listenAddr string) *Server {
	physicsManager := physics.NewPhysicsManager(worldWidth, worldHeight)
	kcpListener := network.NewKCPListener(listenAddr)

	server := &Server{
		worldWidth:         worldWidth,
		worldHeight:        worldHeight,
		physics:            physicsManager,
		kcpListener:        kcpListener,
		players:            make(map[uint32]*PlayerSession),
		sessionToPlayer:    make(map[uint32]uint32),
		nextPlayerID:       1,
		tickRate:           time.Second / protocol.ServerTickRate,
		accumulatedChanges: make(map[types.Vec2]int32),
		done:               make(chan struct{}),
	}

	// Setup network callbacks
	kcpListener.OnConnect = server.onKCPClientConnect
	kcpListener.OnDisconnect = server.onClientDisconnect
	kcpListener.OnMessage = server.onClientMessage

	return server
}

// Start starts the server game loop
func (s *Server) Start(levelData [][]int) error {
	log.Printf("Starting server: %dx%d world @ %d FPS", s.worldWidth, s.worldHeight, protocol.ServerTickRate)

	// Initialize physics with level data
	s.physics.Init(levelData)

	// Start KCP network listener
	if err := s.kcpListener.Start(); err != nil {
		return err
	}

	s.running = true

	// Start game loop
	go s.gameLoop()

	return nil
}

// Stop stops the server
func (s *Server) Stop() {
	log.Println("Stopping server...")
	s.running = false
	close(s.done)
}

// gameLoop runs the main server update loop at 60 FPS
func (s *Server) gameLoop() {
	ticker := time.NewTicker(s.tickRate)
	defer ticker.Stop()

	for s.running {
		select {
		case <-ticker.C:
			s.tick()
		case <-s.done:
			return
		}
	}
}

// tick processes one server frame
func (s *Server) tick() {
	s.currentFrame++

	// 1. Update physics simulation
	s.physics.Update()

	// Accumulate changes for bandwidth optimization
	changes := s.physics.GetTileChanges()
	for _, change := range changes {
		// Store the latest value for this coordinate
		// We use Vec2 as key (float64) but cast to int for map key
		// Actually, let's use a struct key or string key, or just types.Vec2 if it works as key
		// types.Vec2 contains float64 which is risky for map keys, but here coordinates are integers.
		// Let's cast to int for safety.
		key := types.Vec2{X: float64(change.X), Y: float64(change.Y)}
		s.accumulatedChanges[key] = int32(change.NewValue)
	}

	// 2. Update player collisions
	level := s.physics.GetLevel()
	s.playersMutex.Lock()
	for _, player := range s.players {
		// Check for fallable tiles under player
		px, py := player.State.Position.X, player.State.Position.Y
		s.physics.CheckPlayerOnFallableTiles(px, py, player.State.Width, player.State.Height, player.State.OnGround, level)
	}
	s.playersMutex.Unlock()

	// 3. Broadcast updates to clients every 3 frames (20 FPS)
	if s.currentFrame%3 == 0 {
		s.broadcastUpdates()
	}
}

// AddPlayer adds a new player to the server
func (s *Server) AddPlayer(name string, x, y float64) uint32 {
	s.playersMutex.Lock()
	defer s.playersMutex.Unlock()

	playerID := s.nextPlayerID
	s.nextPlayerID++

	player := &PlayerSession{
		ID:   playerID,
		Name: name,
		State: types.PlayerState{
			ID: playerID,
			Position: types.Vec2{
				X: x,
				Y: y,
			},
			Width:  40,
			Height: 60,
		},
	}

	s.players[playerID] = player

	log.Printf("Player %d (%s) joined at (%.0f, %.0f)", playerID, name, x, y)

	return playerID
}

// RemovePlayer removes a player from the server
func (s *Server) RemovePlayer(playerID uint32) {
	s.playersMutex.Lock()
	defer s.playersMutex.Unlock()

	if player, exists := s.players[playerID]; exists {
		log.Printf("Player %d (%s) left", playerID, player.Name)
		delete(s.players, playerID)
	}
}

// GetLevel returns the current level state
func (s *Server) GetLevel() [][]int {
	return s.physics.GetLevel()
}

// GetPlayers returns all connected players
func (s *Server) GetPlayers() []types.PlayerState {
	s.playersMutex.RLock()
	defer s.playersMutex.RUnlock()

	states := make([]types.PlayerState, 0, len(s.players))
	for _, player := range s.players {
		states = append(states, player.State)
	}

	return states
}

// GetCurrentFrame returns the current server frame number
func (s *Server) GetCurrentFrame() uint64 {
	return s.currentFrame
}
// Network callback handlers

// onKCPClientConnect handles new KCP client connections
func (s *Server) onKCPClientConnect(session *network.KCPSession) {
	log.Printf("KCP client connected: session %d", session.ID)
	// Wait for connect packet from client
}

// onClientDisconnect handles client disconnections
func (s *Server) onClientDisconnect(sessionID uint32) {
	s.playersMutex.Lock()
	defer s.playersMutex.Unlock()

	// Find player by session ID
	if playerID, exists := s.sessionToPlayer[sessionID]; exists {
		if player, ok := s.players[playerID]; ok {
			log.Printf("Player %d (%s) disconnected", playerID, player.Name)
			delete(s.players, playerID)
		}
		delete(s.sessionToPlayer, sessionID)
	}
}

// onClientMessage handles messages from clients
func (s *Server) onClientMessage(sessionID uint32, data []byte) {
	if len(data) == 0 {
		return
	}

	// Update last message timestamp for ping tracking
	s.playersMutex.Lock()
	if playerID, ok := s.sessionToPlayer[sessionID]; ok {
		if player, ok := s.players[playerID]; ok {
			now := time.Now()
			if !player.LastMessageAt.IsZero() {
				player.Ping = now.Sub(player.LastMessageAt).Milliseconds()
			}
			player.LastMessageAt = now
		}
	}
	s.playersMutex.Unlock()

	msgType := protocol.MessageType(data[0])

	switch msgType {
	case protocol.MsgClientConnect:
		s.handleClientConnect(sessionID, data)
	case protocol.MsgClientInput:
		s.handleClientInput(sessionID, data)
	default:
		log.Printf("Unknown message type from session %d: %d", sessionID, msgType)
	}
}

// handleClientConnect handles client connect messages
func (s *Server) handleClientConnect(sessionID uint32, data []byte) {
	packet, err := protocol.DecodeClientConnect(data)
	if err != nil {
		log.Printf("Failed to decode connect packet: %v", err)
		return
	}

	// Check protocol version
	if packet.Version != protocol.ProtocolVersion {
		log.Printf("Client protocol mismatch: got %d, expected %d", packet.Version, protocol.ProtocolVersion)
		return
	}

	// Create player
	s.playersMutex.Lock()
	playerID := s.nextPlayerID
	s.nextPlayerID++
	s.playersMutex.Unlock()

	// Find spawn location
	var spawnX, spawnY float64
	var found bool

	s.playersMutex.RLock()
	playerCount := len(s.players)
	var firstPlayerX, firstPlayerY float64
	if playerCount > 0 {
		// Get first player's position
		for _, p := range s.players {
			firstPlayerX = p.State.Position.X
			firstPlayerY = p.State.Position.Y
			break
		}
	}
	s.playersMutex.RUnlock()

	if playerCount == 0 {
		// First player - spawn anywhere
		spawnX, spawnY, found = s.FindEmptySpawnLocation()
	} else {
		// Subsequent players - spawn within 40 tiles of first player
		spawnX, spawnY, found = s.FindSpawnNearPosition(firstPlayerX, firstPlayerY, 40)
		if !found {
			// Fallback to random spawn if can't find spot near first player
			spawnX, spawnY, found = s.FindEmptySpawnLocation()
		}
	}

	if !found {
		log.Printf("Warning: Using fallback spawn for player %d", playerID)
	}

	// Create camera for player
	// Screen is 1920x1080 pixels = 120x67.5 tiles
	// Use 140x90 tiles viewport for buffer zone (10 tiles margin on each side)
	camera := NewServerCamera(playerID, 140, 90)
	camera.UpdatePosition(spawnX, spawnY)

	player := &PlayerSession{
		ID:   playerID,
		Name: packet.PlayerName,
		State: types.PlayerState{
			ID: playerID,
			Position: types.Vec2{
				X: spawnX,
				Y: spawnY,
			},
			Width:  40,
			Height: 60,
		},
		Camera: camera,
	}

	s.playersMutex.Lock()
	s.players[playerID] = player
	s.sessionToPlayer[sessionID] = playerID
	s.playersMutex.Unlock()

	log.Printf("Player %d (%s) joined at (%.0f, %.0f)", playerID, packet.PlayerName, spawnX, spawnY)

	// Send full state to new player
	s.sendFullState(sessionID, playerID)
}

// handleClientInput handles client input messages
func (s *Server) handleClientInput(sessionID uint32, data []byte) {
	packet, err := protocol.DecodeClientInput(data)
	if err != nil {
		log.Printf("Failed to decode input packet: %v", err)
		return
	}

	// Find player
	s.playersMutex.RLock()
	playerID, exists := s.sessionToPlayer[sessionID]
	if !exists {
		s.playersMutex.RUnlock()
		log.Printf("Session %d not found in sessionToPlayer map", sessionID)
		return
	}
	player, ok := s.players[playerID]
	s.playersMutex.RUnlock()

	if !ok {
		log.Printf("Player %d not found in players map", playerID)
		return
	}

	// Apply input to player state
	// Log only when there's actual input
	if packet.Keys.Left || packet.Keys.Right || packet.Keys.Jump {
		log.Printf("Input for player %d: L=%v R=%v J=%v", playerID, packet.Keys.Left, packet.Keys.Right, packet.Keys.Jump)
	}

	// Horizontal movement
	if packet.Keys.Left {
		player.State.Velocity.X = -3.0
	} else if packet.Keys.Right {
		player.State.Velocity.X = 3.0
	} else {
		player.State.Velocity.X = 0
	}

	// Vertical movement (thrust)
	if packet.Keys.Jump {
		player.State.Velocity.Y += -0.8 // Rocket thrust
		if player.State.Velocity.Y < -12.0 {
			player.State.Velocity.Y = -12.0
		}
	} else {
		// Apply gravity
		player.State.Velocity.Y += 0.5
		if player.State.Velocity.Y > 10.0 {
			player.State.Velocity.Y = 10.0
		}
	}

	// Get level for collision checks
	level := s.physics.GetLevel()

	// Check if player is stuck in a solid tile and push them up
	maxPushAttempts := 10
	for i := 0; i < maxPushAttempts; i++ {
		if !s.checkCollision(player, level) {
			break
		}
		// Push player up by 1 pixel
		player.State.Position.Y -= 1
	}

	// Apply horizontal movement with collision
	oldX := player.State.Position.X
	player.State.Position.X += player.State.Velocity.X
	if s.checkCollision(player, level) {
		// Collision detected, revert X movement
		player.State.Position.X = oldX
		player.State.Velocity.X = 0
	}

	// Apply vertical movement with collision
	oldY := player.State.Position.Y
	player.State.Position.Y += player.State.Velocity.Y
	if s.checkCollision(player, level) {
		// Collision detected, revert Y movement
		player.State.Position.Y = oldY
		if player.State.Velocity.Y > 0 {
			// Was moving down, now on ground
			player.State.OnGround = true
		}
		player.State.Velocity.Y = 0
	} else {
		// Check if standing on ground (1 pixel below)
		player.State.Position.Y += 1
		if s.checkCollision(player, level) {
			player.State.OnGround = true
		} else {
			player.State.OnGround = false
		}
		player.State.Position.Y -= 1
	}

	if oldX != player.State.Position.X || oldY != player.State.Position.Y {
		log.Printf("Player %d moved from (%.0f, %.0f) to (%.0f, %.0f)", playerID, oldX, oldY, player.State.Position.X, player.State.Position.Y)
	}

	// Update camera to follow player
	player.Camera.Follow(player.State.Position.X, player.State.Position.Y, s.worldWidth, s.worldHeight)
}

// checkCollision checks if the player collides with any solid tiles
func (s *Server) checkCollision(player *PlayerSession, level [][]int) bool {
	// Player bounding box
	left := player.State.Position.X
	right := player.State.Position.X + player.State.Width
	top := player.State.Position.Y
	bottom := player.State.Position.Y + player.State.Height

	// Convert to tile coordinates
	tileLeft := int(left / 16)
	tileRight := int(right / 16)
	tileTop := int(top / 16)
	tileBottom := int(bottom / 16)

	// Check all tiles that overlap with the player
	for ty := tileTop; ty <= tileBottom; ty++ {
		for tx := tileLeft; tx <= tileRight; tx++ {
			// Bounds check
			if ty < 0 || ty >= len(level) || tx < 0 || tx >= len(level[0]) {
				continue
			}

			// Check if tile is solid
			tileType := level[ty][tx]
			if tileType == 1 { // TileSolid
				return true
			}
		}
	}

	return false
}

// sendFullState sends the full game state to a client
func (s *Server) sendFullState(sessionID, playerID uint32) {
	s.playersMutex.RLock()
	player, ok := s.players[playerID]
	if !ok {
		s.playersMutex.RUnlock()
		return
	}
	viewport := player.Camera.GetViewportRect(s.worldWidth, s.worldHeight)
	s.playersMutex.RUnlock()

	// Get viewport tile data
	level := s.physics.GetLevel()
	tileData := player.Camera.GetVisibleTiles(level, s.worldWidth, s.worldHeight)

	// Get all player states
	players := s.GetPlayers()
	playerUpdates := make([]protocol.PlayerUpdate, len(players))
	for i, p := range players {
		playerUpdates[i] = protocol.PlayerUpdate{
			ID:       p.ID,
			Position: p.Position,
			Velocity: p.Velocity,
			State:    0, // TODO: encode state flags
		}
	}

	// Build packet
	packet := &protocol.ServerFullStatePacket{
		Type:   protocol.MsgServerFullState,
		Frame:  s.currentFrame,
		YourID: playerID,
		WorldSize: types.WorldSize{
			Width:  s.worldWidth,
			Height: s.worldHeight,
		},
		Viewport:  viewport,
		TileData:  tileData,
		Players:   playerUpdates,
	}

	// Encode and send
	data, err := protocol.EncodeServerFullState(packet)
	if err != nil {
		log.Printf("Failed to encode full state: %v", err)
		return
	}

	// Send in goroutine to avoid blocking
	go func(sid uint32, d []byte) {
		if err := s.kcpListener.Send(sid, d); err != nil {
			log.Printf("Failed to send full state: %v", err)
		}
	}(sessionID, data)
}

// broadcastUpdates sends state updates to all connected clients
func (s *Server) broadcastUpdates() {
	// Get all players for this update
	players := s.GetPlayers()
	playerUpdates := make([]protocol.PlayerUpdate, len(players))
	for i, p := range players {
		playerUpdates[i] = protocol.PlayerUpdate{
			ID:       p.ID,
			Position: p.Position,
			Velocity: p.Velocity,
			State:    0,
		}
	}

	if s.currentFrame%60 == 0 { // Log once per second
		log.Printf("Broadcasting %d players", len(playerUpdates))
		for _, p := range playerUpdates {
			// Get ping for this player
			var ping int64
			if player, ok := s.players[p.ID]; ok {
				ping = player.Ping
			}
			log.Printf("  - Player %d at (%.0f, %.0f) ping: %dms", p.ID, p.Position.X, p.Position.Y, ping)
		}
	}

	// Get level data from physics
	level := s.physics.GetLevel()

	// Send personalized updates to each connected session
	// Send full viewport 20 times per second (every 3 frames)
	// With delta compression, we can send full viewport much less frequently if nothing changed
	// But for now, let's keep the logic: if viewport moved, send full. If not, send deltas.
	
	s.playersMutex.RLock()
	for sessionID, playerID := range s.sessionToPlayer {
		player, ok := s.players[playerID]
		if !ok {
			continue
		}

		// Get current viewport for this player
		currentViewport := player.Camera.GetViewportRect(s.worldWidth, s.worldHeight)

		var tileData [][]int32
		var deltas []protocol.TileDelta
		
		// Check if viewport moved
		viewportMoved := currentViewport.X != player.LastViewport.X || 
						 currentViewport.Y != player.LastViewport.Y ||
						 currentViewport.W != player.LastViewport.W ||
						 currentViewport.H != player.LastViewport.H

		if viewportMoved {
			// Viewport moved - must send full update
			tileData = player.Camera.GetVisibleTiles(level, s.worldWidth, s.worldHeight)
			player.LastViewport = currentViewport
		} else {
			// Viewport didn't move - send deltas
			// Filter accumulated changes for this viewport
			deltas = make([]protocol.TileDelta, 0)
			for pos, val := range s.accumulatedChanges {
				x := int(pos.X)
				y := int(pos.Y)
				
				// Check if change is within viewport
				if x >= currentViewport.X && x < currentViewport.X+currentViewport.W &&
				   y >= currentViewport.Y && y < currentViewport.Y+currentViewport.H {
					
					// Calculate relative coordinates
					relX := int16(x - currentViewport.X)
					relY := int16(y - currentViewport.Y)
					
					deltas = append(deltas, protocol.TileDelta{
						X:        relX,
						Y:        relY,
						NewValue: val,
					})
				}
			}
		}

		// Build update packet with viewport info
		packet := &protocol.ServerUpdatePacket{
			Type:        protocol.MsgServerUpdate,
			Frame:       s.currentFrame,
			Viewport:    currentViewport,
			TileData:    tileData,
			DeltaCount:  uint16(len(deltas)),
			Deltas:      deltas,
			PlayerCount: uint8(len(playerUpdates)),
			Players:     playerUpdates,
		}

		// Encode and send
		data, err := protocol.EncodeServerUpdate(packet)
		if err != nil {
			log.Printf("Failed to encode update for session %d: %v", sessionID, err)
			continue
		}

		// Send to each client in parallel - fire and forget
		// Don't wait for sends to complete to avoid blocking the server
		go func(sid uint32, d []byte) {
			if err := s.kcpListener.Send(sid, d); err != nil {
				// Session likely disconnected, skip it (will be cleaned up by disconnect handler)
			}
		}(sessionID, data)
	}
	s.playersMutex.RUnlock()
	
	// Clear accumulated changes after broadcast
	// Note: This assumes all clients are updated at the same rate (which they are)
	// If we had different update rates per client, we'd need per-client change tracking
	for k := range s.accumulatedChanges {
		delete(s.accumulatedChanges, k)
	}
}
