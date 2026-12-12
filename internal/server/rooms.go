package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/liljimmyk99/Scrum-Jam/internal/ratelimit"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms/demo"
)

// The routes and the wire protocol are documented in package rooms.

const (
	// maxRoomBody caps a create or join body.
	maxRoomBody = 1 << 10
	// maxSocketMessage caps one WebSocket message from a client.
	maxSocketMessage = 4 << 10

	authTimeout  = 10 * time.Second // for the first message
	writeTimeout = 10 * time.Second // per message and ping
	pingInterval = 30 * time.Second // keeps the tunnel from dropping idle sockets

	// Messages one connection may send.
	messagesPerMinute = 120
	messageBurst      = 20
)

// roomLimit is a per-IP limit on some of the room routes.
type roomLimit struct{ perMinute, burst int }

// roomState is what the room routes need; Server embeds it.
type roomState struct {
	hub           *rooms.Hub
	roomGames     []rooms.Game // beyond the registered ones
	createLimit   roomLimit
	joinLimit     roomLimit // also lookups and socket upgrades
	createLimiter *ratelimit.Limiter
	joinLimiter   *ratelimit.Limiter
	log           *slog.Logger
	pingEvery     time.Duration

	roomsCtx  context.Context // ends when the server is closing
	stopRooms context.CancelFunc
	socketMu  sync.Mutex // guards closing and adding to sockets
	closing   bool
	sockets   sync.WaitGroup
}

func defaultRoomState() roomState {
	return roomState{
		// A team behind one office address has to fit in the join limit.
		createLimit: roomLimit{perMinute: 10, burst: 5},
		joinLimit:   roomLimit{perMinute: 120, burst: 60},
		log:         slog.New(slog.DiscardHandler),
		pingEvery:   pingInterval,
	}
}

// WithLogger sets where room events are logged (event types and internal
// numbers only). The default discards them.
func WithLogger(log *slog.Logger) Option { return func(s *Server) { s.log = log } }

// WithRoomGames offers extra room games, for tests.
func WithRoomGames(games ...rooms.Game) Option {
	return func(s *Server) { s.roomGames = append(s.roomGames, games...) }
}

// startRooms makes the hub. Call Close to stop it.
func (s *Server) startRooms() {
	games := append(rooms.Registered(), s.roomGames...)
	if s.cfg.RoomsDemo {
		games = append(games, demo.Game{})
	}
	s.hub = rooms.New(rooms.Options{Games: games, Now: s.now, Log: s.log})
	s.createLimiter = ratelimit.New(s.createLimit.perMinute, s.createLimit.burst, s.now)
	s.joinLimiter = ratelimit.New(s.joinLimit.perMinute, s.joinLimit.burst, s.now)
	s.roomsCtx, s.stopRooms = context.WithCancel(context.Background())
	if len(games) > 0 {
		go s.hub.Run(s.roomsCtx)
	}
}

// Close closes every room and waits until the WebSockets have gone, or ctx
// ends. http.Server.Shutdown does not do this: the sockets are hijacked.
func (s *Server) Close(ctx context.Context) error {
	s.socketMu.Lock()
	s.closing = true
	s.socketMu.Unlock()
	s.hub.Close()
	s.stopRooms()
	done := make(chan struct{})
	go func() {
		s.sockets.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) registerRooms(mux *http.ServeMux) {
	mux.HandleFunc("/api/rooms/games", s.handleRoomGames)
	mux.HandleFunc("/api/rooms", s.limitedBy(s.createLimiter, http.MethodPost, s.handleRoomCreate))
	mux.HandleFunc("/api/rooms/{code}", s.limitedBy(s.joinLimiter, http.MethodGet, s.handleRoomLookup))
	mux.HandleFunc("/api/rooms/{code}/join", s.limitedBy(s.joinLimiter, http.MethodPost, s.handleRoomJoin))
	mux.HandleFunc("/api/rooms/{code}/ws", s.limitedBy(s.joinLimiter, http.MethodGet, s.handleRoomSocket))
}

func writeRoomErr(w http.ResponseWriter, err error) {
	var code rooms.Error
	if !errors.As(err, &code) {
		code = rooms.ErrInternal
	}
	status := http.StatusInternalServerError
	switch code {
	case rooms.ErrInvalidName:
		status = http.StatusBadRequest
	case rooms.ErrUnknownGame, rooms.ErrRoomNotFound:
		status = http.StatusNotFound
	case rooms.ErrRoomFull:
		status = http.StatusConflict
	case rooms.ErrTooManyRooms, rooms.ErrShuttingDown:
		status = http.StatusServiceUnavailable
	}
	writeErr(w, status, string(code))
}

func (s *Server) handleRoomGames(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeErr(w, http.StatusMethodNotAllowed, errMethod)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]rooms.Info{"games": s.hub.Games()})
}

