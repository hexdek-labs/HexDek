package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Isochron Scepter: "{2}, {T}: You may copy the exiled card. If you do,
// you may cast the copy without paying its mana cost." The handler built a
// copy and only ran per-card resolve hooks, so a Lightning Bolt imprint did
// nothing. Registry loaded; verbatim rows; four seats.
const scepterRows = `{"name": "Lightning Bolt", "oracle_text": "Lightning Bolt deals 3 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Bolt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Isochron Scepter", "oracle_text": "Imprint — When this artifact enters, you may exile an instant card with mana value 2 or less from your hand.\n{2}, {T}: You may copy the exiled card. If you do, you may cast the copy without paying its mana cost.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Isochron Scepter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["imprint", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may exile an instant card with mana value 2 or less from your hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this artifact enters, you may exile an instant card with mana value 2 or less from your hand"}], "layer": null}, "raw": "imprint - when this artifact enters, you may exile an instant card with mana value 2 or less from your hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["copy the exiled card"]}, "body": {"__ast_type__": "Modification", "kind": "may_cast_copy_free", "args": [], "layer": null}, "else_body": null}}, "timing_restriction": null, "raw": "{2}, {t}: you may copy the exiled card. if you do, you may cast the copy without paying its mana cost"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Opt", "oracle_text": "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Opt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Scry", "kind": "scry", "count": 1}], "layer": null}, "raw": "scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func scepterGame(t *testing.T, imprint string, types ...string) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(scepterRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *gameengine.Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &gameengine.Card{Name: n, Owner: 0, AST: a}
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(707)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		for j := 0; j < 4; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
		}
	}
	spell := get(imprint)
	spell.Types, spell.ManaCostString, spell.CMC = types, "{R}", 1
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	sc := get("Isochron Scepter")
	sc.Types, sc.ManaCostString, sc.CMC = []string{"artifact"}, "{2}", 2
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, sc)
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "probe")
	if err := gameengine.CastSpell(gs, 0, sc, nil); err != nil {
		t.Fatalf("cast Isochron Scepter: %v", err)
	}
	gameengine.DrainStack(gs)
	var p *gameengine.Permanent
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card == sc {
			p = q
		}
	}
	if p == nil {
		t.Fatal("Isochron Scepter should be on the battlefield")
	}
	return gs, p, spell
}

func TestScepter_BoltCopyDeals3(t *testing.T) {
	gs, sc, bolt := scepterGame(t, "Lightning Bolt", "instant")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "probe")
	if err := gameengine.ActivateAbility(gs, 0, sc, 1, nil); err != nil {
		t.Fatalf("activate Isochron Scepter: %v", err)
	}
	gameengine.DrainStack(gs)
	lost := 0
	for i := 1; i < 4; i++ {
		lost += 40 - gs.Seats[i].Life
	}
	if lost != 3 {
		t.Fatalf("the Bolt copy deals 3 to an opponent, total lost=%d", lost)
	}
	inExile := false
	for _, c := range gs.Seats[0].Exile {
		if c == bolt {
			inExile = true
		}
	}
	if !inExile || len(gs.Seats[0].Graveyard) != 0 {
		t.Fatalf("the imprinted Bolt stays exiled and the copy ceases to exist (exile=%v graveyard=%d)", inExile, len(gs.Seats[0].Graveyard))
	}
}

// Sibling (not on the benchmark): an Opt imprint draws a card.
func TestScepter_OptCopyDraws(t *testing.T) {
	gs, sc, _ := scepterGame(t, "Opt", "instant")
	before := len(gs.Seats[0].Hand)
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "probe")
	if err := gameengine.ActivateAbility(gs, 0, sc, 1, nil); err != nil {
		t.Fatalf("activate Isochron Scepter: %v", err)
	}
	gameengine.DrainStack(gs)
	if len(gs.Seats[0].Hand) != before+1 {
		t.Fatalf("the Opt copy draws a card, hand %d -> %d", before, len(gs.Seats[0].Hand))
	}
}
