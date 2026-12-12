// Package demo is a tiny room game for trying the room flow: everyone taps
// one button, and the earlier you tap the more you score. It is offered only
// with ROOMS_DEMO=1.
package demo

import (
	"encoding/json"
	"slices"

	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

// Game implements rooms.Game.
type Game struct{}

// Info implements rooms.Game.
func (Game) Info() rooms.Info {
	return rooms.Info{
		Slug:       "tap",
		Title:      "Tap the Button",
		Blurb:      "A test game: be the first to tap.",
		HowTo:      []string{"Wait for the round to start.", "Tap the button.", "The earlier you tap, the more you score."},
		MinPlayers: rooms.MinPlayers,
	}
}

// NewRound implements rooms.Game.
func (Game) NewRound(players []rooms.Player, _ rooms.Env) (rooms.Round, error) {
	return &round{players: players}, nil
}

type round struct {
	players []rooms.Player
	order   []string // who has tapped, first first
}

type view struct {
	CanTap bool `json:"canTap"`
	Place  int  `json:"place"`
	Tapped int  `json:"tapped"`
	Total  int  `json:"total"`
}

func (r *round) Move(id string, move json.RawMessage) error {
	var m struct {
		Tap bool `json:"tap"`
	}
	if err := rooms.DecodeStrict(move, &m); err != nil || !m.Tap {
		return rooms.ErrInvalidMove
	}
	if slices.Contains(r.order, id) {
		return rooms.Error("already_tapped")
	}
	r.order = append(r.order, id)
	return nil
}

func (r *round) View(id string) any {
	place := slices.Index(r.order, id) + 1
	playing := slices.ContainsFunc(r.players, func(p rooms.Player) bool { return p.ID == id })
	return view{CanTap: playing && place == 0, Place: place, Tapped: len(r.order), Total: len(r.players)}
}

func (r *round) Done(connected []string) bool {
	return !slices.ContainsFunc(connected, func(id string) bool { return !slices.Contains(r.order, id) })
}

func (r *round) Scores() []rooms.Score {
	out := make([]rooms.Score, len(r.players))
	for i, p := range r.players {
		out[i] = rooms.Score{PlayerID: p.ID}
		if at := slices.Index(r.order, p.ID); at >= 0 {
			out[i].Points = len(r.players) - at
		}
	}
	return out
}

func (r *round) Highlights() []rooms.Highlight {
	if len(r.order) == 0 {
		return nil
	}
	return []rooms.Highlight{{Label: "Fastest finger", PlayerID: r.order[0]}}
}
