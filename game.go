package main

import (
	"ebitgame/physics"

	"github.com/hajimehoshi/ebiten/v2"
)

// Game represents the game state
type Game struct {
	player         *Player
	camera         *Camera
	levelWidth     int
	levelHeight    int
	physicsManager *physics.PhysicsManager
	renderer       *Renderer
}

// NewGame creates a new game instance
func NewGame() *Game {
	player := NewPlayer(50, 50)
	camera := NewCamera()
	levelData := LoadLevel1()
	levelWidth := len(levelData[0])
	levelHeight := len(levelData)

	physicsManager := physics.NewPhysicsManager(levelWidth, levelHeight)
	renderer := NewRenderer()

	// Initialize physics manager with level data
	physicsManager.Init(levelData)

	return &Game{
		player:         player,
		camera:         camera,
		levelWidth:     levelWidth,
		levelHeight:    levelHeight,
		physicsManager: physicsManager,
		renderer:       renderer,
	}
}

// Update updates the game logic
func (g *Game) Update() error {
	// Read input
	input := ReadInput()

	// Get level from physics manager
	level := g.physicsManager.GetLevel()

	// Update player with collision checking
	g.player.Update(input, func(x, y float64) bool {
		_, _, pw, ph := g.player.GetBounds()
		return CheckTileCollision(x, y, pw, ph, level)
	})

	// Check for fallable tiles under player
	px, py, pw, ph := g.player.GetBounds()
	g.physicsManager.CheckPlayerOnFallableTiles(px, py, pw, ph, g.player.IsOnGround(), level)

	// Update all physics (water + fallable tiles)
	g.physicsManager.Update()

	// Update camera to follow player
	playerCenterX, playerCenterY := g.player.GetPosition()
	g.camera.Follow(playerCenterX, playerCenterY, g.levelWidth, g.levelHeight)

	return nil
}

// Draw draws the game screen
func (g *Game) Draw(screen *ebiten.Image) {
	cameraX, cameraY := g.camera.GetOffset()
	px, py, pw, ph := g.player.GetBounds()
	level := g.physicsManager.GetLevel()

	g.renderer.DrawBackground(screen)
	g.renderer.DrawTiles(screen, level, cameraX, cameraY)
	g.renderer.DrawFallableTiles(screen, g.physicsManager.GetFallableTiles(), cameraX, cameraY)
	g.renderer.DrawPlayer(screen, px, py, pw, ph, cameraX, cameraY)
	g.renderer.DrawDebugInfo(screen)
}

// Layout returns the game's screen size
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
