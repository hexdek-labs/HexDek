package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever a player casts their second spell each turn, this creature
// connives." The cast reader knew only "your Nth spell", and the effect
// kept a stray "each turn, ". Connive itself drew without the draw
// pipeline, discarded the last card without asking, and placed counters
// raw. Rows are verbatim; four seats.
const secondSpellRows = `{"name": "Ponder", "oracle_text": "Look at the top three cards of your library, then put them back in any order. You may shuffle.\nDraw a card.", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ponder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}], "layer": null}, "raw": "look at the top three cards of your library, then put them back in any order"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}], "layer": null}, "raw": "you may shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ledger Shredder", "oracle_text": "Flying\nWhenever a player casts their second spell each turn, this creature connives. (Draw a card, then discard a card. If you discarded a nonland card, put a +1/+1 counter on this creature.)", "type_line": "Creature — Bird Advisor", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ledger Shredder", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, this creature connives"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts their second spell each turn, this creature connives"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kraum, Ludevic's Opus", "oracle_text": "Flying, haste\nWhenever an opponent casts their second spell each turn, draw a card.\nPartner (You can have two commanders if both have partner.)", "type_line": "Legendary Creature — Zombie Horror", "mana_cost": "{3}{U}{R}", "cmc": 5.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kraum, Ludevic's Opus", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, draw a card"], "layer": null}, "intervening_if": null, "raw": "whenever an opponent casts their second spell each turn, draw a card"}, {"__ast_type__": "Keyword", "name": "partner", "args": [], "raw": "partner"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func secondSpellGame(t *testing.T, watcher string, watcherSeat int) (*GameState, *Permanent, func(seat int)) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(secondSpellRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7015)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 6; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Grizzly Bears", Owner: i, Types: []string{"creature"}})
		}
	}
	wa, ok := corpus.Get(watcher)
	if !ok {
		t.Fatalf("fixture missing %q", watcher)
	}
	w := addBattlefieldWithAST(gs, watcherSeat, watcher, 1, 3, wa, "creature")
	pa, _ := corpus.Get("Ponder")
	cast := func(seat int) {
		c := &Card{Name: "Ponder", Owner: seat, AST: pa, Types: []string{"sorcery"}, ManaCostString: "{U}", CMC: 1}
		gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
		AddMana(gs, gs.Seats[seat], "U", 1, "probe")
		if err := CastSpell(gs, seat, c, nil); err != nil {
			t.Fatalf("cast Ponder: %v", err)
		}
		DrainStack(gs)
	}
	return gs, w, cast
}

func TestSecondSpell_LedgerShredderConnives(t *testing.T) {
	gs, shredder, cast := secondSpellGame(t, "Ledger Shredder", 1)
	cast(2)
	if len(gs.Seats[1].Graveyard) != 0 {
		t.Fatal("the first spell doesn't trigger Ledger Shredder")
	}
	cast(2)
	if len(gs.Seats[1].Graveyard) != 1 {
		t.Fatalf("the second spell: Ledger Shredder connives (draw, discard), graveyard=%d", len(gs.Seats[1].Graveyard))
	}
	if shredder.Counters["+1/+1"] != 1 {
		t.Fatalf("a nonland card was discarded: one +1/+1 counter, got %d", shredder.Counters["+1/+1"])
	}
}

// Sibling (not on the benchmark): Kraum draws on an opponent's second
// spell, not on its controller's.
func TestSecondSpell_KraumOpponentOnly(t *testing.T) {
	gs, _, cast := secondSpellGame(t, "Kraum, Ludevic's Opus", 1)
	before := len(gs.Seats[1].Hand)
	cast(2)
	cast(2)
	if got := len(gs.Seats[1].Hand); got != before+1 {
		t.Fatalf("an opponent's second spell: Kraum draws a card, hand %d -> %d", before, got)
	}
	gs.Active = 1
	cast(1)
	cast(1)
	if got := len(gs.Seats[1].Hand); got != before+1+2 { // two Ponders drew two
		t.Fatalf("its controller's second spell doesn't trigger Kraum, hand=%d", got)
	}
}
