// Command hexdek-astdiff compares two AST datasets by what the engine can
// read from each card (gameengine.EngineReadFeatures) and reports the
// features the NEW dataset loses: shapes the engine consumed before and
// cannot read now. Run it on every exporter / re-export candidate before
// it ships:
//
//	go run ./cmd/hexdek-astdiff --old data/rules/ast_dataset.jsonl --new candidate.jsonl
//
// Exit status 1 when more cards than --max-lost lose a feature.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func main() {
	oldPath := flag.String("old", "", "current AST dataset (JSONL)")
	newPath := flag.String("new", "", "candidate AST dataset (JSONL)")
	maxLost := flag.Int("max-lost", 0, "cards allowed to lose a feature before the exit status is 1")
	show := flag.Int("show", 40, "cards to list per lost feature")
	flag.Parse()
	if *oldPath == "" || *newPath == "" {
		fmt.Fprintln(os.Stderr, "usage: hexdek-astdiff --old A.jsonl --new B.jsonl")
		os.Exit(2)
	}
	oldC, err := astload.Load(*oldPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	newC, err := astload.Load(*newPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	report := gameengine.DiffEngineReadFeatures(oldC, newC)
	fmt.Printf("cards compared: %d   cards losing a feature: %d   cards gaining one: %d\n",
		report.Compared, len(report.LostCards), len(report.GainedCards))
	feats := make([]string, 0, len(report.LostByFeature))
	for f := range report.LostByFeature {
		feats = append(feats, f)
	}
	sort.Slice(feats, func(i, j int) bool {
		li, lj := len(report.LostByFeature[feats[i]]), len(report.LostByFeature[feats[j]])
		if li != lj {
			return li > lj
		}
		return feats[i] < feats[j]
	})
	for _, f := range feats {
		cards := report.LostByFeature[f]
		sort.Strings(cards)
		n := len(cards)
		if n > *show {
			n = *show
		}
		fmt.Printf("LOST %-50s %4d  %v\n", f, len(cards), cards[:n])
	}
	if len(report.LostCards) > *maxLost {
		os.Exit(1)
	}
}
