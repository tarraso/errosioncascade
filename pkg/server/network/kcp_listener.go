package network

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	kcp "github.com/xtaci/kcp-go/v5"
)

// KCPListener handles incoming KCP (reliable UDP) connections
type KCPListener struct {
	addr     string
	listener *kcp.Listener
	sessions map[uint32]*KCPSession
	mutex    sync.RWMutex
	running  bool

	nextSessionID uint32
	sessionMutex  sync.Mutex

	// Callbacks
	OnConnect    func(session *KCPSession)
	OnDisconnect func(sessionID uint32)
	OnMessage    func(sessionID uint32, data []byte)
}

// KCPSession represents a KCP client session
type KCPSession struct {
	ID          uint32
	conn        *kcp.UDPSession
	lastReadAt  time.Time
	readMutex   sync.RWMutex
	sendMutex   sync.Mutex
}

// NewKCPListener creates a new KCP listener
func NewKCPListener(addr string) *KCPListener {
	return &KCPListener{
		addr:          addr,
		sessions:      make(map[uint32]*KCPSession),
		nextSessionID: 1,
	}
}

// Start starts the KCP server
func (l *KCPListener) Start() error {
	// KCP configuration for gaming (low latency)
	listener, err := kcp.ListenWithOptions(l.addr, nil, 10, 3)
	if err != nil {
		return fmt.Errorf("failed to start KCP listener: %v", err)
	}

	l.listener = listener
	l.running = true

	log.Printf("KCP server listening on %s (UDP)", l.addr)

	// Accept connections in background
	go l.acceptLoop()

	// Start timeout checker
	go l.timeoutChecker()

	return nil
}

// Stop stops the server
func (l *KCPListener) Stop() {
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

	log.Println("KCP server stopped")
}

// acceptLoop accepts incoming connections
func (l *KCPListener) acceptLoop() {
	for l.running {
		conn, err := l.listener.AcceptKCP()
		if err != nil {
			if l.running {
				log.Printf("Accept error: %v", err)
			}
			continue
		}

		// Configure KCP for low latency gaming
		conn.SetNoDelay(1, 10, 2, 1) // nodelay, interval, resend, nc
		conn.SetWindowSize(128, 128)
		conn.SetMtu(1400)
		conn.SetACKNoDelay(true)
		conn.SetStreamMode(true)

		// Create new session
		sessionID := l.getNextSessionID()
		session := &KCPSession{
			ID:         sessionID,
			conn:       conn,
			lastReadAt: time.Now(),
		}

		// Add to sessions
		l.mutex.Lock()
		l.sessions[sessionID] = session
		l.mutex.Unlock()

		log.Printf("KCP client connected: session %d from %s", sessionID, conn.RemoteAddr())

		// Notify connection
		if l.OnConnect != nil {
			l.OnConnect(session)
		}

		// Start reading messages
		go l.readMessages(session)
	}
}

// getNextSessionID returns the next available session ID
func (l *KCPListener) getNextSessionID() uint32 {
	l.sessionMutex.Lock()
	defer l.sessionMutex.Unlock()
	id := l.nextSessionID
	l.nextSessionID++
	return id
}

// readMessages reads messages from a session
func (l *KCPListener) readMessages(session *KCPSession) {
	defer func() {
		// Clean up on disconnect
		l.mutex.Lock()
		delete(l.sessions, session.ID)
		l.mutex.Unlock()

		session.Close()

		log.Printf("KCP client disconnected: session %d", session.ID)

		if l.OnDisconnect != nil {
			l.OnDisconnect(session.ID)
		}
	}()

	// Read messages in loop
	for {
		// Set read deadline to detect dead connections
		// If no data arrives within 2 seconds, the read will timeout
		session.conn.SetReadDeadline(time.Now().Add(2 * time.Second))

		// Read message length (4 bytes, uint32)
		var msgLen uint32
		if err := binary.Read(session.conn, binary.LittleEndian, &msgLen); err != nil {
			if err != io.EOF && !isTimeoutError(err) {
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

		// Update last read time
		session.readMutex.Lock()
		session.lastReadAt = time.Now()
		session.readMutex.Unlock()

		// Handle message
		if l.OnMessage != nil {
			l.OnMessage(session.ID, data)
		}
	}
}

// timeoutChecker periodically checks for inactive sessions and disconnects them
func (l *KCPListener) timeoutChecker() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for l.running {
		<-ticker.C

		now := time.Now()
		l.mutex.RLock()
		timedOutSessions := make([]*KCPSession, 0)
		for _, session := range l.sessions {
			session.readMutex.RLock()
			lastRead := session.lastReadAt
			session.readMutex.RUnlock()

			if now.Sub(lastRead) > 1*time.Second {
				timedOutSessions = append(timedOutSessions, session)
			}
		}
		l.mutex.RUnlock()

		// Close timed out sessions
		for _, session := range timedOutSessions {
			log.Printf("Client timeout: session %d (no message for >1s)", session.ID)
			session.Close() // This will trigger readMessages cleanup
		}
	}
}

// Send sends data to a specific session
func (l *KCPListener) Send(sessionID uint32, data []byte) error {
	l.mutex.RLock()
	session, exists := l.sessions[sessionID]
	l.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session %d not found", sessionID)
	}

	return session.Send(data)
}

// Broadcast sends data to all connected sessions
func (l *KCPListener) Broadcast(data []byte) {
	l.mutex.RLock()
	sessions := make([]*KCPSession, 0, len(l.sessions))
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
func (l *KCPListener) BroadcastExcept(excludeID uint32, data []byte) {
	l.mutex.RLock()
	sessions := make([]*KCPSession, 0, len(l.sessions))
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
func (l *KCPListener) GetSessionCount() int {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return len(l.sessions)
}

// GetSessionIDs returns all active session IDs
func (l *KCPListener) GetSessionIDs() []uint32 {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	ids := make([]uint32, 0, len(l.sessions))
	for id := range l.sessions {
		ids = append(ids, id)
	}
	return ids
}

// Send sends data to the client
// Format: [4 bytes length][data]
func (s *KCPSession) Send(data []byte) error {
	s.sendMutex.Lock()
	defer s.sendMutex.Unlock()

	// Set write deadline to prevent blocking on disconnected clients
	// Timeout of 100ms should be plenty for localhost/LAN
	s.conn.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))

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
func (s *KCPSession) Close() {
	s.conn.Close()
}

// GetRemoteAddr returns the remote address
func (s *KCPSession) GetRemoteAddr() string {
	return s.conn.RemoteAddr().String()
}

// isTimeoutError checks if an error is a timeout error
func isTimeoutError(err error) bool {
	if netErr, ok := err.(net.Error); ok {
		return netErr.Timeout()
	}
	return false
}
