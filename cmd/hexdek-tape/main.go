// Command hexdek-tape records one simulated Commander game as a plain-text
// "tape" a reviewer can read top to bottom or scrub through frame by frame.
//
//	hexdek-tape run  --decks a.txt,b.txt,c.txt,d.txt --seed 7 --out game.tape
//	hexdek-tape view game.tape --turn 3          # board at the start of turn 3
//	hexdek-tape view game.tape --frame 120 --context 5
//	hexdek-tape repl game.tape                   # n / b / t N / g N / / text / q
//
// Each frame is one engine event (the same events the engine logs), the
// decisions that led to it (hat traces and hat_decision events, with the
// options passed over where the hat recorded them; otherwise "choice not
// recorded"), and the board right after it. A CARD TEXT appendix carries
// oracle text for every card the game touched.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "run":
		cmdRun(os.Args[2:])
	case "view":
		cmdView(os.Args[2:], false)
	case "repl":
		cmdView(os.Args[2:], true)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: hexdek-tape run --decks a,b,c,d [--seed N] [--out file] [--table-rules] [--deck-plans]\n       hexdek-tape view <tape> [--turn N | --frame N] [--context K]\n       hexdek-tape repl <tape> [--turn N | --frame N]")
	os.Exit(2)
}

func cmdRun(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	decks := fs.String("decks", "", "comma-separated deck files (one per seat)")
	seed := fs.Int64("seed", 42, "game RNG seed")
	astPath := fs.String("ast", "data/rules/ast_dataset.jsonl", "AST dataset JSONL")
	oraclePath := fs.String("oracle", "data/rules/oracle-cards.json", "Scryfall oracle-cards.json (P/T supplement; optional)")
	out := fs.String("out", "", "tape output path (default stdout)")
	maxTurns := fs.Int("max-turns", 80, "turn cap")
	budget := fs.Int("hat-budget", 50, "yggdrasil budget (tournament default 50)")
	noise := fs.Float64("hat-noise", 0.2, "yggdrasil targeting noise (tournament default 0.2)")
	allEvents := fs.Bool("all-events", false, "also record engine bookkeeping events (priority passes, empty trigger checks, ...)")
	tableRules := fs.Bool("table-rules", false, "play by the pod's table rules (no early knockouts, spread attacks, ...)")
	deckPlans := fs.Bool("deck-plans", false, "use the hand-written plan of decks that have one")
	fs.Parse(args)
	paths := splitList(*decks)
	if len(paths) < 2 {
		log.Fatal("--decks needs at least 2 deck files")
	}
	corpus, err := astload.Load(*astPath)
	if err != nil {
		log.Fatalf("astload: %v", err)
	}
	meta, err := deckparser.LoadMetaFromJSONL(*astPath)
	if err != nil {
		log.Fatalf("meta: %v", err)
	}
	if *oraclePath != "" {
		if err := meta.SupplementWithOracleJSON(*oraclePath); err != nil {
			log.Printf("oracle supplement skipped: %v", err)
		}
	}
	var parsed []*deckparser.TournamentDeck
	for _, p := range paths {
		d, err := deckparser.ParseDeckFile(p, corpus, meta)
		if err != nil {
			log.Fatalf("parse %s: %v", p, err)
		}
		parsed = append(parsed, d)
	}
	tape, err := RecordGame(GameConfig{Decks: parsed, Paths: paths, Seed: *seed,
		MaxTurns: *maxTurns, HatBudget: *budget, HatNoise: *noise, AllEvents: *allEvents,
		TableRules: *tableRules, DeckPlans: *deckPlans})
	if err != nil {
		log.Fatal(err)
	}
	if app, err := CardTextAppendix(*astPath, tape.seen); err == nil {
		tape.Footer = app
	} else {
		log.Printf("card text appendix skipped: %v", err)
	}
	w := os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		w = f
	}
	if err := WriteTape(w, tape); err != nil {
		log.Fatal(err)
	}
}

func cmdView(args []string, repl bool) {
	if len(args) < 1 {
		usage()
	}
	path := args[0]
	fs := flag.NewFlagSet("view", flag.ExitOnError)
	turn := fs.Int("turn", -1, "jump to the first frame of this turn")
	frame := fs.Int("frame", -1, "jump to this frame number")
	context := fs.Int("context", 3, "preceding frames to list (view only)")
	fs.Parse(args[1:])
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	tape, err := ReadTape(f)
	if err != nil {
		log.Fatal(err)
	}
	i := 0
	switch {
	case *frame >= 0:
		i = *frame
	case *turn >= 0:
		if i = tape.FindTurn(*turn); i < 0 {
			log.Fatalf("no turn %d in tape", *turn)
		}
	}
	if repl {
		REPL(os.Stdin, os.Stdout, tape, i)
		return
	}
	RenderFrame(os.Stdout, tape, i, *context)
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
