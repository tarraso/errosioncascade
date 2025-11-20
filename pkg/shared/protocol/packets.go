package protocol

import "erosioncascade/pkg/shared/types"

// MessageType identifies the type of network message
type MessageType uint8

const (
	// Client → Server
	MsgClientInput MessageType = iota
	MsgClientConnect
	MsgClientDisconnect

	// Server → Client
	MsgServerUpdate
	MsgServerPlayerJoined
	MsgServerPlayerLeft
	MsgServerFullState
)

// ClientInputPacket represents player input from client
type ClientInputPacket struct {
	Type      MessageType
	Frame     uint64
	Timestamp int64
	Keys      InputState
}

// InputState represents the current input state
type InputState struct {
	Left  bool
	Right bool
	Jump  bool
	// Add more inputs as needed
}

// ServerUpdatePacket represents a physics update from server
type ServerUpdatePacket struct {
	Type        MessageType
	Frame       uint64
	Viewport    types.Rect   // Viewport for this update
	TileData    [][]int32    // Full viewport tile data (when viewport changes)
	DeltaCount  uint16
	Deltas      []TileDelta
	PlayerCount uint8
	Players     []PlayerUpdate
}

// TileDelta represents a single tile change
type TileDelta struct {
	X        int16 // Relative to viewport origin
	Y        int16
	NewValue int32
}

// PlayerUpdate represents another player's state
type PlayerUpdate struct {
	ID       uint32
	Position types.Vec2
	Velocity types.Vec2
	State    uint8 // Bit flags: grounded, direction, etc.
}

// ServerFullStatePacket sends complete viewport state (initial connection)
type ServerFullStatePacket struct {
	Type       MessageType
	Frame      uint64
	Viewport   types.Rect
	TileData   [][]int32
	Players    []PlayerUpdate
	YourID     uint32
	WorldSize  types.WorldSize
}

// ClientConnectPacket sent when client connects
type ClientConnectPacket struct {
	Type       MessageType
	PlayerName string
	Version    uint32
}

// ServerPlayerJoinedPacket notifies when a player joins
type ServerPlayerJoinedPacket struct {
	Type       MessageType
	PlayerID   uint32
	PlayerName string
	Position   types.Vec2
}

// ServerPlayerLeftPacket notifies when a player leaves
type ServerPlayerLeftPacket struct {
	Type     MessageType
	PlayerID uint32
}
