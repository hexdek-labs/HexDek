// Package masgames plays the full-game tables of the MAS benchmark
// (tables/tables.json of github.com/wylieconlon/mas-benchmark, CC BY 4.0,
// read as data) with HexDek's own player in every seat, and writes each
// game in the benchmark's published recording format (docs/games.md of
// that repository). The recorder is HexDek's own implementation of that
// format; it only observes the game (engine events and turn-step hooks)
// and never changes what a player does.
package masgames

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// TablesFile is tables/tables.json: the decks and the runnable tables.
type TablesFile struct {
	Decks  map[string]Deck `json:"decks"`
	Tables []Table         `json:"tables"`
}

// Deck is one deck of the benchmark.
type Deck struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Commanders []string        `json:"commanders"`
	Cards      [][]interface{} `json:"cards"` // [name, count]
}

// Table is one four-deck table.
type Table struct {
	Table string   `json:"table"`
	Index int      `json:"index"`
	Kind  string   `json:"kind"`
	Seats []string `json:"seats"`
}

// LoadTables reads a tables.json file.
func LoadTables(path string) (*TablesFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var t TablesFile
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

// DeckText renders a deck as a HexDek deck list ("N Card" lines and one
// "COMMANDER: Name" line per commander).
func DeckText(d Deck) string {
	var b strings.Builder
	for _, c := range d.Cards {
		if len(c) < 2 {
			continue
		}
		name, _ := c[0].(string)
		n := 1
		if f, ok := c[1].(float64); ok {
			n = int(f)
		}
		if name == "" || n <= 0 {
			continue
		}
		fmt.Fprintf(&b, "%d %s\n", n, name)
	}
	for _, c := range d.Commanders {
		fmt.Fprintf(&b, "COMMANDER: %s\n", c)
	}
	return b.String()
}

// WriteDecks writes every deck the given tables use into dir as
// <id>.txt, and returns the paths by deck id.
func WriteDecks(t *TablesFile, tables []Table, dir string) (map[string]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	need := map[string]bool{}
	for _, tb := range tables {
		for _, s := range tb.Seats {
			need[s] = true
		}
	}
	ids := make([]string, 0, len(need))
	for id := range need {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := map[string]string{}
	for _, id := range ids {
		d, ok := t.Decks[id]
		if !ok {
			return nil, fmt.Errorf("table deck %q not in tables file", id)
		}
		p := filepath.Join(dir, id+".txt")
		if err := os.WriteFile(p, []byte(DeckText(d)), 0o644); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, nil
}
