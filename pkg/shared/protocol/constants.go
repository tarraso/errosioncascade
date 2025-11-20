package protocol

const (
	// ProtocolVersion defines the current network protocol version
	ProtocolVersion uint32 = 1

	// DefaultServerPort is the default port the server listens on
	DefaultServerPort = 8081

	// MaxPacketSize is the maximum size of a network packet
	MaxPacketSize = 1024 * 1024 // 1 MB

	// ServerTickRate is how many times per second the server updates
	ServerTickRate = 60

	// MaxPlayers is the maximum number of concurrent players
	MaxPlayers = 500

	// ViewportBufferTiles is the buffer around visible area
	ViewportBufferTiles = 20

	// MaxInputQueueSize is how many input packets to buffer
	MaxInputQueueSize = 10
)
