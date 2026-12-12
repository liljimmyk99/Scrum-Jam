package puzzlefiles_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games"
	_ "github.com/liljimmyk99/Scrum-Jam/internal/games/all"
	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	puzzlefiles "github.com/liljimmyk99/Scrum-Jam/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/web"
)

// A game folder or puzzle file on disk that go:embed misses fails here.
func TestEveryPuzzleOnDiskIsEmbedded(t *testing.T) {
	onDisk, err := fs.Glob(os.DirFS("."), "*/*.json")
	if err != nil || len(onDisk) == 0 {
		t.Fatalf("glob: %d files, %v", len(onDisk), err)
	}
	for _, name := range onDisk {
		if _, err := fs.Stat(puzzlefiles.Files, name); err != nil {
			t.Errorf("%s is not embedded: %v", name, err)
		}
	}
}

func TestEmbeddedPuzzlesParse(t *testing.T) {
	l := puzzles.New(puzzlefiles.Files, nil, nil)
	names, err := fs.Glob(puzzlefiles.Files, "*/*.json")
	if err != nil || len(names) == 0 {
		t.Fatalf("glob: %d files, %v", len(names), err)
	}
	for _, name := range names {
		game := path.Dir(name)
		validate := func(raw json.RawMessage) error {
			_, err := guesstheword.ParsePuzzle(raw)
			return err
		}
		if game != guesstheword.Game {
			g, ok := games.Lookup(game)
			if !ok {
				t.Errorf("%s: no game registered for this folder", name)
				continue
			}
			validate = g.Validate
		}
		raw, err := l.ForDate(game, strings.TrimSuffix(path.Base(name), ".json"))
		if err == nil {
			err = validate(raw)
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Every registered game has a puzzle for the launch date and a page.
func TestEveryGameHasPuzzlesAndAPage(t *testing.T) {
	for _, g := range games.All() {
		if _, err := fs.Stat(puzzlefiles.Files, g.Name()+"/2026-12-11.json"); err != nil {
			t.Errorf("%s: no puzzle for 2026-12-11: %v", g.Name(), err)
		}
		if _, err := fs.Stat(web.Files, g.Name()+".html"); err != nil {
			t.Errorf("%s: no page: %v", g.Name(), err)
		}
	}
}
