package rooms_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms/demo"
)

// secretGame gives each player a secret only they may see. It ends when every
// connected player has sent a move.
type secretGame struct{}

type secretRound struct{ moved map[string]bool }

func (secretGame) Info() rooms.Info { return rooms.Info{Slug: "secret", Title: "Secret"} }
func (secretGame) NewRound(p []rooms.Player, env rooms.Env) (rooms.Round, error) {
	if env.Rand == nil || env.Now == nil {
		return nil, errors.New("no env")
	}
	r := &secretRound{moved: map[string]bool{}}
	for _, pl := range p {
		r.moved[pl.ID] = false
	}
	return r, nil
}
func (r *secretRound) Move(id string, _ json.RawMessage) error { r.moved[id] = true; return nil }
func (r *secretRound) View(id string) any {
	if _, ok := r.moved[id]; !ok {
		return map[string]string{}
	}
	return map[string]string{"secret": "secret-of-" + id}
}
func (r *secretRound) Done(connected []string) bool {
	return !slices.ContainsFunc(connected, func(id string) bool { return !r.moved[id] })
}
func (r *secretRound) Scores() []rooms.Score {
	var out []rooms.Score
	for id := range r.moved {
		out = append(out, rooms.Score{PlayerID: id})
	}
	return out
}
func (r *secretRound) Highlights() []rooms.Highlight { return nil }

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

type state struct {
	Phase    string
	CanStart bool
	Round    int
	Game     struct{ Slug string }
	You      struct {
		ID, Name      string
		Host, Playing bool
	}
	Players []struct {
		ID, Name                 string
		Host, Connected, Playing bool
	}
	View    map[string]any
	Results *struct {
		Scores []struct {
			ID, Name string
			Points   int
		}
		Highlights []rooms.Highlight
	}
}

type client struct {
	t      *testing.T
	seat   rooms.Seat
	s      *rooms.Session
	state  state
	raw    string
	errs   []string
	closed string
}

// read takes everything waiting for the client.
func (c *client) read() *client {
	msgs, reason := c.s.Take()
	for _, m := range msgs {
		var head struct{ Type, Code, Reason string }
		if err := json.Unmarshal(m, &head); err != nil {
			c.t.Fatal(err)
		}
		switch head.Type {
		case "state":
			c.state, c.raw = state{}, string(m)
			if err := json.Unmarshal(m, &c.state); err != nil {
				c.t.Fatal(err)
			}
		case "error":
			c.errs = append(c.errs, head.Code)
		}
	}
	if reason != "" {
		c.closed = reason
	}
	return c
}

func (c *client) send(msg string) *client { c.s.Handle([]byte(msg)); return c.read() }

// wantErr sends msg and expects it to be refused with code.
func (c *client) wantErr(msg string, code rooms.Error) {
	c.t.Helper()
	c.errs = nil
	c.send(msg)
	if len(c.errs) != 1 || c.errs[0] != string(code) {
		c.t.Errorf("%s: errors %v, want %s", msg, c.errs, code)
	}
}

type fixture struct {
	t   *testing.T
	clk *clock
	hub *rooms.Hub
}

