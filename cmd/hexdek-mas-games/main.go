// Command hexdek-mas-games plays the MAS benchmark's full-game tables with
// HexDek's own player in every seat and writes each game in the
// benchmark's recording format (internal/masgames).
//
//	go run ./cmd/hexdek-mas-games --tables tables.json --out DIR [--only same-000,...]
package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/masgames"
)

func main() {
	tablesPath := flag.String("tables", "", "tables.json of the benchmark")
	out := flag.String("out", "mas-games", "output folder")
	ast := flag.String("ast", "data/rules/ast_dataset.jsonl", "AST dataset")
	oracle := flag.String("oracle", "data/rules/oracle-cards.json", "Scryfall oracle-cards.json")
	only := flag.String("only", "", "comma-separated table names")
	seed := flag.Int64("seed", 1, "base seed (a table plays with seed + its index)")
	limit := flag.Duration("limit", 300*time.Second, "wall-clock limit for one game")
	maxTurns := flag.Int("max-turns", 300, "cap on turns of a player")
	budget := flag.Int("budget", 50, "Yggdrasil budget")
	version := flag.String("version", "", "engine version for the game line")
	probe := flag.Bool("probe", false, "print a summary instead of recording")
	noRecord := flag.Bool("no-record", false, "play without the recorder (to check that recording does not change play)")
	writeDecks := flag.Bool("write-decks", false, "write every table's decks into OUT/decks and exit (for hexdek-freya --all-decks)")
	flag.Parse()

	t, err := masgames.LoadTables(*tablesPath)
	if err != nil {
		log.Fatal(err)
	}
	var tables []masgames.Table
	want := map[string]bool{}
	for _, s := range strings.Split(*only, ",") {
		if s = strings.TrimSpace(s); s != "" {
			want[s] = true
		}
	}
	for _, tb := range t.Tables {
		if len(want) == 0 || want[tb.Table] {
			tables = append(tables, tb)
		}
	}
	if *writeDecks {
		if _, err := masgames.WriteDecks(t, t.Tables, filepath.Join(*out, "decks")); err != nil {
			log.Fatal(err)
		}
		return
	}
	corpus, err := astload.Load(*ast)
	if err != nil {
		log.Fatal(err)
	}
	meta, err := deckparser.LoadMetaFromJSONL(*ast)
	if err != nil {
		log.Fatal(err)
	}
	if err := meta.SupplementWithOracleJSON(*oracle); err != nil {
		log.Fatal(err)
	}
	paths, err := masgames.WriteDecks(t, tables, filepath.Join(*out, "decks"))
	if err != nil {
		log.Fatal(err)
	}
	gamesDir := filepath.Join(*out, "games")
	if err := os.MkdirAll(gamesDir, 0o755); err != nil {
		log.Fatal(err)
	}
	opt := masgames.Options{Corpus: corpus, Meta: meta, Seed: *seed, MaxTurns: *maxTurns, Limit: *limit,
		Budget: *budget, Version: *version, Setting: "default"}
	for _, tb := range tables {
		rec := masgames.NewRecorder()
		start := time.Now()
		if *noRecord {
			res := masgames.PlayTable(tb, paths, opt, nil)
			fmt.Printf("%s\t%s\twinner=%d\tturns=%d\t%.1fs\n", tb.Table, res.End, res.Winner, res.Turns, time.Since(start).Seconds())
			continue
		}
		res := masgames.PlayTable(tb, paths, opt, rec)
		if *probe {
			fmt.Print(rec.ProbeReport())
		} else {
			f, err := os.Create(filepath.Join(gamesDir, tb.Table+".jsonl.gz"))
			if err != nil {
				log.Fatal(err)
			}
			zw := gzip.NewWriter(f)
			if err := rec.Write(zw); err != nil {
				log.Fatal(err)
			}
			zw.Close()
			f.Close()
		}
		fmt.Printf("%s\t%s\twinner=%d\tturns=%d\tcasts=%d\t%.1fs\t%s\n", tb.Table, res.End, res.Winner, res.Turns, res.Casts, time.Since(start).Seconds(), strings.Join(rec.Notes(), " | "))
	}
}
