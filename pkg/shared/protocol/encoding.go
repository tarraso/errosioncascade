package protocol

import (
	"bytes"
	"encoding/binary"
	"erosioncascade/pkg/shared/types"
	"fmt"
)

// EncodeClientInput encodes a client input packet
func EncodeClientInput(packet *ClientInputPacket) ([]byte, error) {
	buf := &bytes.Buffer{}

	// Message type
	buf.WriteByte(byte(packet.Type))

	// Frame number (8 bytes)
	binary.Write(buf, binary.LittleEndian, packet.Frame)

	// Timestamp (8 bytes)
	binary.Write(buf, binary.LittleEndian, packet.Timestamp)

	// Input state (3 bytes for 3 bools)
	var inputByte byte
	if packet.Keys.Left {
		inputByte |= 1 << 0
	}
	if packet.Keys.Right {
		inputByte |= 1 << 1
	}
	if packet.Keys.Jump {
		inputByte |= 1 << 2
	}
	buf.WriteByte(inputByte)

	return buf.Bytes(), nil
}

// DecodeClientInput decodes a client input packet
func DecodeClientInput(data []byte) (*ClientInputPacket, error) {
	if len(data) < 18 { // 1 + 8 + 8 + 1
		return nil, fmt.Errorf("packet too short")
	}

	packet := &ClientInputPacket{}
	buf := bytes.NewReader(data)

	// Message type
	var msgType byte
	buf.ReadByte()
	packet.Type = MessageType(msgType)

	// Frame number
	binary.Read(buf, binary.LittleEndian, &packet.Frame)

	// Timestamp
	binary.Read(buf, binary.LittleEndian, &packet.Timestamp)

	// Input state
	inputByte, _ := buf.ReadByte()
	packet.Keys.Left = (inputByte & (1 << 0)) != 0
	packet.Keys.Right = (inputByte & (1 << 1)) != 0
	packet.Keys.Jump = (inputByte & (1 << 2)) != 0

	return packet, nil
}

// EncodeServerUpdate encodes a server update packet
func EncodeServerUpdate(packet *ServerUpdatePacket) ([]byte, error) {
	buf := &bytes.Buffer{}

	// Message type
	buf.WriteByte(byte(packet.Type))

	// Frame number (8 bytes)
	binary.Write(buf, binary.LittleEndian, packet.Frame)

	// Viewport
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.X))
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.Y))
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.W))
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.H))

	// Has full tile data? (1 byte flag)
	hasFullTileData := len(packet.TileData) > 0
	if hasFullTileData {
		buf.WriteByte(1)
		// Tile data (viewport only)
		for y := 0; y < packet.Viewport.H; y++ {
			for x := 0; x < packet.Viewport.W; x++ {
				binary.Write(buf, binary.LittleEndian, packet.TileData[y][x])
			}
		}
	} else {
		buf.WriteByte(0)
	}

	// Delta count (2 bytes)
	binary.Write(buf, binary.LittleEndian, packet.DeltaCount)

	// Deltas
	for _, delta := range packet.Deltas {
		binary.Write(buf, binary.LittleEndian, delta.X)
		binary.Write(buf, binary.LittleEndian, delta.Y)
		binary.Write(buf, binary.LittleEndian, delta.NewValue)
	}

	// Player count (1 byte)
	buf.WriteByte(packet.PlayerCount)

	// Players
	for _, player := range packet.Players {
		binary.Write(buf, binary.LittleEndian, player.ID)
		binary.Write(buf, binary.LittleEndian, player.Position.X)
		binary.Write(buf, binary.LittleEndian, player.Position.Y)
		binary.Write(buf, binary.LittleEndian, player.Velocity.X)
		binary.Write(buf, binary.LittleEndian, player.Velocity.Y)
		buf.WriteByte(player.State)
	}

	return buf.Bytes(), nil
}

// DecodeServerUpdate decodes a server update packet
func DecodeServerUpdate(data []byte) (*ServerUpdatePacket, error) {
	if len(data) < 26 { // 1 + 8 + 16 + 1
		return nil, fmt.Errorf("packet too short")
	}

	packet := &ServerUpdatePacket{}
	buf := bytes.NewReader(data)

	// Message type
	var msgType byte
	buf.ReadByte()
	packet.Type = MessageType(msgType)

	// Frame number
	binary.Read(buf, binary.LittleEndian, &packet.Frame)

	// Viewport
	var vx, vy, vw, vh int32
	binary.Read(buf, binary.LittleEndian, &vx)
	binary.Read(buf, binary.LittleEndian, &vy)
	binary.Read(buf, binary.LittleEndian, &vw)
	binary.Read(buf, binary.LittleEndian, &vh)
	packet.Viewport = types.Rect{X: int(vx), Y: int(vy), W: int(vw), H: int(vh)}

	// Has full tile data?
	hasFullTileData, _ := buf.ReadByte()
	if hasFullTileData == 1 {
		// Read full tile data
		packet.TileData = make([][]int32, vh)
		for y := 0; y < int(vh); y++ {
			packet.TileData[y] = make([]int32, vw)
			for x := 0; x < int(vw); x++ {
				binary.Read(buf, binary.LittleEndian, &packet.TileData[y][x])
			}
		}
	}

	// Delta count
	binary.Read(buf, binary.LittleEndian, &packet.DeltaCount)

	// Deltas
	packet.Deltas = make([]TileDelta, packet.DeltaCount)
	for i := uint16(0); i < packet.DeltaCount; i++ {
		binary.Read(buf, binary.LittleEndian, &packet.Deltas[i].X)
		binary.Read(buf, binary.LittleEndian, &packet.Deltas[i].Y)
		binary.Read(buf, binary.LittleEndian, &packet.Deltas[i].NewValue)
	}

	// Player count
	playerCount, _ := buf.ReadByte()
	packet.PlayerCount = uint8(playerCount)

	// Players
	packet.Players = make([]PlayerUpdate, playerCount)
	for i := byte(0); i < playerCount; i++ {
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].ID)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Position.X)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Position.Y)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Velocity.X)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Velocity.Y)
		state, _ := buf.ReadByte()
		packet.Players[i].State = state
	}

	return packet, nil
}

