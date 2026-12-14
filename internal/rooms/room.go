package rooms

import (
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

// Phase is where a room is.
type Phase string

// The phases.
const (
	PhaseLobby   Phase = "lobby"
	PhaseRound   Phase = "round"
	PhaseResults Phase = "results"
)

type seat struct {
	id, name, token string
	out             *outbox   // nil while disconnected
	disconnectedAt  time.Time // when joined, until it first connects
	used            bool      // has connected at least once
}

type scoreLine struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type results struct {
	Scores     []scoreLine `json:"scores"`
	Highlights []Highlight `json:"highlights"`
}

type room struct {
	id      int    // for logs; the code is a secret
	owner   string // who created it, for the per-owner cap; "" for no cap
	code    string
	game    Game
	phase   Phase
	seats   []*seat // in join order
	nextID  int
	hostID  string
	round   Round    // nil in the lobby
	players []Player // of round
	rounds  int
	results *results

	lastActivity time.Time
	emptySince   time.Time // meaningful while nobody is connected
}

func (r *room) seat(id string) *seat {
	for _, s := range r.seats {
		if s.id == id {
			return s
		}
	}
	return nil
}

func (r *room) seatByToken(token string) *seat {
	for _, s := range r.seats {
		if subtle.ConstantTimeCompare([]byte(s.token), []byte(token)) == 1 {
			return s
		}
	}
	return nil
}

func (r *room) connected() int {
	n := 0
	for _, s := range r.seats {
		if s.out != nil {
			n++
		}
	}
	return n
}

func (r *room) playing(id string) bool {
	return slices.ContainsFunc(r.players, func(p Player) bool { return p.ID == id })
}

// nameTaken reports whether a seat other than except uses name.
func (r *room) nameTaken(except *seat) func(string) bool {
	return func(name string) bool {
		return slices.ContainsFunc(r.seats, func(s *seat) bool {
			return s != except && strings.EqualFold(s.name, name)
		})
	}
}

func (r *room) toLobby() {
	r.phase, r.round, r.players, r.results = PhaseLobby, nil, nil, nil
}

// apply runs one message from seat s. The hub's lock is held.
func (h *Hub) apply(r *room, s *seat, m clientMessage) error {
	hostOnly := func() error {
		if s.id != r.hostID {
			return ErrNotHost
		}
		return nil
	}
	switch m.Type {
	case "start":
		if err := hostOnly(); err != nil {
			return err
		}
		return h.start(r, m.Options)
	case "move":
		switch {
		case r.phase != PhaseRound:
			return ErrWrongPhase
		case !r.playing(s.id):
			return ErrNotPlaying
		case len(m.Move) == 0:
			return ErrInvalidMessage
		}
		return r.round.Move(s.id, m.Move)
	case "rename":
		name, err := cleanName(m.Name)
		if err != nil {
			return err
		}
		s.name = uniqueName(name, r.nameTaken(s))
		for i := range r.players {
			if r.players[i].ID == s.id {
				r.players[i].Name = s.name // results show the new name
			}
		}
		if r.results != nil {
			for i := range r.results.Scores {
				if r.results.Scores[i].ID == s.id {
					r.results.Scores[i].Name = s.name
				}
			}
		}
	case "leave":
		h.leave(r, s)
	case "again":
		if err := hostOnly(); err != nil {
			return err
		}
		if r.phase != PhaseResults {
			return ErrWrongPhase
		}
		r.toLobby()
	case "pick":
		if err := hostOnly(); err != nil {
			return err
		}
		if r.phase == PhaseRound {
			return ErrWrongPhase
		}
		g, ok := h.games[m.Game]
		if !ok {
			return ErrUnknownGame
		}
		r.game = g
		r.toLobby()
	default:
		return ErrInvalidMessage
	}
	return nil
}

func (h *Hub) start(r *room, options json.RawMessage) error {
	if r.phase != PhaseLobby {
		return ErrWrongPhase
	}
	if r.connected() < info(r.game).MinPlayers {
		return ErrNotEnoughPlayers
	}
	var players []Player
	for _, s := range r.seats {
		if s.out != nil {
			players = append(players, Player{ID: s.id, Name: s.name})
		}
	}
	var seed [16]byte
	if _, err := io.ReadFull(h.rand, seed[:]); err != nil {
		return err
	}
	env := Env{Now: h.now, Rand: rand.New(rand.NewPCG(binary.LittleEndian.Uint64(seed[:8]), binary.LittleEndian.Uint64(seed[8:])))}
	if string(options) == "null" {
		options = nil
	}
	var round Round
	var err error
	if c, ok := r.game.(Configured); ok {
		round, err = c.NewConfiguredRound(slices.Clone(players), env, options)
	} else if len(options) > 0 {
		return ErrInvalidMessage
	} else {
		round, err = r.game.NewRound(slices.Clone(players), env)
	}
	if err != nil {
		return err
	}
	r.phase, r.round, r.players = PhaseRound, round, players
	r.rounds++
	h.log.Info("round_started", "room", r.id, "game", r.game.Info().Slug, "players", len(players))
	return nil
}

// leave frees s's seat and tells the others.
func (h *Hub) leave(r *room, s *seat) {
	s.out.close(ReasonLeft)
	s.out = nil
	r.seats = slices.DeleteFunc(r.seats, func(o *seat) bool { return o == s })
	h.log.Info("player_left", "room", r.id)
	if len(r.seats) == 0 {
		h.closeRoom(r, ReasonLeft)
		return
	}
	if r.connected() == 0 {
		r.emptySince = h.now()
	}
	h.settle(r)
}

// prune frees the seats that were taken and never connected to, so joins that
// go nowhere do not fill a room, and closes a room left without any. It
// reports whether the room is still open. The hub's lock is held.
func (h *Hub) prune(r *room) bool {
	now := h.now()
	n := len(r.seats)
	r.seats = slices.DeleteFunc(r.seats, func(s *seat) bool {
		return !s.used && now.Sub(s.disconnectedAt) >= ConnectGrace
	})
	switch {
	case len(r.seats) == 0:
		h.closeRoom(r, ReasonExpired)
		return false
	case len(r.seats) < n:
		h.log.Info("seats_released", "room", r.id, "seats", n-len(r.seats))
		h.settle(r)
	}
	return true
}

// handover replaces a host who left or has been away too long.
func (h *Hub) handover(r *room) bool {
	host := r.seat(r.hostID)
	if host != nil && (host.out != nil || h.now().Sub(host.disconnectedAt) < HostGrace) {
		return false
	}
	for _, s := range r.seats {
		if s.out != nil {
			r.hostID = s.id
			h.log.Info("host_changed", "room", r.id)
			return true
		}
	}
	if host == nil {
		// Nobody is connected: the longest-joined seat holds it, and is
		// replaced in turn once somebody else turns up.
		r.hostID = r.seats[0].id
		return true
	}
	return false
}

// abandon returns a round to the lobby once all its players have been away for
// HostGrace and somebody else is waiting; otherwise nobody could end it.
func (h *Hub) abandon(r *room) bool {
	if r.phase != PhaseRound || r.connected() == 0 {
		return false
	}
	for _, p := range r.players {
		if s := r.seat(p.ID); s != nil && (s.out != nil || h.now().Sub(s.disconnectedAt) < HostGrace) {
			return false
		}
	}
	r.toLobby()
	h.log.Info("round_abandoned", "room", r.id)
	return true
}

// finishIfDone lets the round advance and moves one that is over to results. It
// reports whether anything changed. A player who dropped less than RoundGrace ago counts as connected, so a
// short loss of signal does not cost them their turn.
func (h *Hub) finishIfDone(r *room) bool {
	if r.phase != PhaseRound {
		return false
	}
	var waitFor []string
	seated, connected := false, false
	for _, p := range r.players {
		if s := r.seat(p.ID); s != nil {
			seated = true
			connected = connected || s.out != nil
			if s.out != nil || h.now().Sub(s.disconnectedAt) < RoundGrace {
				waitFor = append(waitFor, p.ID)
			}
		}
	}
	// With none of them connected the round waits (see abandon).
	advanced := false
	if seated {
		if !connected {
			return false
		}
		if a, ok := r.round.(Advancer); ok {
			advanced = a.Advance(waitFor)
		}
		if !r.round.Done(waitFor) {
			return advanced
		}
	}
	names := map[string]string{}
	for _, p := range r.players {
		names[p.ID] = p.Name
	}
	res := &results{Scores: []scoreLine{}, Highlights: append([]Highlight{}, r.round.Highlights()...)}
	for _, s := range r.round.Scores() {
		res.Scores = append(res.Scores, scoreLine{ID: s.PlayerID, Name: names[s.PlayerID], Points: s.Points})
	}
	slices.SortStableFunc(res.Scores, func(a, b scoreLine) int { return b.Points - a.Points })
	r.phase, r.results = PhaseResults, res
	h.log.Info("round_finished", "room", r.id)
	return true
}

// settle applies the rules that follow from any change and sends everyone
// their snapshot. The hub's lock is held.
func (h *Hub) settle(r *room) {
	h.handover(r)
	h.abandon(r)
	h.finishIfDone(r)
	h.broadcast(r)
}

type playerView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Host      bool   `json:"host"`
	Connected bool   `json:"connected"`
	Playing   bool   `json:"playing"`
}

