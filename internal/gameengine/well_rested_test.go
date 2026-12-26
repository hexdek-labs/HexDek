package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1106: Well Rested's granted "Whenever this creature becomes
// untapped, put two +1/+1 counters on it, then you gain 2 life and draw a
// card. This ability triggers only once each turn." never fired; the
// enchanted Reckless Fireweaver untapped three times. Verbatim prod row.
const wellRestedRow = `{"name": "Well Rested", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature becomes untapped, put two +1/+1 counters on it, then you gain 2 life and draw a card. This ability triggers only once each turn.\"", "type_line": "Enchantment — Aura", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Well Rested", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature becomes untapped, put two +1/+1 counters on it, then you gain 2 life and draw a card. this ability triggers only once each turn.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature becomes untapped, put two +1/+1 counters on it, then you gain 2 life and draw a card. this ability triggers only once each turn.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestWellRested_UntapTriggerOncePerTurn(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(wellRestedRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Well Rested")
	if !ok {
		t.Fatal("no Well Rested row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 18, 2, "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[2].Library = append(gs.Seats[2].Library, &Card{Name: "Card", Owner: 2, Types: []string{"instant"}})
	}
	fw := addBattlefield(gs, 2, "Reckless Fireweaver", 1, 3, "creature")
	aura := addBattlefield(gs, 2, "Well Rested", 0, 0, "enchantment", "aura")
	aura.Card.AST = ast
	aura.AttachedTo = fw
	fw.Tapped = true
	UntapPermanent(gs, fw, "test")
	DrainStack(gs)
	if got := fw.Counters["+1/+1"]; got != 2 {
		t.Fatalf("%d +1/+1 counters after untapping, want 2", got)
	}
	if got := gs.Seats[2].Life; got != 22 {
		t.Fatalf("life %d, want 22", got)
	}
	if got := len(gs.Seats[2].Hand); got != 1 {
		t.Fatalf("hand %d, want 1", got)
	}
	fw.Tapped = true
	UntapPermanent(gs, fw, "test")
	DrainStack(gs)
	if got := fw.Counters["+1/+1"]; got != 2 {
		t.Fatalf("%d counters after a second untap this turn, want 2 (triggers only once each turn)", got)
	}
}
