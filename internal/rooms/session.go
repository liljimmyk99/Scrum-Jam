package rooms

import (
	"encoding/json"
	"sync"
)

// Why a session was closed (the "reason" of a closed message).
const (
	ReasonExpired  = "expired"
	ReasonLeft     = "left"
	ReasonReplaced = "replaced"
	ReasonShutdown = "shutdown"
)

// maxQueuedErrors bounds the errors waiting for a slow client.
const maxQueuedErrors = 4

// clientMessage is every message a client can send.
type clientMessage struct {
	Type  string          `json:"type"`
	Token string          `json:"token"`
	Move  json.RawMessage `json:"move"`
	Name  string          `json:"name"`
	Game  string          `json:"game"`
	// Options is the host's choices with start, for a Configured game.
	Options json.RawMessage `json:"options"`
}

// AuthToken returns the token of an auth message, the first a client sends.
func AuthToken(data []byte) (string, error) {
	var m clientMessage
	if err := DecodeStrict(data, &m); err != nil || m.Type != "auth" || m.Token == "" {
		return "", ErrAuthRequired
	}
	return m.Token, nil
}

// ErrorMessage is the server's error message for code.
func ErrorMessage(code Error) []byte {
	b, _ := json.Marshal(map[string]string{"type": "error", "code": string(code)})
	return b
}

// outbox holds what waits to be sent on one connection. Pushing never blocks:
// a newer snapshot replaces an unsent one and excess errors are dropped, so a
// slow client cannot hold up its room.
type outbox struct {
	mu         sync.Mutex
	errs       [][]byte
	state      []byte
	reason     string // set once: why the connection is closing
	sentClosed bool
	ready      chan struct{}
}

func newOutbox() *outbox { return &outbox{ready: make(chan struct{}, 1)} }

func (o *outbox) update(f func()) {
	o.mu.Lock()
	if o.reason == "" {
		f()
	}
	o.mu.Unlock()
	select {
	case o.ready <- struct{}{}:
	default:
	}
}

func (o *outbox) pushState(b []byte) { o.update(func() { o.state = b }) }

func (o *outbox) pushError(code Error) {
	o.update(func() {
		if len(o.errs) < maxQueuedErrors {
			o.errs = append(o.errs, ErrorMessage(code))
		}
	})
}

func (o *outbox) close(reason string) { o.update(func() { o.reason = reason }) }

// Session is one connection to a seat. The caller sends what Take returns
// whenever Ready fires, passes each received message to Handle and calls
// Disconnect when the connection ends.
type Session struct {
	hub  *Hub
	room *room
	seat *seat
	out  *outbox
}

// Ready receives when there is something to Take.
func (s *Session) Ready() <-chan struct{} { return s.out.ready }

// Take removes and returns the waiting messages, in sending order. A non-empty
// reason means the last of them is the closed message: send them all and close
// the connection. Take returns nothing more after that.
func (s *Session) Take() (messages [][]byte, reason string) {
	o := s.out
	o.mu.Lock()
	defer o.mu.Unlock()
	messages, o.errs = o.errs, nil
	if o.state != nil {
		messages, o.state = append(messages, o.state), nil
	}
	if o.reason != "" && !o.sentClosed {
		b, _ := json.Marshal(map[string]string{"type": "closed", "reason": o.reason})
		messages, reason, o.sentClosed = append(messages, b), o.reason, true
	}
	return messages, reason
}

// Reject queues an error for this connection only.
func (s *Session) Reject(code Error) { s.out.pushError(code) }

// Disconnect frees the connection; the seat is kept.
func (s *Session) Disconnect() {
	h := s.hub
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.seat.out != s.out { // replaced, left or closed already
		return
	}
	now := h.now()
	s.seat.out, s.seat.disconnectedAt = nil, now
	if s.room.connected() == 0 {
		s.room.emptySince = now
	}
	h.settle(s.room)
}

// Handle applies one message from the client. Refusals are queued as error
// messages.
func (s *Session) Handle(data []byte) {
	h := s.hub
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.seat.out != s.out {
		return
	}
	var m clientMessage
	if err := DecodeStrict(data, &m); err != nil {
		s.out.pushError(ErrInvalidMessage)
		return
	}
	s.room.lastActivity = h.now()
	if err := h.apply(s.room, s.seat, m); err != nil {
		s.out.pushError(h.code(s.room, err))
		return
	}
	if m.Type != "leave" {
		h.settle(s.room)
	}
}