func newFixture(t *testing.T) fixture {
	clk := &clock{t: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	return fixture{t, clk, rooms.New(rooms.Options{Games: []rooms.Game{demo.Game{}, secretGame{}, timedGame{}}, Now: clk.now})}
}

func (f fixture) connect(seat rooms.Seat) *client {
	f.t.Helper()
	s, err := f.hub.Connect(seat.Code, seat.Token)
	if err != nil {
		f.t.Fatal(err)
	}
	return (&client{t: f.t, seat: seat, s: s}).read()
}

func (f fixture) join(code, name string) *client {
	f.t.Helper()
	seat, err := f.hub.Join(code, name)
	if err != nil {
		f.t.Fatal(err)
	}
	return f.connect(seat)
}

// room makes a room with n connected players; the first is the host.
func (f fixture) room(game string, n int) []*client {
	f.t.Helper()
	seat, err := f.hub.Create(game, "Ann")
	if err != nil {
		f.t.Fatal(err)
	}
	cs := []*client{f.connect(seat)}
	for i := 1; i < n; i++ {
		cs = append(cs, f.join(seat.Code, fmt.Sprintf("P%d", i)))
	}
	cs[0].read()
	return cs
}

func TestStartNeedsHostAndPlayers(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 2)
	c[1].wantErr(`{"type":"start"}`, rooms.ErrNotHost)
	c[0].wantErr(`{"type":"start"}`, rooms.ErrNotEnoughPlayers)
	if c[0].state.CanStart {
		t.Error("canStart with 2")
	}
	c = append(c, f.join(c[0].seat.Code, "Cat"))
	if !c[0].read().state.CanStart {
		t.Error("cannot start with 3")
	}
	c[2].s.Disconnect()
	c[0].wantErr(`{"type":"start"}`, rooms.ErrNotEnoughPlayers)
	c[0].wantErr(`{"type":"move","move":{"tap":true}}`, rooms.ErrWrongPhase)
	c[0].wantErr(`{"type":"again"}`, rooms.ErrWrongPhase)
	c[0].wantErr(`{"type":"nope"}`, rooms.ErrInvalidMessage)
	c[0].wantErr(`{"type":"start","extra":1}`, rooms.ErrInvalidMessage)
	c[0].wantErr(`not json`, rooms.ErrInvalidMessage)
}

func TestRoundToResultsAndAgain(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].send(`{"type":"start"}`)
	if c[0].state.Phase != "round" || c[0].state.Round != 1 || !c[0].state.You.Playing {
		t.Fatalf("after start: %+v", c[0].state)
	}
	late := f.join(c[0].seat.Code, "Late")
	if late.state.Phase != "round" || late.state.You.Playing || late.state.View["canTap"] != false {
		t.Errorf("late joiner: %+v", late.state)
	}
	late.wantErr(`{"type":"move","move":{"tap":true}}`, rooms.ErrNotPlaying)
	c[1].send(`{"type":"move","move":{"tap":true}}`)
	c[1].wantErr(`{"type":"move","move":{"tap":true}}`, "already_tapped")
	c[1].wantErr(`{"type":"move","move":{"cheat":1}}`, rooms.ErrInvalidMove)
	c[0].wantErr(`{"type":"pick","game":"secret"}`, rooms.ErrWrongPhase)
	c[0].send(`{"type":"move","move":{"tap":true}}`)
	c[2].send(`{"type":"move","move":{"tap":true}}`)

	st := c[0].read().state
	if st.Phase != "results" || st.Results == nil || len(st.Results.Scores) != 3 {
		t.Fatalf("not results: %+v", st)
	}
	if top := st.Results.Scores[0]; top.ID != c[1].seat.PlayerID || top.Points != 3 || top.Name != "P1" {
		t.Errorf("winner %+v", top)
	}
	c[1].wantErr(`{"type":"again"}`, rooms.ErrNotHost)
	c[0].send(`{"type":"again"}`)
	if c[0].state.Phase != "lobby" || c[0].state.Results != nil || c[0].state.View != nil || !c[0].state.CanStart {
		t.Errorf("after again: %+v", c[0].state)
	}
	c[0].wantErr(`{"type":"pick","game":"none"}`, rooms.ErrUnknownGame)
	c[0].send(`{"type":"pick","game":"secret"}`)
	if c[0].state.Game.Slug != "secret" {
		t.Errorf("pick: %+v", c[0].state.Game)
	}
}

func TestViewsHideOtherPlayersSecrets(t *testing.T) {
	f := newFixture(t)
	c := f.room("secret", 3)
	c[0].send(`{"type":"start"}`)
	late := f.join(c[0].seat.Code, "Late")
	for _, a := range append(c, late) {
		a.read()
		for _, b := range c {
			has := strings.Contains(a.raw, "secret-of-"+b.seat.PlayerID)
			if has != (a == b) {
				t.Errorf("%s sees %s's secret: %v", a.seat.PlayerID, b.seat.PlayerID, has)
			}
		}
		for _, b := range c {
			if strings.Contains(a.raw, b.seat.Token) {
				t.Error("snapshot holds a token")
			}
		}
	}
}

