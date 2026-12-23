package astload

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// #1206 — labelled activated costs ("Domain — {5}{R}:") must load with their
// mana in Cost.Mana. Rows are the exporter's real shape (2026-10 export).

const dragonkinRow = `{"name":"Dragonkin Berserker","ast":{"__ast_type__":"CardAST","name":"Dragonkin Berserker","abilities":[` +
	`{"__ast_type__":"Keyword","name":"first strike","args":[],"raw":"first strike"},` +
	`{"__ast_type__":"Activated","cost":{"__ast_type__":"Cost","mana":null,"tap":false,"untap":false,"sacrifice":null,"discard":null,"pay_life":null,"exile_self":false,"return_self_to_hand":false,"remove_counters":null,"extra":["boast - {4}{r}"]},` +
	`"effect":null,"timing_restriction":null,"raw":"boast - {4}{r}: create a 5/5 red dragon creature token with flying"}],` +
	`"parse_errors":[],"fully_parsed":true,"faces":[]}}`

const cohortRow = `{"name":"Cohort Probe","ast":{"__ast_type__":"CardAST","name":"Cohort Probe","abilities":[` +
	`{"__ast_type__":"Activated","cost":{"__ast_type__":"Cost","mana":null,"tap":false,"untap":false,"sacrifice":null,"discard":null,"pay_life":null,"exile_self":false,"return_self_to_hand":false,"remove_counters":null,"extra":["cohort - {t}","untap an untapped ally you control"]},` +
	`"effect":null,"timing_restriction":null,"raw":"cohort - {t}, untap an untapped ally you control: draw a card"}],` +
	`"parse_errors":[],"fully_parsed":true,"faces":[]}}`

const hybridRow = `{"name":"Hybrid Probe","ast":{"__ast_type__":"CardAST","name":"Hybrid Probe","abilities":[` +
	`{"__ast_type__":"Activated","cost":{"__ast_type__":"Cost","mana":null,"tap":false,"untap":false,"sacrifice":null,"discard":null,"pay_life":null,"exile_self":false,"return_self_to_hand":false,"remove_counters":null,"extra":["domain - {x}{g/u}{2}"]},` +
	`"effect":null,"timing_restriction":null,"raw":"domain - {x}{g/u}{2}: draw a card"}],` +
	`"parse_errors":[],"fully_parsed":true,"faces":[]}}`

const oddRow = `{"name":"Odd Probe","ast":{"__ast_type__":"CardAST","name":"Odd Probe","abilities":[` +
	`{"__ast_type__":"Activated","cost":{"__ast_type__":"Cost","mana":null,"tap":false,"untap":false,"sacrifice":null,"discard":null,"pay_life":null,"exile_self":false,"return_self_to_hand":false,"remove_counters":null,"extra":["share - {e}{e}"]},` +
	`"effect":null,"timing_restriction":null,"raw":"share - {e}{e}: draw a card"}],` +
	`"parse_errors":[],"fully_parsed":true,"faces":[]}}`

func firstActivated(t *testing.T, c *Corpus, name string) *gameast.Activated {
	t.Helper()
	card, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	for _, ab := range card.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			return a
		}
	}
	t.Fatalf("%s has no activated ability", name)
	return nil
}

func TestLabelledCost_ManaLifted(t *testing.T) {
	c := r140Load(t, dragonkinRow, cohortRow, hybridRow, oddRow)

	a := firstActivated(t, c, "Dragonkin Berserker")
	if a.Cost.Mana == nil || a.Cost.Mana.CMC() != 5 {
		t.Fatalf("boast - {4}{r}: Cost.Mana = %+v, want mana value 5", a.Cost.Mana)
	}
	if got := a.Cost.Mana.Symbols[1].Color; len(got) != 1 || got[0] != "R" {
		t.Fatalf("boast - {4}{r}: second symbol colour %v, want [R]", got)
	}
	if len(a.Cost.Extra) != 1 || a.Cost.Extra[0] != "boast - {4}{r}" {
		t.Fatalf("Extra must keep the label entry, got %v", a.Cost.Extra)
	}

	a = firstActivated(t, c, "Cohort Probe")
	if !a.Cost.Tap || a.Cost.Mana != nil {
		t.Fatalf("cohort - {t}: Tap=%v Mana=%+v, want Tap and no mana", a.Cost.Tap, a.Cost.Mana)
	}

	a = firstActivated(t, c, "Hybrid Probe")
	if a.Cost.Mana == nil || len(a.Cost.Mana.Symbols) != 3 || !a.Cost.Mana.Symbols[0].IsX ||
		len(a.Cost.Mana.Symbols[1].Color) != 2 || a.Cost.Mana.Symbols[2].Generic != 2 {
		t.Fatalf("domain - {x}{g/u}{2}: Cost.Mana = %+v", a.Cost.Mana)
	}

	a = firstActivated(t, c, "Odd Probe")
	if a.Cost.Mana != nil || a.Cost.Tap {
		t.Fatalf("unknown symbols must leave the cost untouched, got Mana=%+v Tap=%v", a.Cost.Mana, a.Cost.Tap)
	}
}
