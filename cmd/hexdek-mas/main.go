// Command hexdek-mas runs the rules boards of the mas-benchmark
// (github.com/wylieconlon/mas-benchmark, boards under CC BY 4.0) on the
// HexDek engine and prints a per-board table.
//
//	hexdek-mas --boards data/mas-benchmark/rules.json \
//	    --ast data/rules/ast_dataset.jsonl --oracle data/rules/oracle-cards.json \
//	    [--only id,id] [--json out.json] [--md out.md] [-v]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/hexdek/hexdek/internal/masbench"
)

func main() {
	boardsPath := flag.String("boards", "data/mas-benchmark/rules.json", "rules boards (JSON array)")
	astPath := flag.String("ast", "data/rules/ast_dataset.jsonl", "AST dataset JSONL")
	oraclePath := flag.String("oracle", "data/rules/oracle-cards.json", "Scryfall oracle-cards.json (power/toughness, faces)")
	only := flag.String("only", "", "comma-separated board ids")
	jsonOut := flag.String("json", "", "write results as JSON")
	mdOut := flag.String("md", "", "append the markdown table to this file")
	title := flag.String("title", "", "heading for the markdown table")
	verbose := flag.Bool("v", false, "print notes for each board")
	trace := flag.String("trace", "", "comma-separated board ids whose engine events are printed")
	writeSample := flag.String("write-sample", "", "write the corpus/oracle rows the boards need into this directory and exit")
	flag.Parse()

	var boards []*masbench.Board
	for _, p := range strings.Split(*boardsPath, ",") {
		bs, err := masbench.LoadBoards(strings.TrimSpace(p))
		if err != nil {
			log.Fatal(err)
		}
		boards = append(boards, bs...)
	}
	if *writeSample != "" {
		if err := masbench.WriteSample(masbench.SampleNames(boards), *astPath, *oraclePath, *writeSample); err != nil {
			log.Fatal(err)
		}
		return
	}
	src, err := masbench.LoadCardSource(*astPath, *oraclePath)
	if err != nil {
		log.Fatal(err)
	}
	ids := map[string]bool{}
	for _, id := range strings.Split(*only, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids[id] = true
		}
	}
	for _, id := range strings.Split(*trace, ",") {
		if id = strings.TrimSpace(id); id != "" {
			masbench.TraceBoards[id] = true
		}
	}
	results := masbench.RunAll(boards, src, ids)
	for _, r := range results {
		line := fmt.Sprintf("%-12s %-28s %s", r.Status, r.ID, r.Area)
		switch r.Status {
		case masbench.StatusWrong:
			line += "  FAILED: " + strings.Join(r.Failed, "; ")
		case masbench.StatusGap:
			line += "  GAP: " + r.Gap
		}
		fmt.Println(line)
		if *verbose || masbench.TraceBoards[r.ID] {
			for _, n := range r.Notes {
				fmt.Println("      note:", n)
			}
			for _, f := range r.Failed {
				fmt.Println("      failed:", f)
			}
		}
		for _, t := range r.Trace {
			fmt.Println("      ev:", t)
		}
	}
	s := masbench.Summary(results)
	fmt.Printf("\n%d boards: %d right, %d wrong, %d harness gaps\n", len(results), s[masbench.StatusRight], s[masbench.StatusWrong], s[masbench.StatusGap])
	if *jsonOut != "" {
		data, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*jsonOut, data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
	if *mdOut != "" {
		f, err := os.OpenFile(*mdOut, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		if *title != "" {
			fmt.Fprintf(f, "## %s\n\n", *title)
		}
		masbench.WriteMarkdown(f, results)
		f.Close()
	}
}
