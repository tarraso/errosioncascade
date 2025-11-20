package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

// Listener handles incoming TCP connections
type Listener struct {
	addr     string
	listener net.Listener
	sessions map[uint32]*Session
	mutex    sync.RWMutex
	running  bool

	nextSessionID uint32
	sessionMutex  sync.Mutex

	// Callbacks
	OnConnect    func(session *Session)
	OnDisconnect func(sessionID uint32)
	OnMessage    func(sessionID uint32, data []byte)
}

// NewListener creates a new TCP listener
func NewListener(addr string) *Listener {
	return &Listener{
		addr:          addr,
		sessions:      make(map[uint32]*Session),
		nextSessionID: 1,
	}
}

// Start starts the TCP server
func (l *Listener) Start() error {
	listener, err := net.Listen("tcp", l.addr)
	if err != nil {
		return fmt.Errorf("failed to start listener: %v", err)
	}

	l.listener = listener
	l.running = true

	log.Printf("TCP server listening on %s", l.addr)

	// Accept connections in background
	go l.acceptLoop()

	return nil
}

// Stop stops the server
func (l *Listener) Stop() {
	if !l.running {
		return
	}

	l.running = false

	if l.listener != nil {
		l.listener.Close()
	}

	// Close all sessions
	l.mutex.Lock()
	for _, session := range l.sessions {
		session.Close()
	}
	l.mutex.Unlock()

	log.Println("TCP server stopped")
}

// acceptLoop accepts incoming connections
func (l *Listener) acceptLoop() {
	for l.running {
		conn, err := l.listener.Accept()
		if err != nil {
			if l.running {
				log.Printf("Accept error: %v", err)
			}
			continue
		}

		// Create new session
		sessionID := l.getNextSessionID()
		session := NewSession(sessionID, conn)

		// Add to sessions
		l.mutex.Lock()
		l.sessions[sessionID] = session
		l.mutex.Unlock()

		log.Printf("Client connected: session %d from %s", sessionID, conn.RemoteAddr())

		// Notify connection
		if l.OnConnect != nil {
			l.OnConnect(session)
		}

		// Start reading messages
		go l.readMessages(session)
	}
}

// getNextSessionID returns the next available session ID
func (l *Listener) getNextSessionID() uint32 {
	l.sessionMutex.Lock()
	defer l.sessionMutex.Unlock()
	id := l.nextSessionID
	l.nextSessionID++
	return id
}

// readMessages reads messages from a session
func (l *Listener) readMessages(session *Session) {
	defer func() {
		// Clean up on disconnect
		l.mutex.Lock()
		delete(l.sessions, session.ID)
		l.mutex.Unlock()

		session.Close()

		log.Printf("Client disconnected: session %d", session.ID)

		if l.OnDisconnect != nil {
			l.OnDisconnect(session.ID)
		}
	}()

	// Read messages in loop
	for {
		// Read message length (4 bytes, uint32)
		var msgLen uint32
		if err := binary.Read(session.conn, binary.LittleEndian, &msgLen); err != nil {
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
		if _, err := io.ReadFull(session.conn, data); err != nil {
			log.Printf("Failed to read message data: %v", err)
			break
		}

		// Handle message
		if l.OnMessage != nil {
			l.OnMessage(session.ID, data)
		}
	}
}

// Send sends data to a specific session
func (l *Listener) Send(sessionID uint32, data []byte) error {
	l.mutex.RLock()
	session, exists := l.sessions[sessionID]
	l.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session %d not found", sessionID)
	}

	return session.Send(data)
}

// Broadcast sends data to all connected sessions
func (l *Listener) Broadcast(data []byte) {
	l.mutex.RLock()
	sessions := make([]*Session, 0, len(l.sessions))
	for _, session := range l.sessions {
		sessions = append(sessions, session)
	}
	l.mutex.RUnlock()

	// Send to all sessions (outside lock to avoid blocking)
	for _, session := range sessions {
		if err := session.Send(data); err != nil {
			log.Printf("Failed to send to session %d: %v", session.ID, err)
		}
	}
}

// BroadcastExcept sends data to all sessions except one
func (l *Listener) BroadcastExcept(excludeID uint32, data []byte) {
	l.mutex.RLock()
	sessions := make([]*Session, 0, len(l.sessions))
	for id, session := range l.sessions {
		if id != excludeID {
			sessions = append(sessions, session)
		}
	}
	l.mutex.RUnlock()

	for _, session := range sessions {
		if err := session.Send(data); err != nil {
			log.Printf("Failed to send to session %d: %v", session.ID, err)
		}
	}
}

// GetSessionCount returns the number of active sessions
func (l *Listener) GetSessionCount() int {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return len(l.sessions)
}

// GetSessionIDs returns all active session IDs
func (l *Listener) GetSessionIDs() []uint32 {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	ids := make([]uint32, 0, len(l.sessions))
	for id := range l.sessions {
		ids = append(ids, id)
	}
	return ids
}
