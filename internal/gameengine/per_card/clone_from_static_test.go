package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "You may have this enter as a copy of <scope>" works from the card's own
// static (CR 707.5, 614.1c), not only for the four cards with a named
// handler. Sculpting Steel cast for real copies an opponent's Mind Stone;
// Vesuva copies a Forest and enters tapped; Mirror Image ("a creature you
// control") copies my Hill Giant and never an opponent's. Real rows, four
// seats.
func TestCloneFromStatic_EntersAsACopy(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(cloneStaticRows))
	if err != nil {
		t.Fatal(err)
	}
	card := func(n string, owner int, types ...string) *gameengine.Card {
		ast, _ := corpus.Get(n)
		return &gameengine.Card{Name: n, AST: ast, Owner: owner, Types: types}
	}
	perm := func(gs *gameengine.GameState, seat int, c *gameengine.Card) *gameengine.Permanent {
		p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	newGS := func() *gameengine.GameState {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(47)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		return gs
	}
	entered := func(gs *gameengine.GameState, c *gameengine.Card) *gameengine.Permanent {
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == c || (p.OriginalCard == c) {
				return p
			}
		}
		return nil
	}

	// Sculpting Steel, cast: copies seat 1's Mind Stone.
	gs := newGS()
	perm(gs, 1, card("Mind Stone", 1, "artifact"))
	steel := card("Sculpting Steel", 0, "artifact")
	steel.ManaCostString, steel.CMC = "{3}", 3
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, steel)
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "probe")
	if err := gameengine.CastSpell(gs, 0, steel, nil); err != nil {
		t.Fatalf("Sculpting Steel: %v", err)
	}
	gameengine.DrainStack(gs)
	if p := entered(gs, steel); p == nil || p.Card.DisplayName() != "Mind Stone" {
		t.Errorf("Sculpting Steel did not enter as a copy of Mind Stone (%v)", p)
	}

	// Vesuva: copies the Forest and enters tapped.
	gs = newGS()
	perm(gs, 0, card("Forest", 0, "basic", "land", "forest"))
	vesuva := perm(gs, 0, card("Vesuva", 0, "land"))
	gameengine.InvokeETBHook(gs, vesuva)
	if vesuva.Card.DisplayName() != "Forest" || !vesuva.Tapped {
		t.Errorf("Vesuva: entered as %q tapped=%v, want a tapped Forest", vesuva.Card.DisplayName(), vesuva.Tapped)
	}

	// Mirror Image, cast: copies my Hill Giant; with only an opponent's
	// Hill Giant it stays itself.
	for _, mine := range []bool{true, false} {
		gs = newGS()
		seat := 1
		if mine {
			seat = 0
		}
		g := card("Hill Giant", seat, "creature", "giant")
		g.BasePower, g.BaseToughness = 3, 3
		perm(gs, seat, g)
		mi := card("Mirror Image", 0, "creature", "shapeshifter")
		mi.ManaCostString, mi.CMC = "{2}{U}", 3
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, mi)
		gameengine.AddMana(gs, gs.Seats[0], "U", 3, "probe")
		if err := gameengine.CastSpell(gs, 0, mi, nil); err != nil {
			t.Fatalf("Mirror Image: %v", err)
		}
		gameengine.DrainStack(gs)
		p := entered(gs, mi)
		copied := p != nil && p.Card.DisplayName() == "Hill Giant"
		if copied != mine {
			t.Errorf("Mirror Image with the Hill Giant on seat %d: copied=%v, want %v", seat, copied, mine)
		}
	}
}

const cloneStaticRows = `{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vesuva", "oracle_text": "You may have this land enter tapped as a copy of any land on the battlefield.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Vesuva", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_may_copy", "args": ["any land on the battlefield"], "layer": null}, "raw": "you may have this land enter tapped as a copy of any land on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sculpting Steel", "oracle_text": "You may have this artifact enter as a copy of any artifact on the battlefield.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sculpting Steel", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_may_copy", "args": ["any artifact on the battlefield"], "layer": null}, "raw": "you may have this artifact enter as a copy of any artifact on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mirror Image", "oracle_text": "You may have this creature enter as a copy of a creature you control.", "type_line": "Creature — Shapeshifter", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mirror Image", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_may_copy", "args": ["a creature you control"], "layer": null}, "raw": "you may have this creature enter as a copy of a creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forest", "oracle_text": "({T}: Add {G}.)", "type_line": "Basic Land — Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forest", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mind Stone", "oracle_text": "{T}: Add {C}.\n{1}, {T}, Sacrifice this artifact: Draw a card.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mind Stone", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}, sacrifice this artifact: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
