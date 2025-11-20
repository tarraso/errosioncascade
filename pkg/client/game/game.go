package game

import (
	"erosioncascade/pkg/shared/physics"
	"erosioncascade/pkg/shared/protocol"
	"fmt"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// Game represents the client game state
type Game struct {
	// Networking
	netClient *NetworkClient
	connected bool
	playerID  uint32

	// Reconnection state
	reconnecting         bool
	lastReconnectAttempt time.Time
	reconnectInterval    time.Duration

	// Camera
	camera *Camera

	// Local player state (for prediction)
	player *Player

	// Server state
	levelWidth  int
	levelHeight int
	frameCount  uint64

	// Rendering
	renderer *Renderer
}

// NewGame creates a new game instance
func NewGame() *Game {
	// Create network client
	netClient := NewNetworkClient("localhost:8081")

	// Create placeholder player (will be positioned by server)
	player := NewPlayer(0, 0)
	camera := NewCamera()
	renderer := NewRenderer()

	game := &Game{
		netClient:         netClient,
		connected:         false,
		player:            player,
		camera:            camera,
		renderer:          renderer,
		reconnectInterval: 2 * time.Second,
	}

	// Setup network callbacks
	netClient.OnConnected = game.onConnected
	netClient.OnDisconnected = game.onDisconnected
	netClient.OnStateUpdate = game.onStateUpdate

	// Connect to server
	log.Println("Connecting to server...")
	if err := netClient.Connect("Player1"); err != nil {
		log.Printf("Failed to connect: %v", err)
	}

	return game
}

// Update updates the game logic
func (g *Game) Update() error {
	// Handle reconnection
	if !g.connected {
		if !g.reconnecting {
			g.reconnecting = true
			log.Println("Connection lost. Attempting to reconnect...")
		}

		// Try to reconnect every interval
		if time.Since(g.lastReconnectAttempt) > g.reconnectInterval {
			g.lastReconnectAttempt = time.Now()
			
			// Try to reconnect in a goroutine to avoid blocking
			go func() {
				log.Println("Reconnecting...")
				if err := g.netClient.TryReconnect("Player"); err != nil {
					log.Printf("Reconnection failed: %v", err)
				} else {
					log.Println("Reconnection successful!")
				}
			}()
		}
		return nil
	} else {
		g.reconnecting = false
	}

	g.frameCount++

	// Read local input
	input := ReadInput()

	// Send input to server
	inputState := &protocol.InputState{
		Left:  input.Left,
		Right: input.Right,
		Jump:  input.Thrust,
	}

	if err := g.netClient.SendInput(inputState, g.frameCount); err != nil {
		log.Printf("Failed to send input: %v", err)
	}

	// Client-side prediction: apply input locally for immediate feedback
	tileData := g.netClient.GetTileData()
	viewport := g.netClient.GetViewport()

	// Create collision checker using shared physics code
	collisionChecker := physics.NewTileCollisionChecker(tileData, viewport.X, viewport.Y)

	// Apply input to local player (client prediction)
	g.player.Update(input, collisionChecker.CheckCollision)

	// Update camera to follow predicted position
	px, py := g.player.GetPosition()
	g.camera.Follow(px, py, g.levelWidth, g.levelHeight)

	// Update predictions for all remote players - REMOVED (using interpolation now)
	// g.netClient.UpdatePredictions()

	return nil
}

// Draw draws the game screen
func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.DrawBackground(screen)

	if !g.connected {
		if g.reconnecting {
			ebitenutil.DebugPrint(screen, "Connection lost. Reconnecting...")
		} else {
			ebitenutil.DebugPrint(screen, "Connecting...")
		}
		return
	}

	cameraX, cameraY := g.camera.GetOffset()

	// Get tile data from server
	tileData := g.netClient.GetTileData()
	viewport := g.netClient.GetViewport()

	// Convert int32[][] to int[][] for renderer
	if len(tileData) > 0 {
		level := make([][]int, len(tileData))
		for y := range tileData {
			level[y] = make([]int, len(tileData[y]))
			for x := range tileData[y] {
				level[y][x] = int(tileData[y][x])
			}
		}

		// Draw tiles (need to adjust for viewport offset)
		g.renderer.DrawTilesViewport(screen, level, viewport, cameraX, cameraY)
	}

	// Draw all players from server
	players := g.netClient.GetPlayers()
	pw, ph := 40.0, 60.0 // Player dimensions

	// Draw our local player with client-predicted position
	// GetBounds returns top-left corner position
	localX, localY, _, _ := g.player.GetBounds()
	g.renderer.DrawPlayer(screen, localX, localY, pw, ph, cameraX, cameraY)

	// Draw other players using interpolation
	renderTime := time.Now().UnixMilli() - 100 // 100ms interpolation delay
	
	for _, p := range players {
		if p.ID != g.playerID {
			// Use interpolated position if available
			pos, hasInterpolation := g.netClient.GetInterpolatedPlayer(p.ID, renderTime)
			if hasInterpolation {
				g.renderer.DrawPlayer(screen, pos.X, pos.Y, pw, ph, cameraX, cameraY)
			} else {
				// Fallback to raw position
				g.renderer.DrawPlayer(screen, p.Position.X, p.Position.Y, pw, ph, cameraX, cameraY)
			}
		}
	}

	// Draw debug info
	if len(players) > 0 {
		stats := g.netClient.GetStats()
		
		// Calculate simple packet loss percentage
		lossPct := 0.0
		if stats.PacketsSent > 0 {
			lossPct = float64(stats.PacketsLost) / float64(stats.PacketsSent) * 100.0
		}

		debugText := fmt.Sprintf("Arrow Keys/AD: move | Space/W: thrust\nPlayers: %d | Pos: (%.0f, %.0f) | Cam: (%.0f, %.0f)\nRTT: %dms (Jitter: %dms) | Loss: %.2f%% (%d/%d)",
			len(players), localX, localY, cameraX, cameraY,
			stats.SRTT, stats.RTTVar, lossPct, stats.PacketsLost, stats.PacketsSent)
		ebitenutil.DebugPrint(screen, debugText)
	} else {
		ebitenutil.DebugPrint(screen, "No players received yet...")
	}
}

