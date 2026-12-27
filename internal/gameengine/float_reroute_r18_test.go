package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 (float_reroute.go): a spell whose pips the float can't pay as
// tapped is paid after re-tapping unspent speculative land taps, including
// along a chain. Godless Shrine floated {W} and Overgrown Tomb floated
// {B}; Grisly Salvage ({B}{G}) needs the Tomb's {G} and the Shrine's {B},
// so both lands move one step (W->B, B->G). 4 seats; verbatim prod rows.
func TestFloatRerouteR18_ChainOfTwoDualLands(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(floatRerouteR18Rows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(18)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
	seat := gs.Seats[0]
	for i, s := range gs.Seats {
		s.Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	land := func(name string, types ...string) *Permanent {
		ast, _ := corpus.Get(name)
		p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: append([]string{"land"}, types...), TypeLine: "Land"},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		seat.Battlefield = append(seat.Battlefield, p)
		return p
	}
	shrine := land("Godless Shrine", "plains", "swamp")
	tomb := land("Overgrown Tomb", "swamp", "forest")
	if !SpeculativeManaTap(gs, seat, shrine, func() bool { return TapLandForColor(gs, seat, shrine, "W") }) ||
		!SpeculativeManaTap(gs, seat, tomb, func() bool { return TapLandForColor(gs, seat, tomb, "B") }) {
		t.Fatal("setup: float taps failed")
	}
	ast, _ := corpus.Get("Grisly Salvage")
	salvage := &Card{Name: "Grisly Salvage", AST: ast, Owner: 0, Types: []string{"instant"}, TypeLine: "Instant",
		ManaCostString: "{B}{G}", CMC: 2}
	seat.Hand = append(seat.Hand, salvage)
	if !CanRerouteFloatFor(gs, seat, salvage.ManaCostString) {
		t.Fatal("CanRerouteFloatFor: the W/B + B/G float can pay {B}{G}")
	}
	if err := CastSpell(gs, 0, salvage, nil); err != nil {
		p := EnsureTypedPool(seat)
		t.Fatalf("Grisly Salvage not cast from a W/B + B/G float: %v (pool W%d B%d G%d)", err, p.W, p.B, p.G)
	}
}

// A float that no re-tap can fix stays refused: two Swamps for {B}{G}.
func TestFloatRerouteR18_NoRerouteWithoutASource(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(floatRerouteR18Rows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(18)), nil)
	seat := gs.Seats[0]
	ast, _ := corpus.Get("Godless Shrine")
	for i := 0; i < 2; i++ {
		p := &Permanent{Card: &Card{Name: "Godless Shrine", AST: ast, Owner: 0, Types: []string{"land", "plains", "swamp"}, TypeLine: "Land"},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		seat.Battlefield = append(seat.Battlefield, p)
		SpeculativeManaTap(gs, seat, p, func() bool { return TapLandForColor(gs, seat, p, "B") })
	}
	if CanRerouteFloatFor(gs, seat, "{B}{G}") || RerouteFloatFor(gs, seat, "{B}{G}") {
		t.Fatal("two W/B lands can't make {G}")
	}
	if p := EnsureTypedPool(seat); p.B != 2 {
		t.Fatalf("a failed reroute changed the pool: B%d", p.B)
	}
}

const floatRerouteR18Rows = `{"name": "Godless Shrine", "oracle_text": "({T}: Add {W} or {B}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped.", "type_line": "Land — Plains Swamp", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Godless Shrine", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay 2 life"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may pay 2 life. if you don't, it enters tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Overgrown Tomb", "oracle_text": "({T}: Add {B} or {G}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped.", "type_line": "Land — Swamp Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Overgrown Tomb", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay 2 life"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may pay 2 life. if you don't, it enters tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grisly Salvage", "oracle_text": "Reveal the top five cards of your library. You may put a creature or land card from among them into your hand. Put the rest into your graveyard.", "type_line": "Instant", "mana_cost": "{B}{G}", "cmc": 2.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Grisly Salvage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 5, "actor": "controller"}], "layer": null}, "raw": "reveal the top five cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may put a creature or land card from among them into your hand"], "layer": null}], "layer": null}, "raw": "you may put a creature or land card from among them into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Mill", "kind": "mill", "count": "rest", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put the rest into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
