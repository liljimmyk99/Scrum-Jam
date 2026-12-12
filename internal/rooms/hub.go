package rooms

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Limits and timings.
const (
	MaxRooms   = 200
	MaxPlayers = 12 // seats per room
	// MaxRoomsPerOwner is how many of MaxRooms one owner (client address) may
	// hold at once. A whole office shares one address.
	MaxRoomsPerOwner = 20
	MinPlayers       = 3 // the least any game starts with

	ConnectGrace = 30 * time.Second // to connect to a new seat before it is freed
	HostGrace    = time.Minute      // host away before handover
	RoundGrace   = 5 * time.Second  // a dropped player still holds up the round
	IdleTTL      = 30 * time.Minute // without a join or message
	EmptyTTL     = 5 * time.Minute  // with nobody connected

	sweepInterval = time.Second
	defaultHost   = "Host"
)

// Options configures a Hub. The zero value of each field is the production
// default.
type Options struct {
	Games []Game
	Now   func() time.Time // time.Now
	Rand  io.Reader        // crypto/rand.Reader; codes, tokens and game seeds
	Log   *slog.Logger     // discards; events and internal room numbers only
}

// Hub holds every room. It is safe for concurrent use.
type Hub struct {
	games map[string]Game
	now   func() time.Time
	rand  io.Reader
	log   *slog.Logger

	mu     sync.Mutex
	rooms  map[string]*room
	nextID int
	closed bool
}

// New returns a Hub. Expired rooms are only dropped, and hosts handed over on
// time, while Run is running or Sweep is called.
func New(o Options) *Hub {
	h := &Hub{games: map[string]Game{}, now: o.Now, rand: o.Rand, log: o.Log, rooms: map[string]*room{}}
	if h.now == nil {
		h.now = time.Now
	}
	if h.rand == nil {
		h.rand = rand.Reader
	}
	if h.log == nil {
		h.log = slog.New(slog.DiscardHandler)
	}
	for _, g := range o.Games {
		h.games[g.Info().Slug] = g
	}
	return h
}

func info(g Game) Info {
	i := g.Info()
	i.MinPlayers = max(i.MinPlayers, MinPlayers)
	if i.HowTo == nil {
		i.HowTo = []string{}
	}
	return i
}

// Games lists the games, sorted by slug.
func (h *Hub) Games() []Info {
	out := []Info{}
	for _, g := range h.games {
		out = append(out, info(g))
	}
	slices.SortFunc(out, func(a, b Info) int { return strings.Compare(a.Slug, b.Slug) })
	return out
}

// Seat is what a player needs to connect.
type Seat struct {
	Code     string `json:"code"`
	PlayerID string `json:"playerId"`
	Token    string `json:"token"`
}

// Summary is what the join screen shows.
type Summary struct {
	Code    string   `json:"code"`
	Phase   Phase    `json:"phase"`
	Game    Info     `json:"game"`
	Host    string   `json:"host"` // the host's name, also among Players
	Players []string `json:"players"`
	Full    bool     `json:"full"`
}

// Create is CreateFor without an owner, so without the per-owner cap.
func (h *Hub) Create(slug, name string) (Seat, error) { return h.CreateFor("", slug, name) }

