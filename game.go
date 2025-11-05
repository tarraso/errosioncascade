package main

import (
	"ebitgame/physics"

	"github.com/hajimehoshi/ebiten/v2"
)

// Game represents the game state
type Game struct {
	player       *Player
	camera       *Camera
	level        *Level
	tileManager  *physics.TileManager
	waterManager *physics.WaterManager
	renderer     *Renderer
}

// NewGame creates a new game instance
func NewGame() *Game {
	player := NewPlayer(50, 50)
	camera := NewCamera()
	level := NewLevel(LoadLevel1())
	tileManager := physics.NewTileManager()
	waterManager := physics.NewWaterManager()
	renderer := NewRenderer()

	return &Game{
		player:       player,
		camera:       camera,
		level:        level,
		tileManager:  tileManager,
		waterManager: waterManager,
		renderer:     renderer,
	}
}

// Update updates the game logic
func (g *Game) Update() error {
	// Read input
	input := ReadInput()

	// Update player with collision checking
	g.player.Update(input, func(x, y float64) bool {
		_, _, pw, ph := g.player.GetBounds()
		return CheckTileCollision(x, y, pw, ph, g.level.GetData())
	})

	// Check for falling tiles under player
	px, py, pw, ph := g.player.GetBounds()
	g.tileManager.CheckPlayerOnFallingTiles(px, py, pw, ph, g.player.IsOnGround(), g.level.GetData())

	// Update falling tiles
	g.tileManager.Update(g.level.GetData())

	// Update water physics
	g.waterManager.Update(g.level.GetData())

	// Update camera to follow player
	playerCenterX, playerCenterY := g.player.GetPosition()
	g.camera.Follow(playerCenterX, playerCenterY, g.level.GetWidth(), g.level.GetHeight())

	return nil
}

// Draw draws the game screen
func (g *Game) Draw(screen *ebiten.Image) {
	cameraX, cameraY := g.camera.GetOffset()
	px, py, pw, ph := g.player.GetBounds()

	g.renderer.DrawBackground(screen)
	g.renderer.DrawTiles(screen, g.level.GetData(), cameraX, cameraY)
	g.renderer.DrawFallingTiles(screen, g.tileManager.GetFallingTiles(), cameraX, cameraY)
	g.renderer.DrawPlayer(screen, px, py, pw, ph, cameraX, cameraY)
	g.renderer.DrawDebugInfo(screen)
}

// Layout returns the game's screen size
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
