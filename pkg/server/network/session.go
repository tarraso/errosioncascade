package network

import (
	"encoding/binary"
	"net"
	"sync"
)

// Session represents a client connection
type Session struct {
	ID   uint32
	conn net.Conn

	sendMutex sync.Mutex
}

// NewSession creates a new session
func NewSession(id uint32, conn net.Conn) *Session {
	return &Session{
		ID:   id,
		conn: conn,
	}
}

// Send sends data to the client
// Format: [4 bytes length][data]
func (s *Session) Send(data []byte) error {
	s.sendMutex.Lock()
	defer s.sendMutex.Unlock()

	// Write message length
	msgLen := uint32(len(data))
	if err := binary.Write(s.conn, binary.LittleEndian, msgLen); err != nil {
		return err
	}

	// Write message data
	_, err := s.conn.Write(data)
	return err
}

// Close closes the connection
func (s *Session) Close() {
	s.conn.Close()
}

// GetRemoteAddr returns the remote address
func (s *Session) GetRemoteAddr() string {
	return s.conn.RemoteAddr().String()
}