// CreateFor opens a room for the game and seats its host. An empty name is
// replaced by a default. A non-empty owner may hold MaxRoomsPerOwner rooms.
func (h *Hub) CreateFor(owner, slug, name string) (Seat, error) {
	if name == "" {
		name = defaultHost
	}
	name, err := cleanName(name)
	if err != nil {
		return Seat{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	g, ok := h.games[slug]
	switch {
	case h.closed:
		return Seat{}, ErrShuttingDown
	case !ok:
		return Seat{}, ErrUnknownGame
	}
	full := func() bool {
		if len(h.rooms) >= MaxRooms {
			return true
		}
		if owner == "" {
			return false
		}
		n := 0
		for _, r := range h.rooms {
			if r.owner == owner {
				n++
			}
		}
		return n >= MaxRoomsPerOwner
	}
	if full() {
		h.sweep()
		if full() {
			return Seat{}, ErrTooManyRooms
		}
	}
	code := ""
	for code == "" || h.rooms[code] != nil {
		if code, err = newCode(h.rand); err != nil {
			return Seat{}, err
		}
	}
	h.nextID++
	now := h.now()
	r := &room{id: h.nextID, owner: owner, code: code, game: g, phase: PhaseLobby, lastActivity: now, emptySince: now}
	s, err := h.addSeat(r, name)
	if err != nil {
		return Seat{}, err
	}
	r.hostID = s.PlayerID
	h.rooms[code] = r
	h.log.Info("room_created", "room", r.id, "game", slug)
	return s, nil
}

func (h *Hub) addSeat(r *room, name string) (Seat, error) {
	token, err := newToken(h.rand)
	if err != nil {
		return Seat{}, err
	}
	r.nextID++
	s := &seat{id: "p" + strconv.Itoa(r.nextID), name: uniqueName(name, r.nameTaken(nil)), token: token, disconnectedAt: h.now()}
	r.seats = append(r.seats, s)
	return Seat{Code: r.code, PlayerID: s.id, Token: token}, nil
}

// find returns the live room with code. The lock is held.
func (h *Hub) find(code string) (*room, error) {
	if h.closed {
		return nil, ErrShuttingDown
	}
	r := h.rooms[strings.ToUpper(code)]
	if r == nil || h.expired(r) {
		if r != nil {
			h.closeRoom(r, ReasonExpired)
		}
		return nil, ErrRoomNotFound
	}
	if !h.prune(r) {
		return nil, ErrRoomNotFound
	}
	return r, nil
}

// Lookup describes a room.
func (h *Hub) Lookup(code string) (Summary, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, err := h.find(code)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{Code: r.code, Phase: r.phase, Game: info(r.game), Players: []string{}, Full: len(r.seats) >= MaxPlayers}
	for _, s := range r.seats {
		sum.Players = append(sum.Players, s.name)
		if s.id == r.hostID {
			sum.Host = s.name
		}
	}
	return sum, nil
}

// Join seats a new player.
func (h *Hub) Join(code, name string) (Seat, error) {
	name, err := cleanName(name)
	if err != nil {
		return Seat{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	r, err := h.find(code)
	if err != nil {
		return Seat{}, err
	}
	if len(r.seats) >= MaxPlayers {
		return Seat{}, ErrRoomFull
	}
	s, err := h.addSeat(r, name)
	if err != nil {
		return Seat{}, err
	}
	r.lastActivity = h.now()
	if r.connected() == 0 {
		r.emptySince = h.now() // time to connect before the room expires
	}
	h.log.Info("player_joined", "room", r.id)
	h.settle(r)
	return s, nil
}

// Connect attaches a connection to the seat that owns token. An earlier
// connection to the same seat is closed.
func (h *Hub) Connect(code, token string) (*Session, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, err := h.find(code)
	if err != nil {
		return nil, err
	}
	s := r.seatByToken(token)
	if s == nil {
		return nil, ErrBadToken
	}
	if s.out != nil {
		s.out.close(ReasonReplaced)
	}
	// Hand over first, so a host away past the grace period does not get the
	// role back just by returning while others are there.
	h.handover(r)
	s.out, s.used = newOutbox(), true
	r.lastActivity = h.now()
	h.settle(r)
	return &Session{hub: h, room: r, seat: s, out: s.out}, nil
}

func (h *Hub) expired(r *room) bool {
	now := h.now()
	return now.Sub(r.lastActivity) >= IdleTTL || (r.connected() == 0 && now.Sub(r.emptySince) >= EmptyTTL)
}

// closeRoom tells everyone and forgets the room. The lock is held.
func (h *Hub) closeRoom(r *room, reason string) {
	for _, s := range r.seats {
		if s.out != nil {
			s.out.close(reason)
			s.out = nil
		}
	}
	delete(h.rooms, r.code)
	h.log.Info("room_closed", "room", r.id, "reason", reason)
}

// Sweep drops expired rooms and hands over from hosts who are away.
func (h *Hub) Sweep() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sweep()
}

func (h *Hub) sweep() {
	for _, r := range h.rooms {
		switch {
		case h.expired(r):
			h.closeRoom(r, ReasonExpired)
		case !h.prune(r):
		default:
			handedOver := h.handover(r)
			abandoned := h.abandon(r)
			// Last, as a player's RoundGrace may just have run out.
			if h.finishIfDone(r) || abandoned || handedOver {
				h.broadcast(r)
			}
		}
	}
}

// Run sweeps until ctx ends.
func (h *Hub) Run(ctx context.Context) {
	t := time.NewTicker(sweepInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.Sweep()
		}
	}
}

// Close closes every room and refuses new ones.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, r := range h.rooms {
		h.closeRoom(r, ReasonShutdown)
	}
}
