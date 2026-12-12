package puzzlefiles_test

import (
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/internal/games/guesstheword"
	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	puzzlefiles "github.com/liljimmyk99/Scrum-Jam/puzzles"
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
	names, err := fs.Glob(puzzlefiles.Files, guesstheword.Game+"/*.json")
	if err != nil || len(names) == 0 {
		t.Fatalf("glob: %d files, %v", len(names), err)
	}
	for _, name := range names {
		raw, err := l.ForDate(guesstheword.Game, strings.TrimSuffix(path.Base(name), ".json"))
		if err == nil {
			_, err = guesstheword.ParsePuzzle(raw)
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