func TestDisconnectFinishesRoundAndKeepsSeat(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].send(`{"type":"start"}`)
	c[0].send(`{"type":"move","move":{"tap":true}}`)
	c[1].send(`{"type":"move","move":{"tap":true}}`)
	c[2].s.Disconnect()
	f.clk.advance(rooms.RoundGrace)
	f.hub.Sweep()
	st := c[0].read().state
	if st.Phase != "results" || len(st.Players) != 3 || st.Players[2].Connected {
		t.Fatalf("%+v", st)
	}
	back := f.connect(c[2].seat)
	if back.state.You.ID != c[2].seat.PlayerID || back.state.You.Name != "P2" || !back.state.You.Playing {
		t.Errorf("rejoin: %+v", back.state.You)
	}
}

// A player who drops for a moment is waited for; one who stays away is not.
func TestRoundGrace(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].send(`{"type":"start"}`)
	c[0].send(`{"type":"move","move":{"tap":true}}`)
	c[2].s.Disconnect()
	c[1].send(`{"type":"move","move":{"tap":true}}`)
	f.clk.advance(rooms.RoundGrace - time.Second)
	f.hub.Sweep()
	if got := c[0].read().state.Phase; got != "round" {
		t.Fatalf("did not wait: %s", got)
	}
	back := f.connect(c[2].seat)
	f.clk.advance(rooms.RoundGrace)
	f.hub.Sweep()
	if got := back.read().state.Phase; got != "round" {
		t.Fatalf("after coming back: %s", got)
	}
	back.send(`{"type":"move","move":{"tap":true}}`)
	if back.state.Phase != "results" {
		t.Fatalf("after their move: %s", back.state.Phase)
	}
}

// Nothing is waited for when the one who dropped had already moved.
func TestNoGraceAfterMoving(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].send(`{"type":"start"}`)
	c[2].send(`{"type":"move","move":{"tap":true}}`)
	c[2].s.Disconnect()
	c[0].send(`{"type":"move","move":{"tap":true}}`)
	c[1].send(`{"type":"move","move":{"tap":true}}`)
	if c[1].state.Phase != "results" {
		t.Errorf("phase %s", c[1].state.Phase)
	}
}

func TestLeave(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].send(`{"type":"leave"}`)
	if c[0].closed != rooms.ReasonLeft {
		t.Errorf("closed %q", c[0].closed)
	}
	st := c[1].read().state
	if len(st.Players) != 2 || !st.You.Host {
		t.Errorf("host leaving: %+v", st)
	}
	if _, err := f.hub.Connect(c[0].seat.Code, c[0].seat.Token); err != rooms.ErrBadToken {
		t.Errorf("old token: %v", err)
	}
	c[1].send(`{"type":"leave"}`)
	c[2].send(`{"type":"leave"}`)
	if _, err := f.hub.Lookup(c[0].seat.Code); err != rooms.ErrRoomNotFound {
		t.Errorf("empty room: %v", err)
	}
}

func TestSecondConnectionReplacesFirst(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 1)
	second := f.connect(c[0].seat)
	if c[0].read().closed != rooms.ReasonReplaced {
		t.Errorf("closed %q", c[0].closed)
	}
	c[0].s.Disconnect() // the old connection ending must not free the seat
	c[0].s.Handle([]byte(`{"type":"leave"}`))
	if st := second.send(`{"type":"rename","name":"Bo"}`).state; !st.Players[0].Connected || st.You.Name != "Bo" {
		t.Errorf("%+v", st)
	}
}

func TestHostHandover(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].s.Disconnect()
	f.clk.advance(rooms.HostGrace - time.Second)
	f.hub.Sweep()
	if c[1].read().state.You.Host {
		t.Fatal("handed over early")
	}
	f.clk.advance(time.Second)
	f.hub.Sweep()
	if !c[1].read().state.You.Host || c[2].read().state.You.Host {
		t.Fatal("longest-joined connected player is not host")
	}
	if f.connect(c[0].seat).state.You.Host {
		t.Error("returning host took the role back")
	}
}

