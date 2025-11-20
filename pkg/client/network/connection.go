package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

// Connection represents a client connection to the server
type Connection struct {
	addr string
	conn net.Conn

	sendMutex sync.Mutex
	connected bool
	connMutex sync.RWMutex

	// Callbacks
	OnConnected    func()
	OnDisconnected func()
	OnMessage      func(data []byte)
}

// NewConnection creates a new connection
func NewConnection(addr string) *Connection {
	return &Connection{
		addr: addr,
	}
}

// Connect connects to the server
func (c *Connection) Connect() error {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}

	c.connMutex.Lock()
	c.conn = conn
	c.connected = true
	c.connMutex.Unlock()

	log.Printf("Connected to server at %s", c.addr)

	// Notify connected
	if c.OnConnected != nil {
		c.OnConnected()
	}

	// Start reading messages
	go c.readMessages()

	return nil
}

// Disconnect disconnects from the server
func (c *Connection) Disconnect() {
	c.connMutex.Lock()
	defer c.connMutex.Unlock()

	if !c.connected {
		return
	}

	c.connected = false

	if c.conn != nil {
		c.conn.Close()
	}

	log.Println("Disconnected from server")

	if c.OnDisconnected != nil {
		c.OnDisconnected()
	}
}

// readMessages reads messages from the server
func (c *Connection) readMessages() {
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
func (c *Connection) Send(data []byte) error {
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
func (c *Connection) IsConnected() bool {
	c.connMutex.RLock()
	defer c.connMutex.RUnlock()
	return c.connected
}
