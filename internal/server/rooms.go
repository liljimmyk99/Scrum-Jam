package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/race"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/vote"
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
	// maxDropped is how many messages over the limit end the connection.
	maxDropped = 100

	// Open sockets, from one client address (a whole office may share it) and
	// in all.
	maxSocketsPerIP = 64
	maxSockets      = 1000
)

// roomLimit is a per-IP limit on some of the room routes.
type roomLimit struct{ perMinute, burst int }

// roomState is what the room routes need; Server embeds it.
type roomState struct {
	hub           *rooms.Hub
	roomGames     []rooms.Game // beyond the registered ones
	createLimit   roomLimit
	joinLimit     roomLimit // also lookups and socket upgrades
	missLimit     roomLimit // wrong codes and tokens
	missLimiter   *ratelimit.Limiter
	createLimiter *ratelimit.Limiter
	joinLimiter   *ratelimit.Limiter
	log           *slog.Logger
	pingEvery     time.Duration

	roomsCtx  context.Context // ends when the server is closing
	stopRooms context.CancelFunc
	socketMu  sync.Mutex // guards closing, openByIP, open and adding to sockets
	openByIP  map[string]int
	open      int
	closing   bool
	sockets   sync.WaitGroup
}

func defaultRoomState() roomState {
	return roomState{
		// A team behind one office address has to fit in the join limit.
		createLimit: roomLimit{perMinute: 10, burst: 5},
		joinLimit:   roomLimit{perMinute: 120, burst: 60},
		missLimit:   roomLimit{perMinute: 10, burst: 30},
		openByIP:    map[string]int{},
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
	if s.puzzles != nil {
		today := func() string { return s.now().In(s.cfg.Location).Format(time.DateOnly) }
		games = append(games, race.New(s.puzzles, today), vote.New(s.puzzles, today))
	}
	s.hub = rooms.New(rooms.Options{Games: games, Now: s.now, Log: s.log})
	s.createLimiter = ratelimit.New(s.createLimit.perMinute, s.createLimit.burst, s.now)
	s.joinLimiter = ratelimit.New(s.joinLimit.perMinute, s.joinLimit.burst, s.now)
	s.missLimiter = ratelimit.New(s.missLimit.perMinute, s.missLimit.burst, s.now)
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
	// Everything under /r/, so a mistyped link still explains itself.
	mux.HandleFunc("GET /r/{code...}", s.handleRoomPage)
	mux.HandleFunc("/api/rooms/games", s.handleRoomGames)
	mux.HandleFunc("/api/rooms", s.limitedBy(s.createLimiter, http.MethodPost, s.handleRoomCreate))
	mux.HandleFunc("/api/rooms/{code}", s.limitedBy(s.joinLimiter, http.MethodGet, s.handleRoomLookup))
	mux.HandleFunc("/api/rooms/{code}/join", s.limitedBy(s.joinLimiter, http.MethodPost, s.handleRoomJoin))
	mux.HandleFunc("/api/rooms/{code}/ws", s.limitedBy(s.joinLimiter, http.MethodGet, s.handleRoomSocket))
}

// handleRoomPage serves the page a shared room link opens. It is the same file
// for every code: the page's script reads and checks the code.
func (s *Server) handleRoomPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, s.site, "room.html")
}

func writeRoomErr(w http.ResponseWriter, err error) {
	var code rooms.Error
	if !errors.As(err, &code) {
		code = rooms.ErrInternal
	}
	status := http.StatusInternalServerError
	switch code {
	case rooms.ErrRateLimited:
		w.Header().Set("Retry-After", "6")
		status = http.StatusTooManyRequests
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
	seat, err := s.hub.CreateFor(s.roomKey(r), req.Game, req.Name)
	if err != nil {
		writeRoomErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, seat)
}

func (s *Server) handleRoomLookup(w http.ResponseWriter, r *http.Request) {
	var sum rooms.Summary
	err := s.guarded(s.roomKey(r), func() (err error) {
		sum, err = s.hub.Lookup(r.PathValue("code"))
		return err
	})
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
	var seat rooms.Seat
	err := s.guarded(s.roomKey(r), func() (err error) {
		seat, err = s.hub.Join(r.PathValue("code"), req.Name)
		return err
	})
	if err != nil {
		writeRoomErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seat)
}

// roomKey is the client address the room limits are counted by.
func (s *Server) roomKey(r *http.Request) string {
	return clientIP(r, s.cfg.TrustCloudflare, s.cfg.TrustedProxy)
}

// guarded runs try, which looks a room code up, unless key has had too many
// wrong codes or tokens. That is what makes guessing codes infeasible; lookups
// that find their room cost nothing here.
func (s *Server) guarded(key string, try func() error) error {
	if ok, _ := s.missLimiter.Allow(key); !ok {
		return rooms.ErrRateLimited
	}
	err := try()
	if !errors.Is(err, rooms.ErrRoomNotFound) && !errors.Is(err, rooms.ErrBadToken) {
		s.missLimiter.Refund(key)
	}
	return err
}

// addSocket counts a socket, for the caps and for Close to wait on.
func (s *Server) addSocket(key string) error {
	s.socketMu.Lock()
	defer s.socketMu.Unlock()
	switch {
	case s.closing:
		return rooms.ErrShuttingDown
	case s.open >= maxSockets || s.openByIP[key] >= maxSocketsPerIP:
		return rooms.ErrRateLimited
	}
	s.open++
	s.openByIP[key]++
	s.sockets.Add(1)
	return nil
}

func (s *Server) removeSocket(key string) {
	s.socketMu.Lock()
	defer s.socketMu.Unlock()
	s.open--
	if s.openByIP[key]--; s.openByIP[key] == 0 {
		delete(s.openByIP, key)
	}
	s.sockets.Done()
}

func (s *Server) handleRoomSocket(w http.ResponseWriter, r *http.Request) {
	key := s.roomKey(r)
	if err := s.addSocket(key); err != nil {
		writeRoomErr(w, err)
		return
	}
	defer s.removeSocket(key)
	// Accept refuses an Origin other than this host, and has already answered
	// when it fails.
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = c.CloseNow() }()
	c.SetReadLimit(maxSocketMessage)

	sess, ok := s.authenticate(c, key, r.PathValue("code"))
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
	dropped := 0
	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			break
		}
		if ok, _ := limiter.Allow(""); !ok {
			if dropped++; dropped > maxDropped {
				_ = c.Close(websocket.StatusPolicyViolation, "")
				break
			}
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
func (s *Server) authenticate(c *websocket.Conn, key, code string) (*rooms.Session, bool) {
	ctx, cancel := context.WithTimeout(s.roomsCtx, authTimeout)
	defer cancel()
	_, data, err := c.Read(ctx)
	if err != nil {
		return nil, false
	}
	var sess *rooms.Session
	token, err := rooms.AuthToken(data)
	if err == nil {
		err = s.guarded(key, func() (err error) {
			sess, err = s.hub.Connect(code, token)
			return err
		})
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