type youView struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Host    bool   `json:"host"`
	Playing bool   `json:"playing"`
}

type snapshot struct {
	Type     string          `json:"type"`
	Code     string          `json:"code"`
	Phase    Phase           `json:"phase"`
	Game     Info            `json:"game"`
	You      youView         `json:"you"`
	Players  []playerView    `json:"players"`
	Round    int             `json:"round"`
	CanStart bool            `json:"canStart"`
	View     json.RawMessage `json:"view,omitempty"`
	Results  *results        `json:"results,omitempty"`
}

func (h *Hub) broadcast(r *room) {
	players := make([]playerView, len(r.seats))
	for i, s := range r.seats {
		players[i] = playerView{ID: s.id, Name: s.name, Host: s.id == r.hostID, Connected: s.out != nil, Playing: r.playing(s.id)}
	}
	gi := info(r.game)
	for _, s := range r.seats {
		if s.out == nil {
			continue
		}
		snap := snapshot{
			Type: "state", Code: r.code, Phase: r.phase, Game: gi,
			You:     youView{ID: s.id, Name: s.name, Host: s.id == r.hostID, Playing: r.playing(s.id)},
			Players: players, Round: r.rounds,
			CanStart: r.phase == PhaseLobby && r.connected() >= gi.MinPlayers,
			Results:  r.results,
		}
		var err error
		if r.round != nil {
			snap.View, err = json.Marshal(r.round.View(s.id))
		}
		var b []byte
		if err == nil {
			b, err = json.Marshal(snap)
		}
		if err != nil {
			h.log.Error("snapshot", "room", r.id, "errType", "marshal")
			s.out.pushError(ErrInternal)
			continue
		}
		s.out.pushState(b)
	}
}

// code is the error code sent for err; unexpected errors are logged without
// their text, which could hold user input.
func (h *Hub) code(r *room, err error) Error {
	var code Error
	if errors.As(err, &code) {
		return code
	}
	h.log.Error("room", "room", r.id, "errType", "game")
	return ErrInternal
}
