package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Exile two target artifacts, creatures, and/or lands you control, then
// return those cards to the battlefield under your control." (Ghostly
// Flicker) was residual text nothing ran. Rows are verbatim; four seats.
const flickerTargetsRows = `{"name": "Mulldrifter", "oracle_text": "Flying\nWhen this creature enters, draw two cards.\nEvoke {2}{U} (You may cast this spell for its evoke cost. If you do, it's sacrificed when it enters.)", "type_line": "Creature — Elemental", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mulldrifter", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, draw two cards"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["{2}{u}"], "raw": "evoke {2}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghostly Flicker", "oracle_text": "Exile two target artifacts, creatures, and/or lands you control, then return those cards to the battlefield under your control.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ghostly Flicker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["exile two target artifacts, creatures, and/or lands you control, then return those cards to the battlefield under your control"], "layer": null}], "layer": null}, "raw": "exile two target artifacts, creatures, and/or lands you control, then return those cards to the battlefield under your control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Displace", "oracle_text": "Exile up to two target creatures you control, then return those cards to the battlefield under their owner's control.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Displace", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 2, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile up to two target creatures you control, then return those cards to the battlefield under their owner's control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func flickerTargetsGame(t *testing.T) (*GameState, func(string) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(flickerTargetsRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(400)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Wastes", Owner: 1, Types: []string{"basic", "land"}})
	}
	return gs, func(n string) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: 1, AST: a}
	}
}

func mulldrifterOn(gs *GameState, get func(string) *Card) *Permanent {
	c := get("Mulldrifter")
	c.Types, c.BasePower, c.BaseToughness = []string{"creature", "elemental"}, 2, 2
	p := &Permanent{Card: c, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
	return p
}

func TestFlickerTargets_GhostlyFlicker(t *testing.T) {
	gs, get := flickerTargetsGame(t)
	forest := addBattlefield(gs, 1, "Forest", 0, 0, "basic", "land", "forest")
	forest.Tapped = true
	md := mulldrifterOn(gs, get)
	gf := get("Ghostly Flicker")
	gf.Types = []string{"instant"}
	PushStackItem(gs, &StackItem{Kind: "spell", Card: gf, Controller: 1, Effect: collectSpellEffect(gf),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: forest, Seat: 1}, {Kind: TargetKindPermanent, Permanent: md, Seat: 1}}})
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card.Name == "Forest" && (p == forest || p.Tapped) {
			t.Fatal("the Forest returns as a new, untapped object")
		}
	}
	if len(gs.Seats[1].Hand) != 2 {
		t.Fatalf("Mulldrifter re-enters and draws two, hand=%d", len(gs.Seats[1].Hand))
	}
}

// Sibling (not on the benchmark): Displace flickers creatures through the
// structured exile path; the same enter trigger fires.
func TestFlickerTargets_Displace(t *testing.T) {
	gs, get := flickerTargetsGame(t)
	md := mulldrifterOn(gs, get)
	d := get("Displace")
	d.Types = []string{"instant"}
	PushStackItem(gs, &StackItem{Kind: "spell", Card: d, Controller: 1, Effect: collectSpellEffect(d),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: md, Seat: 1}}})
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	if len(gs.Seats[1].Hand) != 2 {
		t.Fatalf("Displace: Mulldrifter re-enters and draws two, hand=%d", len(gs.Seats[1].Hand))
	}
}
