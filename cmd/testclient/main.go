package main

import (
	"erosioncascade/pkg/client/network"
	"erosioncascade/pkg/shared/protocol"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.Println("Simple Network Test Client (KCP/UDP)")
	log.Println("====================================")

	// Create KCP connection
	conn := network.NewKCPConnection("localhost:8081")

	// Setup callbacks
	conn.OnConnected = func() {
		log.Println("Connected! Sending connect packet...")

		// Send connect packet
		packet := &protocol.ClientConnectPacket{
			Type:       protocol.MsgClientConnect,
			PlayerName: "TestClient1",
			Version:    protocol.ProtocolVersion,
		}

		data, _ := protocol.EncodeClientConnect(packet)
		if err := conn.Send(data); err != nil {
			log.Printf("Failed to send connect packet: %v", err)
		}
	}

	conn.OnDisconnected = func() {
		log.Println("Disconnected from server")
	}

	conn.OnMessage = func(data []byte) {
		if len(data) == 0 {
			return
		}

		msgType := protocol.MessageType(data[0])
		log.Printf("Received message: type %d, %d bytes", msgType, len(data))

		switch msgType {
		case protocol.MsgServerFullState:
			fullState, err := protocol.DecodeServerFullState(data)
			if err != nil {
				log.Printf("Failed to decode full state: %v", err)
				return
			}
			log.Printf("Received full state!")
			log.Printf("  Your player ID: %d", fullState.YourID)
			log.Printf("  World size: %dx%d", fullState.WorldSize.Width, fullState.WorldSize.Height)
			log.Printf("  Viewport: %dx%d at (%d,%d)",
				fullState.Viewport.W, fullState.Viewport.H,
				fullState.Viewport.X, fullState.Viewport.Y)
			log.Printf("  Players: %d", len(fullState.Players))

		case protocol.MsgServerUpdate:
			update, err := protocol.DecodeServerUpdate(data)
			if err != nil {
				log.Printf("Failed to decode update: %v", err)
				return
			}
			log.Printf("Update frame %d: %d deltas, %d players",
				update.Frame, update.DeltaCount, update.PlayerCount)
		}
	}

	// Connect
	log.Println("Connecting to localhost:8081...")
	if err := conn.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	// Send periodic input
	go func() {
		time.Sleep(2 * time.Second) // Wait for connect
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		frame := uint64(0)
		for range ticker.C {
			if !conn.IsConnected() {
				break
			}

			// Send input (alternate between left and right)
			packet := &protocol.ClientInputPacket{
				Type:      protocol.MsgClientInput,
				Frame:     frame,
				Timestamp: time.Now().UnixMilli(),
				Keys: protocol.InputState{
					Left:  frame%40 < 20,
					Right: frame%40 >= 20,
					Jump:  false,
				},
			}

			data, _ := protocol.EncodeClientInput(packet)
			if err := conn.Send(data); err != nil {
				log.Printf("Failed to send input: %v", err)
				break
			}

			frame++
		}
	}()

	log.Println("Test client running. Press Ctrl+C to stop.")

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("\nShutting down...")
	conn.Disconnect()
}
