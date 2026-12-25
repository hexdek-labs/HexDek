package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g704 (#84-#94, #489-#499): Countervailing Winds countered
// Sakura-Tribe Elder with 0 cards in its caster's graveyard. "Unless its
// controller pays {1} for each card in your graveyard" exports with no
// unless cost, so it was a hard counter. Row is the verbatim prod
// ast_dataset.jsonl entry.
const countervailingRow = `{"name": "Countervailing Winds", "oracle_text": "Counter target spell unless its controller pays {1} for each card in your graveyard.\nCycling {2} ({2}, Discard this card: Draw a card.)", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Countervailing Winds", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {1} for each card in your graveyard"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{2}"], "raw": "cycling {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func countervailingCast(t *testing.T, graveyard, oppMana int) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(countervailingRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Countervailing Winds")
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 1
	opp := &Card{Name: "Sakura-Tribe Elder", Owner: 1, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1}
	gs.Stack = append(gs.Stack, &StackItem{ID: 77, Controller: 1, Card: opp, Kind: "spell"})
	for i := 0; i < graveyard; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Dead", Owner: 0, Types: []string{"instant"}})
	}
	if oppMana > 0 {
		AddMana(gs, gs.Seats[1], "G", oppMana, "probe")
	}
	cw := &Card{Name: "Countervailing Winds", Owner: 0, Types: []string{"instant"}, CMC: 3, Colors: []string{"U"}, ManaCostString: "{2}{U}", AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, cw)
	AddMana(gs, gs.Seats[0], "U", 3, "probe")
	if err := CastSpell(gs, 0, cw, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	return gs, opp
}

func cwCountered(gs *GameState, c *Card) bool {
	for _, g := range gs.Seats[1].Graveyard {
		if g == c {
			return true
		}
	}
	return false
}

func TestCountervailingWinds_EmptyGraveyardCountersNothing(t *testing.T) {
	gs, opp := countervailingCast(t, 0, 0)
	if cwCountered(gs, opp) {
		t.Fatal("countered with a {0} tax (no cards in the caster's graveyard)")
	}
}

func TestCountervailingWinds_UnpaidTaxCounters(t *testing.T) {
	gs, opp := countervailingCast(t, 3, 0)
	if !cwCountered(gs, opp) {
		t.Fatal("a {3} tax its controller couldn't pay didn't counter the spell")
	}
}

func TestCountervailingWinds_PaidTaxDoesNotCounter(t *testing.T) {
	gs, opp := countervailingCast(t, 2, 3)
	if cwCountered(gs, opp) {
		t.Fatal("countered although its controller could pay the {2} tax")
	}
}
