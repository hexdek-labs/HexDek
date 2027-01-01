// Command hexdek-census measures how much of the card corpus the
// compiler has turned into typed parts. It loads the AST export through
// astload (the engine's own loader, every load-time fix-up applied),
// classifies every ability (typed / text-matched / unresolved /
// placeholder), joins the per_card handler registry, and writes a
// Markdown report plus a JSON dump. See internal/census.
//
//	go run ./cmd/hexdek-census --ast data/rules/ast_dataset.jsonl --out /tmp/census
//
// The reports are large and regenerated on demand: do not commit them.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/census"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/gameengine/per_card"
)

func main() {
	astPath := flag.String("ast", "data/rules/ast_dataset.jsonl", "AST JSONL export")
	outDir := flag.String("out", "census-out", "output directory for census.md / census.json")
	noProbe := flag.Bool("no-probe", false, "do not ask the runtime text matcher; every fallback clause counts as unresolved")
	topClusters := flag.Int("top-clusters", 60, "clusters in the Markdown report")
	topPhrases := flag.Int("top-phrases", 120, "phrases in the Markdown report")
	flag.Parse()

	corpus, err := astload.Load(*astPath)
	if err != nil {
		log.Fatalf("load corpus: %v", err)
	}
	rows, err := census.LoadRows(*astPath)
	if err != nil {
		log.Fatalf("load rows: %v", err)
	}
	in := census.Input{
		Rows:      map[string]census.Row{},
		Handlers:  map[string]bool{},
		Normalize: per_card.NormalizeName,
	}
	for _, name := range corpus.Names() {
		card, ok := corpus.Get(name)
		if !ok {
			continue
		}
		in.Cards = append(in.Cards, card)
		in.Rows[card.Name] = rows[name]
	}
	in.Cards = dedupe(in.Cards)
	for _, n := range per_card.Global().RegisteredCardNames() {
		in.Handlers[n] = true
	}
	if !*noProbe {
		in.Probe = gameengine.ProbeResidualText
		in.StaticProbe = gameengine.ProbeStaticText
		in.TailContinues = gameengine.IfTailContinues
		in.InsteadRiders = gameengine.InsteadRiderTexts
		in.SpellBodies = gameengine.AbilityWordSpellBodies
		in.EffectKindUnread = gameengine.EffectKindUnread
		in.SpellWithoutBody = gameengine.SpellWithoutBody
	}
	rep := census.Analyze(in)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	md, err := os.Create(filepath.Join(*outDir, "census.md"))
	if err != nil {
		log.Fatal(err)
	}
	census.WriteMarkdown(md, rep, *topClusters, *topPhrases)
	md.Close()
	js, err := os.Create(filepath.Join(*outDir, "census.json"))
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(js)
	enc.SetIndent("", " ")
	if err := enc.Encode(rep); err != nil {
		log.Fatal(err)
	}
	js.Close()
	h := rep.Headline
	fmt.Printf("cards=%d clean=%d text_matched=%d not_fully_compiled=%d placeholder=%d (no handler %d) unresolved=%d handler_over_unresolved=%d handlers=%d\n",
		h.Cards, h.Clean, h.TextMatched, h.CardsNotFullyCompiled, h.Placeholder, h.PlaceholderWithoutHandler, h.Unresolved, h.HandlerOverUnresolved, h.HandlersRegistered)
}

func dedupe(cards []*gameast.CardAST) []*gameast.CardAST {
	seen := map[*gameast.CardAST]bool{}
	out := cards[:0]
	for _, c := range cards {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}