func (s *Server) handleRoomCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Game string `json:"game"`
		Name string `json:"name"`
	}
	if !decodeBody(w, r, maxRoomBody, &req) {
		return
	}
	seat, err := s.hub.Create(req.Game, req.Name)
	if err != nil {
		writeRoomErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, seat)
}

func (s *Server) handleRoomLookup(w http.ResponseWriter, r *http.Request) {
	sum, err := s.hub.Lookup(r.PathValue("code"))
	if err != nil {
		writeRoomErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *Server) handleRoomJoin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, maxRoomBody, &req) {
		return
	}
	seat, err := s.hub.Join(r.PathValue("code"), req.Name)
	if err != nil {
		writeRoomErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seat)
}

// addSocket counts a socket for Close to wait on; false once closing.
func (s *Server) addSocket() bool {
	s.socketMu.Lock()
	defer s.socketMu.Unlock()
	if !s.closing {
		s.sockets.Add(1)
	}
	return !s.closing
}

func (s *Server) handleRoomSocket(w http.ResponseWriter, r *http.Request) {
	if !s.addSocket() {
		writeRoomErr(w, rooms.ErrShuttingDown)
		return
	}
	defer s.sockets.Done()
	// Accept refuses an Origin other than this host, and has already answered
	// when it fails.
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = c.CloseNow() }()
	c.SetReadLimit(maxSocketMessage)

	sess, ok := s.authenticate(c, r.PathValue("code"))
	if !ok {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	written := make(chan struct{})
	go func() {
		defer close(written)
		s.writeSocket(ctx, c, sess)
	}()
	limiter := ratelimit.New(messagesPerMinute, messageBurst, s.now)
	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			break
		}
		if ok, _ := limiter.Allow(""); !ok {
			sess.Reject(rooms.ErrRateLimited)
			continue
		}
		sess.Handle(data)
	}
	sess.Disconnect()
	cancel()
	<-written
}

// authenticate reads the first message, which must be the seat token (never in
// the URL, where proxies log it).
func (s *Server) authenticate(c *websocket.Conn, code string) (*rooms.Session, bool) {
	ctx, cancel := context.WithTimeout(s.roomsCtx, authTimeout)
	defer cancel()
	_, data, err := c.Read(ctx)
	if err != nil {
		return nil, false
	}
	var sess *rooms.Session
	token, err := rooms.AuthToken(data)
	if err == nil {
		sess, err = s.hub.Connect(code, token)
	}
	if err == nil {
		return sess, true
	}
	var reason rooms.Error
	if !errors.As(err, &reason) {
		reason = rooms.ErrInternal
	}
	_ = c.Write(ctx, websocket.MessageText, rooms.ErrorMessage(reason))
	_ = c.Close(websocket.StatusPolicyViolation, "")
	return nil, false
}

// writeSocket sends what the room queues and pings, until the connection ends
// or the room closes it.
func (s *Server) writeSocket(ctx context.Context, c *websocket.Conn, sess *rooms.Session) {
	ping := time.NewTicker(s.pingEvery)
	defer ping.Stop()
	timed := func(f func(context.Context) error) bool {
		tctx, cancel := context.WithTimeout(ctx, writeTimeout)
		defer cancel()
		if err := f(tctx); err != nil {
			_ = c.CloseNow()
			return false
		}
		return true
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			if !timed(c.Ping) {
				return
			}
		case <-sess.Ready():
			messages, reason := sess.Take()
			for _, m := range messages {
				if !timed(func(ctx context.Context) error { return c.Write(ctx, websocket.MessageText, m) }) {
					return
				}
			}
			if reason != "" {
				status := websocket.StatusNormalClosure
				if reason == rooms.ReasonShutdown {
					status = websocket.StatusGoingAway
				}
				_ = c.Close(status, reason)
				return
			}
		}
	}
}