// EncodeClientConnect encodes a client connect packet
func EncodeClientConnect(packet *ClientConnectPacket) ([]byte, error) {
	buf := &bytes.Buffer{}

	// Message type
	buf.WriteByte(byte(packet.Type))

	// Protocol version (4 bytes)
	binary.Write(buf, binary.LittleEndian, packet.Version)

	// Player name (length-prefixed string)
	nameBytes := []byte(packet.PlayerName)
	buf.WriteByte(byte(len(nameBytes)))
	buf.Write(nameBytes)

	return buf.Bytes(), nil
}

// DecodeClientConnect decodes a client connect packet
func DecodeClientConnect(data []byte) (*ClientConnectPacket, error) {
	if len(data) < 6 { // 1 + 4 + 1
		return nil, fmt.Errorf("packet too short")
	}

	packet := &ClientConnectPacket{}
	buf := bytes.NewReader(data)

	// Message type
	var msgType byte
	buf.ReadByte()
	packet.Type = MessageType(msgType)

	// Protocol version
	binary.Read(buf, binary.LittleEndian, &packet.Version)

	// Player name
	nameLen, _ := buf.ReadByte()
	nameBytes := make([]byte, nameLen)
	buf.Read(nameBytes)
	packet.PlayerName = string(nameBytes)

	return packet, nil
}

// EncodeServerFullState encodes a full state packet
func EncodeServerFullState(packet *ServerFullStatePacket) ([]byte, error) {
	buf := &bytes.Buffer{}

	// Message type
	buf.WriteByte(byte(packet.Type))

	// Frame number
	binary.Write(buf, binary.LittleEndian, packet.Frame)

	// Your player ID
	binary.Write(buf, binary.LittleEndian, packet.YourID)

	// World size
	binary.Write(buf, binary.LittleEndian, int32(packet.WorldSize.Width))
	binary.Write(buf, binary.LittleEndian, int32(packet.WorldSize.Height))

	// Viewport
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.X))
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.Y))
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.W))
	binary.Write(buf, binary.LittleEndian, int32(packet.Viewport.H))

	// Tile data (viewport only)
	for y := 0; y < packet.Viewport.H; y++ {
		for x := 0; x < packet.Viewport.W; x++ {
			binary.Write(buf, binary.LittleEndian, packet.TileData[y][x])
		}
	}

	// Player count
	buf.WriteByte(byte(len(packet.Players)))

	// Players
	for _, player := range packet.Players {
		binary.Write(buf, binary.LittleEndian, player.ID)
		binary.Write(buf, binary.LittleEndian, player.Position.X)
		binary.Write(buf, binary.LittleEndian, player.Position.Y)
		binary.Write(buf, binary.LittleEndian, player.Velocity.X)
		binary.Write(buf, binary.LittleEndian, player.Velocity.Y)
		buf.WriteByte(player.State)
	}

	return buf.Bytes(), nil
}

// DecodeServerFullState decodes a full state packet
func DecodeServerFullState(data []byte) (*ServerFullStatePacket, error) {
	packet := &ServerFullStatePacket{}
	buf := bytes.NewReader(data)

	// Message type
	var msgType byte
	buf.ReadByte()
	packet.Type = MessageType(msgType)

	// Frame number
	binary.Read(buf, binary.LittleEndian, &packet.Frame)

	// Your player ID
	binary.Read(buf, binary.LittleEndian, &packet.YourID)

	// World size
	var width, height int32
	binary.Read(buf, binary.LittleEndian, &width)
	binary.Read(buf, binary.LittleEndian, &height)
	packet.WorldSize = types.WorldSize{Width: int(width), Height: int(height)}

	// Viewport
	var vx, vy, vw, vh int32
	binary.Read(buf, binary.LittleEndian, &vx)
	binary.Read(buf, binary.LittleEndian, &vy)
	binary.Read(buf, binary.LittleEndian, &vw)
	binary.Read(buf, binary.LittleEndian, &vh)
	packet.Viewport = types.Rect{X: int(vx), Y: int(vy), W: int(vw), H: int(vh)}

	// Tile data
	packet.TileData = make([][]int32, vh)
	for y := 0; y < int(vh); y++ {
		packet.TileData[y] = make([]int32, vw)
		for x := 0; x < int(vw); x++ {
			binary.Read(buf, binary.LittleEndian, &packet.TileData[y][x])
		}
	}

	// Player count
	var playerCount byte
	playerCount, _ = buf.ReadByte()

	// Players
	packet.Players = make([]PlayerUpdate, playerCount)
	for i := byte(0); i < playerCount; i++ {
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].ID)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Position.X)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Position.Y)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Velocity.X)
		binary.Read(buf, binary.LittleEndian, &packet.Players[i].Velocity.Y)
		var state byte
		buf.ReadByte()
		packet.Players[i].State = state
	}

	return packet, nil
}
