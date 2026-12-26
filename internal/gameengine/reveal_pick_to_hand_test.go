package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1004 #646 (Grisly Salvage) / g1006 #1614 (Vessel of
// Nascency): "Reveal the top N cards of your library. You may put a
// <type> card from among them into your hand. Put the rest into your
// graveyard." gave no card and milled ONE (reveal_pick_to_hand.go). Rows
// are verbatim prod entries.
const revealPickRows = `
{"name": "Grisly Salvage", "oracle_text": "Reveal the top five cards of your library. You may put a creature or land card from among them into your hand. Put the rest into your graveyard.", "type_line": "Instant", "mana_cost": "{B}{G}", "cmc": 2.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Grisly Salvage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 5, "actor": "controller"}], "layer": null}, "raw": "reveal the top five cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may put a creature or land card from among them into your hand"], "layer": null}], "layer": null}, "raw": "you may put a creature or land card from among them into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Mill", "kind": "mill", "count": "rest", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put the rest into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vessel of Nascency", "oracle_text": "{1}{G}, Sacrifice this enchantment: Reveal the top four cards of your library. You may put an artifact, creature, enchantment, land, or planeswalker card from among them into your hand. Put the rest into your graveyard.", "type_line": "Enchantment", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Vessel of Nascency", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 4, "actor": "controller"}, "timing_restriction": null, "raw": "{1}{g}, sacrifice this enchantment: reveal the top four cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may put an artifact, creature, enchantment, land, or planeswalker card from among them into your hand"], "layer": null}], "layer": null}, "raw": "you may put an artifact, creature, enchantment, land, or planeswalker card from among them into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Mill", "kind": "mill", "count": "rest", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put the rest into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func revealPickAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(revealPickRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return ast
}

// stackLibrary puts the named cards on top of seat's library, in order,
// over ten fillers.
func stackLibrary(gs *GameState, seat int, cards ...*Card) {
	lib := append([]*Card(nil), cards...)
	for i := 0; i < 10; i++ {
		lib = append(lib, &Card{Name: "Filler", Owner: seat, Types: []string{"sorcery"}})
	}
	gs.Seats[seat].Library = lib
}

func TestRevealPick_GrislySalvage(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 26, 0, "main", "precombat_main"
	stackLibrary(gs, 0,
		&Card{Name: "Bojuka Bog", Owner: 0, Types: []string{"land"}},
		&Card{Name: "Opt", Owner: 0, Types: []string{"instant"}},
		&Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}},
		&Card{Name: "Duress", Owner: 0, Types: []string{"sorcery"}},
		&Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}},
	)
	salvage := &Card{Name: "Grisly Salvage", Owner: 0, Types: []string{"instant"}, AST: revealPickAST(t, "Grisly Salvage"),
		ManaCostString: "{B}{G}", CMC: 2, Colors: []string{"B", "G"}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, salvage)
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	if err := CastSpell(gs, 0, salvage, nil); err != nil {
		t.Fatal(err)
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Grizzly Bears" {
		t.Fatalf("hand %v, want just Grizzly Bears", gs.Seats[0].Hand)
	}
	// The four other revealed cards and Grisly Salvage itself.
	if n := len(gs.Seats[0].Graveyard); n != 5 {
		t.Fatalf("graveyard %d cards, want 5 (four revealed + the spell)", n)
	}
	if n := len(gs.Seats[0].Library); n != 10 {
		t.Fatalf("library %d cards, want 10 (five revealed cards left it)", n)
	}
}

func TestRevealPick_VesselOfNascency(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 42, 0, "main", "precombat_main"
	ast := revealPickAST(t, "Vessel of Nascency")
	vessel := addBattlefield(gs, 0, "Vessel of Nascency", 0, 0, "enchantment")
	vessel.Card.AST = ast
	stackLibrary(gs, 0,
		&Card{Name: "Opt", Owner: 0, Types: []string{"instant"}},
		&Card{Name: "Urza's Saga", Owner: 0, Types: []string{"enchantment", "land", "urza's", "saga"}},
		&Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}},
		&Card{Name: "Duress", Owner: 0, Types: []string{"sorcery"}},
	)
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := ActivateAbility(gs, 0, vessel, idx, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Sol Ring" {
		t.Fatalf("hand %v, want just Sol Ring (a nonland pick first)", gs.Seats[0].Hand)
	}
	if n := len(gs.Seats[0].Library); n != 10 {
		t.Fatalf("library %d cards, want 10 (four revealed cards left it)", n)
	}
}
