package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Malakir Rebirth (a modal DFC, "Instant // Land") resolved as its land
// back face because the permanent check read both faces' types; its
// "Until end of turn, that creature gains 'When this creature dies, return
// it to the battlefield tapped under its owner's control.'" was residual
// text nothing ran. Rows are verbatim; four seats.
const mdfcRows = `{"name": "Solemn Simulacrum", "oracle_text": "When this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.\nWhen this creature dies, you may draw a card.", "type_line": "Artifact Creature — Golem", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Solemn Simulacrum", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield_tapped", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, you may draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Murder", "oracle_text": "Destroy target creature.", "type_line": "Instant", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Murder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Malakir Rebirth // Malakir Mire", "oracle_text": "Choose target creature. You lose 2 life. Until end of turn, that creature gains \"When this creature dies, return it to the battlefield tapped under its owner's control.\"\nThis land enters tapped.\n{T}: Add {B}.", "type_line": "Instant // Land", "mana_cost": "", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Malakir Rebirth // Malakir Mire", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "orphan_choice", "args": ["choose target creature"], "layer": null}, "raw": "choose target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you lose 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, that creature gains \"when this creature dies, return it to the battlefield tapped under its owner's control.\""], "layer": null}], "layer": null}, "raw": "until end of turn, that creature gains \"when this creature dies, return it to the battlefield tapped under its owner's control.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Supernatural Stamina", "oracle_text": "Until end of turn, target creature gets +2/+0 and gains \"When this creature dies, return it to the battlefield tapped under its owner's control.\"", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Supernatural Stamina", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, target creature gets +2/+0 and gains \"when this creature dies, return it to the battlefield tapped under its owner's control.\""], "layer": null}], "layer": null}, "raw": "until end of turn, target creature gets +2/+0 and gains \"when this creature dies, return it to the battlefield tapped under its owner's control.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func mdfcGame(t *testing.T) (*GameState, func(string) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(mdfcRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(712)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}},
			&Card{Name: "Forest", Owner: i, Types: []string{"basic", "land", "forest"}})
	}
	return gs, func(n string) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: 1, AST: a}
	}
}

func castNow(t *testing.T, gs *GameState, c *Card, targets []Target) {
	t.Helper()
	PushStackItem(gs, &StackItem{Kind: "spell", Card: c, Controller: 1, Effect: collectSpellEffect(c), Targets: targets})
	DrainStack(gs)
}

func TestMDFCSpell_MalakirRebirthReturnsTheCreature(t *testing.T) {
	gs, get := mdfcGame(t)
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	mr := get("Malakir Rebirth // Malakir Mire")
	mr.Types, mr.FaceLayout = []string{"instant", "//", "land"}, "modal_dfc"
	mr.Faces = []CardFace{{Name: "Malakir Rebirth", Types: []string{"instant"}, ManaCost: "{B}"}, {Name: "Malakir Mire", Types: []string{"land"}}}
	if isPermanentSpell(mr) {
		t.Fatal("cast front up, Malakir Rebirth is an instant, not a land")
	}
	castNow(t, gs, mr, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 1}})
	if gs.Seats[1].Life != 38 {
		t.Fatalf("you lose 2 life, life=%d", gs.Seats[1].Life)
	}
	for _, p := range gs.Seats[1].Battlefield {
		if strings.Contains(p.Card.Name, "Malakir") {
			t.Fatal("the land back face must not enter")
		}
	}
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	back := false
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == bear.Card && p.Tapped {
			back = true
		}
	}
	if !back {
		t.Fatal("the Bears die and return to the battlefield tapped")
	}
}

// Sibling (not on the benchmark): Supernatural Stamina, "target creature
// gets +2/+0 and gains ...".
func TestMDFCSpell_SupernaturalStamina(t *testing.T) {
	gs, get := mdfcGame(t)
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	ss := get("Supernatural Stamina")
	ss.Types = []string{"instant"}
	castNow(t, gs, ss, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 1}})
	if gs.PowerOf(bear) != 4 {
		t.Fatalf("+2/+0 until end of turn, power=%d", gs.PowerOf(bear))
	}
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	back := false
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == bear.Card && p.Tapped {
			back = true
		}
	}
	if !back {
		t.Fatal("Supernatural Stamina: the creature returns tapped")
	}
}