// Layout returns the game's screen size
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// Network callbacks

func (g *Game) onConnected(playerID uint32, worldWidth, worldHeight int) {
	log.Printf("Connected! PlayerID: %d, World: %dx%d", playerID, worldWidth, worldHeight)
	g.connected = true
	g.playerID = playerID
	g.levelWidth = worldWidth
	g.levelHeight = worldHeight

	// Get our player position from server
	if player, ok := g.netClient.GetPlayer(playerID); ok {
		g.player.SetPosition(player.Position.X, player.Position.Y)
		log.Printf("Player spawned at (%.0f, %.0f)", player.Position.X, player.Position.Y)
	}
}

func (g *Game) onDisconnected() {
	log.Println("Disconnected from server")
	g.connected = false
}

func (g *Game) onStateUpdate() {
	// Server reconciliation: update local player state with authoritative server state
	if player, ok := g.netClient.GetPlayer(g.playerID); ok {
		// Only reconcile if there's a significant difference (to avoid jitter)
		localX, localY := g.player.GetPosition()
		dx := player.Position.X - localX
		dy := player.Position.Y - localY
		distance := dx*dx + dy*dy

		// If prediction is off by more than 5 pixels, snap to server position
		if distance > 25 {
			log.Printf("Reconciling: client=(%.0f,%.0f) server=(%.0f,%.0f)", localX, localY, player.Position.X, player.Position.Y)
			g.player.SetPosition(player.Position.X, player.Position.Y)
			g.player.SetVelocity(player.Velocity.X, player.Velocity.Y)
		}
	}
}
