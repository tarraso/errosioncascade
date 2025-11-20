package network

// NetworkStats contains network performance metrics
type NetworkStats struct {
	RTT         int // Round Trip Time in milliseconds
	SRTT        int // Smoothed Round Trip Time in milliseconds
	RTTVar      int // RTT Variance (Jitter) in milliseconds
	PacketsSent uint64
	PacketsLost uint64
	PacketsRetrans uint64
}
