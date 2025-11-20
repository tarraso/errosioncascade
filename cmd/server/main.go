package main

import (
	"erosioncascade/pkg/server/game"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.Println("ErosionCascade Server")
	log.Println("================")

	// Create terrain with landscape (1000x1000)
	width, height := 1000, 1000
	levelData := make([][]int, height)

	// Initialize empty
	for y := 0; y < height; y++ {
		levelData[y] = make([]int, width)
	}

	// Generate terrain height map using simple noise
	terrainHeight := make([]int, width)
	baseHeight := height - 100 // Start terrain at y=900
	for x := 0; x < width; x++ {
		// Create rolling hills using sine waves
		wave1 := 30.0 * (1.0 + float64(x%200)/100.0) // Large hills
		wave2 := 15.0 * (1.0 + float64(x%50)/25.0)   // Small bumps
		terrainHeight[x] = baseHeight - int(wave1) - int(wave2)
	}

	// Fill terrain
	for x := 0; x < width; x++ {
		// Fill from terrain height to bottom
		for y := terrainHeight[x]; y < height; y++ {
			levelData[y][x] = 1 // TileSolid
		}
	}

	// Add small water source near center/spawn area
	// Place it on the terrain around x=500 (center area)
	waterX := 500
	waterY := terrainHeight[waterX] - 50 // 50 tiles above the terrain
	// Add water source (no platform)
	levelData[waterY][waterX] = 4 // TileWaterSource

	// Add border walls
	for y := 0; y < height; y++ {
		levelData[y][0] = 1
		levelData[y][width-1] = 1
	}
	for x := 0; x < width; x++ {
		levelData[0][x] = 1
		levelData[height-1][x] = 1
	}

	// Create and start server
	listenAddr := ":8081"
	server := game.NewServer(width, height, listenAddr)
	if err := server.Start(levelData); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Printf("Server running at 60 FPS")
	log.Println("Press Ctrl+C to stop")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan

	log.Println("\nShutting down...")
	server.Stop()
	log.Println("Server stopped")
}
