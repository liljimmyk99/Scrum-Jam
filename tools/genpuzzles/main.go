// Command genpuzzles writes a batch of daily puzzle files.
//
//	go run ./tools/genpuzzles -game guess-the-word -start 2026-12-11 -days 365 -out puzzles
//
// Existing files are never overwritten; they are listed as skipped.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/puzzles"
	"github.com/liljimmyk99/Scrum-Jam/tools/genpuzzles/gen"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "genpuzzles:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("genpuzzles", flag.ContinueOnError)
	game := fs.String("game", "guess-the-word", "game name")
	start := fs.String("start", "", "first date, YYYY-MM-DD")
	days := fs.Int("days", 365, "number of days")
	out := fs.String("out", "puzzles", "puzzles directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !puzzles.ValidDate(*start) {
		return puzzles.ErrInvalidDate
	}
	g, ok := gen.Registry()[*game]
	if !ok {
		var names []string
		for n := range gen.Registry() {
			names = append(names, n)
		}
		sort.Strings(names)
		return fmt.Errorf("unknown game %q (known: %v)", *game, names)
	}
	t, err := time.Parse("2006-01-02", *start)
	if err != nil {
		return puzzles.ErrInvalidDate
	}
	res, err := gen.Generate(*out, g, t, *days)
	if err != nil {
		return err
	}
	fmt.Printf("%s: wrote %d, skipped %d existing\n", g.Name(), len(res.Written), len(res.Skipped))
	for _, s := range res.Skipped {
		fmt.Println("skipped", s)
	}
	return nil
}