func TestHostBackInTimeKeepsRole(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 2)
	c[0].s.Disconnect()
	f.clk.advance(rooms.HostGrace / 2)
	back := f.connect(c[0].seat)
	f.clk.advance(rooms.HostGrace)
	f.hub.Sweep()
	if !back.read().state.You.Host {
		t.Error("host lost the role")
	}
}

func TestExpiry(t *testing.T) {
	t.Run("nobody connected", func(t *testing.T) {
		f := newFixture(t)
		c := f.room("tap", 1)
		c[0].s.Disconnect()
		f.clk.advance(rooms.EmptyTTL - time.Second)
		f.hub.Sweep()
		if _, err := f.hub.Lookup(c[0].seat.Code); err != nil {
			t.Fatal(err)
		}
		f.clk.advance(time.Second)
		if _, err := f.hub.Lookup(c[0].seat.Code); err != rooms.ErrRoomNotFound {
			t.Errorf("got %v", err)
		}
	})
	t.Run("idle", func(t *testing.T) {
		f := newFixture(t)
		c := f.room("tap", 2)
		f.clk.advance(rooms.IdleTTL - time.Second)
		c[0].send(`{"type":"rename","name":"Ann"}`)
		f.clk.advance(rooms.IdleTTL - time.Second)
		f.hub.Sweep()
		if c[1].read().closed != "" {
			t.Fatal("expired while active")
		}
		f.clk.advance(time.Second)
		f.hub.Sweep()
		if c[1].read().closed != rooms.ReasonExpired {
			t.Errorf("closed %q", c[1].closed)
		}
	})
}

func TestNamesAndLimits(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 1)
	code := c[0].seat.Code
	if len(code) != 6 || strings.ContainsAny(code, "ILO01") {
		t.Errorf("code %q", code)
	}
	if got := f.join(strings.ToLower(code), "  a‮nnie \x00 ").state.You.Name; got != "annie" {
		t.Errorf("cleaned %q", got)
	}
	if got := f.join(code, "ann").state.You.Name; got != "ann 2" {
		t.Errorf("duplicate %q", got)
	}
	long := strings.Repeat("é", 20)
	f.join(code, long)
	if got := f.join(code, long).state.You.Name; got != strings.Repeat("é", 18)+" 2" {
		t.Errorf("long duplicate %q", got)
	}
	for _, bad := range []string{"", "  ", "‍", strings.Repeat("a", 21)} {
		if _, err := f.hub.Join(code, bad); err != rooms.ErrInvalidName {
			t.Errorf("%q: %v", bad, err)
		}
	}
	for i := 5; i < rooms.MaxPlayers; i++ {
		f.join(code, "x")
	}
	if _, err := f.hub.Join(code, "x"); err != rooms.ErrRoomFull {
		t.Errorf("full: %v", err)
	}
	for i := 1; i < rooms.MaxRooms; i++ {
		if _, err := f.hub.Create("tap", ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.hub.Create("tap", ""); err != rooms.ErrTooManyRooms {
		t.Errorf("rooms: %v", err)
	}
	if _, err := f.hub.Create("none", ""); err != rooms.ErrUnknownGame {
		t.Errorf("unknown: %v", err)
	}
}

func TestClose(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 1)
	f.hub.Close()
	if c[0].read().closed != rooms.ReasonShutdown {
		t.Errorf("closed %q", c[0].closed)
	}
	if _, err := f.hub.Create("tap", ""); err != rooms.ErrShuttingDown {
		t.Errorf("create: %v", err)
	}
}

// A client that never reads holds nothing up, and gets the latest state.
func TestSlowClient(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 2)
	for i := range 1000 {
		c[0].s.Handle(fmt.Appendf(nil, `{"type":"rename","name":"n%d"}`, i))
		c[1].s.Handle([]byte(`bad`))
	}
	msgs, _ := c[1].s.Take()
	if len(msgs) > 5 {
		t.Errorf("queued %d messages", len(msgs))
	}
	if !strings.Contains(string(msgs[len(msgs)-1]), "n999") {
		t.Error("latest state missing")
	}
}

