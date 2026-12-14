package rooms

import (
	"bytes"
	"encoding/json"
	"io"
	"math/rand/v2"
	"regexp"
	"time"
)

// Error is a machine-readable error code (see the package doc). A Round returns
// one from Move to refuse a move; never build one from user input.
type Error string

func (e Error) Error() string { return "rooms: " + string(e) }

// The error codes.
const (
	ErrUnknownGame      = Error("unknown_game")
	ErrInvalidName      = Error("invalid_name")
	ErrRoomNotFound     = Error("room_not_found")
	ErrRoomFull         = Error("room_full")
	ErrTooManyRooms     = Error("too_many_rooms")
	ErrShuttingDown     = Error("shutting_down")
	ErrBadToken         = Error("bad_token")
	ErrAuthRequired     = Error("auth_required")
	ErrInvalidMessage   = Error("invalid_message")
	ErrNotHost          = Error("not_host")
	ErrWrongPhase       = Error("wrong_phase")
	ErrNotEnoughPlayers = Error("not_enough_players")
	ErrNotPlaying       = Error("not_playing")
	ErrInvalidMove      = Error("invalid_move")
	ErrRateLimited      = Error("rate_limited")
	ErrInternal         = Error("internal_error")
)

// Info describes a room game to players.
type Info struct {
	Slug       string   `json:"slug"`
	Title      string   `json:"title"`
	Blurb      string   `json:"blurb"`
	HowTo      []string `json:"howTo"`
	MinPlayers int      `json:"minPlayers"` // raised to MinPlayers if lower
	// Setup is what the host's lobby needs to offer the choices of a
	// Configured game (its renderer's setup reads it); nil for other games.
	Setup any `json:"setup,omitempty"`
}

// Player is one player of a round, identified by seat id.
type Player struct {
	ID   string
	Name string // as it was when the round started
}

// Env is what a round may use for time and chance.
type Env struct {
	Now  func() time.Time
	Rand *rand.Rand
}

// Score is one player's points.
type Score struct {
	PlayerID string
	Points   int
}

// Highlight is one line for the results screen, about a player, some text or
// both.
type Highlight struct {
	Label    string `json:"label"`
	PlayerID string `json:"playerId,omitempty"`
	Text     string `json:"text,omitempty"`
}

// Game is a room game.
type Game interface {
	Info() Info
	// NewRound starts a round for players, in join order.
	NewRound(players []Player, env Env) (Round, error)
}

// Configured is a Game the host sets up before each round: the lobby sends the
// host's choices with start, and the hub calls NewConfiguredRound instead of
// NewRound. options is untrusted (up to 4 KiB, possibly empty for "the
// defaults"): decode it with DecodeStrict, and refuse what is not offered with
// an Error, which the host is sent.
type Configured interface {
	Game
	NewConfiguredRound(players []Player, env Env, options json.RawMessage) (Round, error)
}

// Round is the state of one round. See "Adding a game" in the package doc.
type Round interface {
	// Move applies one move by a player of the round. An Error is sent to
	// that player; any other error is reported as internal_error. A refused
	// move must change nothing. A move is up to 4 KiB of anything the client
	// likes: decode it with DecodeStrict and pass text through CleanText.
	Move(playerID string, move json.RawMessage) error
	// View is what playerID may see now; it must marshal to a JSON object.
	View(playerID string) any
	// Done reports whether the round is over, given the players of the round
	// who are connected or dropped less than RoundGrace ago (never empty). It
	// is asked after every change and about once a second.
	Done(connected []string) bool
	// Scores lists every player of the round.
	Scores() []Score
	Highlights() []Highlight
}

// Advancer is a Round that also changes without a move: a timer running out, or
// a phase ending once everyone connected has answered. The hub calls Advance
// just before Done, after every change and about once a second, with the same
// players, and sends new snapshots if it returns true. Like Done it is not
// called while every player of the round is away.
type Advancer interface {
	Advance(connected []string) bool
}

// SecondsLeft is how long until deadline, rounded up and never negative, for a
// view's countdown.
func SecondsLeft(now, deadline time.Time) int {
	return int(max(0, deadline.Sub(now)+time.Second-1) / time.Second)
}

// DecodeStrict decodes one JSON value into v, rejecting unknown fields and
// trailing data.
func DecodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return ErrInvalidMessage
	}
	return nil
}

var (
	slugRE     = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	registered []Game
)

// Register adds a game to the ones Registered returns. Call it from init; it
// panics on a bad or repeated slug.
func Register(g Game) {
	slug := g.Info().Slug
	for _, o := range registered {
		if o.Info().Slug == slug {
			panic("rooms: duplicate game " + slug)
		}
	}
	if !slugRE.MatchString(slug) {
		panic("rooms: bad game slug " + slug)
	}
	registered = append(registered, g)
}

// Registered returns the games added with Register.
func Registered() []Game { return append([]Game(nil), registered...) }
