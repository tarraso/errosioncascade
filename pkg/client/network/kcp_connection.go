package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"sync"

	kcp "github.com/xtaci/kcp-go/v5"
)

// KCPConnection represents a KCP client connection to the server
type KCPConnection struct {
	addr string
	conn *kcp.UDPSession

	sendMutex sync.Mutex
	connected bool
	connMutex sync.RWMutex

	// Callbacks
	OnConnected    func()
	OnDisconnected func()
	OnMessage      func(data []byte)
}

// NewKCPConnection creates a new KCP connection
func NewKCPConnection(addr string) *KCPConnection {
	return &KCPConnection{
		addr: addr,
	}
}

// GetAddress returns the server address
func (c *KCPConnection) GetAddress() string {
	return c.addr
}

// Connect connects to the server using KCP
func (c *KCPConnection) Connect() error {
	// Dial KCP server
	conn, err := kcp.DialWithOptions(c.addr, nil, 10, 3)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}

	// Configure KCP for low latency gaming
	conn.SetNoDelay(1, 10, 2, 1) // nodelay, interval, resend, nc
	conn.SetWindowSize(128, 128)
	conn.SetMtu(1400)
	conn.SetACKNoDelay(true)
	conn.SetStreamMode(true)

	c.connMutex.Lock()
	c.conn = conn
	c.connected = true
	c.connMutex.Unlock()

	log.Printf("Connected to server at %s (KCP/UDP)", c.addr)

	// Notify connected
	if c.OnConnected != nil {
		c.OnConnected()
	}

	// Start reading messages
	go c.readMessages()

	return nil
}

// Disconnect disconnects from the server
func (c *KCPConnection) Disconnect() {
	c.connMutex.Lock()

	if !c.connected {
		c.connMutex.Unlock()
		return
	}

	c.connected = false
	wasConnected := c.conn != nil

	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}

	c.connMutex.Unlock()

	if wasConnected {
		log.Println("Disconnected from server")

		if c.OnDisconnected != nil {
			c.OnDisconnected()
		}
	}
}

// readMessages reads messages from the server
func (c *KCPConnection) readMessages() {
	defer c.Disconnect()

	for {
		// Check if still connected
		c.connMutex.RLock()
		conn := c.conn
		connected := c.connected
		c.connMutex.RUnlock()

		if !connected {
			break
		}

		// Read message length (4 bytes, uint32)
		var msgLen uint32
		if err := binary.Read(conn, binary.LittleEndian, &msgLen); err != nil {
			if err != io.EOF {
				log.Printf("Failed to read message length: %v", err)
			}
			break
		}

		// Sanity check
		if msgLen == 0 || msgLen > 1024*1024 { // Max 1MB
			log.Printf("Invalid message length: %d", msgLen)
			break
		}

		// Read message data
		data := make([]byte, msgLen)
		if _, err := io.ReadFull(conn, data); err != nil {
			log.Printf("Failed to read message data: %v", err)
			break
		}

		// Handle message
		if c.OnMessage != nil {
			c.OnMessage(data)
		}
	}
}

// Send sends data to the server
func (c *KCPConnection) Send(data []byte) error {
	c.connMutex.RLock()
	conn := c.conn
	connected := c.connected
	c.connMutex.RUnlock()

	if !connected {
		return fmt.Errorf("not connected")
	}

	c.sendMutex.Lock()
	defer c.sendMutex.Unlock()

	// Write message length
	msgLen := uint32(len(data))
	if err := binary.Write(conn, binary.LittleEndian, msgLen); err != nil {
		return err
	}

	// Write message data
	_, err := conn.Write(data)
	return err
}

// IsConnected returns whether the connection is active
func (c *KCPConnection) IsConnected() bool {
	c.connMutex.RLock()
	defer c.connMutex.RUnlock()
	return c.connected
}

// GetStats returns current network statistics
func (c *KCPConnection) GetStats() NetworkStats {
	c.connMutex.RLock()
	defer c.connMutex.RUnlock()

	if !c.connected || c.conn == nil {
		return NetworkStats{}
	}

	// Get global KCP stats (since we only have one connection, this is fine)
	snmp := kcp.DefaultSnmp.Copy()

	return NetworkStats{
		// RTT is not directly exposed, use SRTT
		SRTT:           int(c.conn.GetSRTT()),
		RTTVar:         int(c.conn.GetSRTTVar()),
		PacketsSent:    snmp.OutSegs,
		PacketsLost:    snmp.LostSegs,
		PacketsRetrans: snmp.RetransSegs,
	}
}