func TestAbandonedRoundReturnsToLobby(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 3)
	c[0].send(`{"type":"start"}`)
	watcher := f.join(c[0].seat.Code, "Wes")
	for _, p := range c {
		p.s.Disconnect()
	}
	f.clk.advance(rooms.HostGrace - time.Second)
	f.hub.Sweep()
	if got := watcher.read().state.Phase; got != "round" {
		t.Fatalf("abandoned early: %s", got)
	}
	f.clk.advance(time.Second)
	f.hub.Sweep()
	if st := watcher.read().state; st.Phase != "lobby" || !st.You.Host {
		t.Fatalf("still stuck: %+v", st)
	}
}

func TestJoinGivesEmptyRoomTimeToConnect(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 1)
	c[0].s.Disconnect()
	f.clk.advance(rooms.EmptyTTL - time.Second)
	seat, err := f.hub.Join(c[0].seat.Code, "Bo")
	if err != nil {
		t.Fatal(err)
	}
	f.clk.advance(2 * time.Second)
	f.connect(seat)
}

func TestUnconnectedSeatsAreFreed(t *testing.T) {
	f := newFixture(t)
	c := f.room("tap", 1)
	code := c[0].seat.Code
	for i := 1; i < rooms.MaxPlayers; i++ {
		if _, err := f.hub.Join(code, "ghost"); err != nil {
			t.Fatal(err)
		}
	}
	f.clk.advance(rooms.ConnectGrace - time.Second)
	if _, err := f.hub.Join(code, "Bo"); err != rooms.ErrRoomFull {
		t.Fatalf("within the grace: %v", err)
	}
	f.clk.advance(time.Second)
	f.hub.Sweep()
	if st := c[0].read().state; len(st.Players) != 1 {
		t.Fatalf("players %+v", st.Players)
	}
	f.join(code, "Bo")

	// A room whose creator never connects goes too.
	seat, err := f.hub.Create("tap", "")
	if err != nil {
		t.Fatal(err)
	}
	f.clk.advance(rooms.ConnectGrace)
	if _, err := f.hub.Connect(seat.Code, seat.Token); err != rooms.ErrRoomNotFound {
		t.Errorf("abandoned room: %v", err)
	}
}

func TestRoomsPerOwner(t *testing.T) {
	f := newFixture(t)
	create := func(owner string) error {
		_, err := f.hub.CreateFor(owner, "tap", "")
		return err
	}
	for range rooms.MaxRoomsPerOwner {
		if err := create("a"); err != nil {
			t.Fatal(err)
		}
	}
	if err := create("a"); err != rooms.ErrTooManyRooms {
		t.Errorf("over the cap: %v", err)
	}
	if err := create("b"); err != nil {
		t.Errorf("another owner: %v", err)
	}
	f.clk.advance(rooms.ConnectGrace)
	if err := create("a"); err != nil {
		t.Errorf("after they went: %v", err)
	}
}

func TestCleanText(t *testing.T) {
	const family = "\U0001F469\u200d\U0001F467"
	for in, want := range map[string]string{
		"B\u200do\u200cb":                      "Bob",
		"Bo\ufe0f":                             "Bo",
		"a\u3164\u115f\u2800\U000E0041b":       "ab",
		"a\u00a0\u2003\u2028b":                 "a b",
		"a\xff\ufffdb":                         "ab",
		"Z" + strings.Repeat("\u0301", 50):     "Z" + strings.Repeat("\u0301", 3),
		family + " \u2764\ufe0f 1\ufe0f\u20e3": family + " \u2764\ufe0f 1\ufe0f\u20e3",
		"नमस्ते":                               "नमस्ते",
	} {
		if got, err := rooms.CleanText(in, 40); err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "\u3164", "\u2800 \u200b", "\u0301\u0301", "\ufe0f", strings.Repeat("a", 41)} {
		if got, err := rooms.CleanText(bad, 40); err != rooms.ErrInvalidMove {
			t.Errorf("%q: %q, %v", bad, got, err)
		}
	}
}

// timedGame reveals once everyone connected has moved and ends a minute later.
type timedGame struct{}

type timedRound struct {
	secretRound
	env      rooms.Env
	deadline time.Time
}

func (timedGame) Info() rooms.Info { return rooms.Info{Slug: "timed", Title: "Timed"} }
func (timedGame) NewRound(p []rooms.Player, env rooms.Env) (rooms.Round, error) {
	r := &timedRound{env: env, secretRound: secretRound{moved: map[string]bool{}}}
	for _, pl := range p {
		r.moved[pl.ID] = false
	}
	return r, nil
}
func (r *timedRound) Advance(connected []string) bool {
	now := r.env.Now()
	if r.deadline.IsZero() && r.secretRound.Done(connected) {
		r.deadline = now.Add(time.Minute)
		return true
	}
	return false
}
func (r *timedRound) View(string) any {
	return map[string]any{"revealed": !r.deadline.IsZero()}
}
func (r *timedRound) Done([]string) bool {
	return !r.deadline.IsZero() && !r.env.Now().Before(r.deadline)
}

func TestSecondsLeft(t *testing.T) {
	now := time.Unix(1000, 0)
	for d, want := range map[time.Duration]int{-time.Second: 0, 0: 0, time.Millisecond: 1, time.Second: 1, 61 * time.Second: 61} {
		if got := rooms.SecondsLeft(now, now.Add(d)); got != want {
			t.Errorf("SecondsLeft(%v) = %d, want %d", d, got, want)
		}
	}
}

func TestAdvancerRevealsAndTimesOut(t *testing.T) {
	f := newFixture(t)
	c := f.room("timed", 3)
	c[0].send(`{"type":"start"}`)
	for _, a := range c {
		a.read().send(`{"type":"move","move":{}}`)
	}
	if st := c[0].read().state; st.Phase != "round" || st.View["revealed"] != true {
		t.Fatalf("not revealed: %+v", st)
	}
	f.clk.advance(time.Minute)
	f.hub.Sweep()
	if st := c[0].read().state; st.Phase != "results" {
		t.Fatalf("phase %q after the deadline", st.Phase)
	}
}

// setupGame is secretGame with a host choice: options must be {"level":1}.
type setupGame struct{ secretGame }

func (setupGame) Info() rooms.Info {
	return rooms.Info{Slug: "setup", Title: "Setup", Setup: map[string]int{"levels": 1}}
}

func (g setupGame) NewConfiguredRound(p []rooms.Player, env rooms.Env, options json.RawMessage) (rooms.Round, error) {
	var o struct{ Level int }
	if options == nil {
		o.Level = 1
	} else if err := rooms.DecodeStrict(options, &o); err != nil {
		return nil, rooms.Error("bad_options")
	}
	if o.Level != 1 {
		return nil, rooms.Error("bad_level")
	}
	return g.NewRound(p, env)
}

func TestStartOptions(t *testing.T) {
	clk := &clock{t: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	f := fixture{t, clk, rooms.New(rooms.Options{Games: []rooms.Game{secretGame{}, setupGame{}}, Now: clk.now})}
	c := f.room("secret", 3)
	c[0].wantErr(`{"type":"start","options":{"level":1}}`, rooms.ErrInvalidMessage)
	c[0].send(`{"type":"pick","game":"setup"}`)
	if !strings.Contains(c[0].raw, `"setup":{"levels":1}`) {
		t.Errorf("no setup in the game info: %s", c[0].raw)
	}
	c[0].wantErr(`{"type":"start","options":{"level":2}}`, "bad_level")
	c[0].wantErr(`{"type":"start","options":[]}`, "bad_options")
	if c[0].state.Phase != "lobby" {
		t.Fatalf("a refused start started: %+v", c[0].state)
	}
	c[0].send(`{"type":"start","options":{"level":1}}`)
	if c[0].state.Phase != "round" {
		t.Fatalf("not started: %+v", c[0].state)
	}
	// Without options the game picks its defaults, and null is no options.
	for _, msg := range []string{`{"type":"start"}`, `{"type":"start","options":null}`} {
		for _, x := range c {
			x.send(`{"type":"move","move":{}}`)
		}
		c[0].send(`{"type":"again"}`)
		c[0].send(msg)
		if c[0].state.Phase != "round" {
			t.Fatalf("%s: %+v", msg, c[0].state)
		}
	}
}
