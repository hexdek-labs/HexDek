package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r18 g1703 #24 / r19 g1803 #2000: Reclaim ("Put target card from
// your graveyard on top of your library") was cast with an empty
// graveyard, and with 22 cards there it resolved doing nothing. The export
// keeps only Bounce{target: self, to: top_of_library}, which also made
// Volrath's Stronghold and Academy Ruins put THEMSELVES on top of the
// library. Verbatim prod rows, 4 seats.
func TestGraveyardToLibraryTop(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(graveyardToLibraryTopRows))
	if err != nil {
		t.Fatal(err)
	}
	newGame := func() *GameState {
		gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 38, "main", "precombat_main"
		for s := range gs.Seats {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "lib", Owner: s})
		}
		return gs
	}
	gyCard := func(gs *GameState, seat int, name string, types ...string) *Card {
		c := &Card{Name: name, Owner: seat, Types: types}
		gs.Seats[seat].Graveyard = append(gs.Seats[seat].Graveyard, c)
		return c
	}
	onTop := func(gs *GameState, seat int, c *Card) bool {
		l := gs.Seats[seat].Library
		return len(l) > 0 && l[0] == c
	}

	for _, name := range []string{"Reclaim", "Salvage"} {
		ast, _ := corpus.Get(name)
		spell := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}}
		gs := newGame()
		gyCard(gs, 2, "Opponent's Bolt", "instant") // not "your graveyard"
		if requiredCastTargetsExist(gs, 0, spell, typedSpellBodyEffect(spell)) {
			t.Errorf("%s castable with nothing in its caster's graveyard", name)
		}
		want := gyCard(gs, 0, "Wrath of God", "sorcery")
		if !requiredCastTargetsExist(gs, 0, spell, typedSpellBodyEffect(spell)) {
			t.Errorf("%s not castable with a card in its caster's graveyard", name)
		}
		src := &Permanent{Card: spell, Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}}
		ResolveEffect(gs, src, typedSpellBodyEffect(spell))
		if !onTop(gs, 0, want) {
			t.Errorf("%s: Wrath of God is not on top of the library (top %v)", name, gs.Seats[0].Library[0].Name)
		}
	}

	// Volrath's Stronghold / Academy Ruins: the typed card goes on top and
	// the land stays on the battlefield.
	for _, tc := range []struct{ name, typ string }{
		{"Volrath's Stronghold", "creature"},
		{"Academy Ruins", "artifact"},
	} {
		ast, _ := corpus.Get(tc.name)
		gs := newGame()
		land := &Permanent{Card: &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"land"}},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, land)
		gyCard(gs, 0, "Wrong Type", "instant")
		want := gyCard(gs, 0, "Right Type", tc.typ)
		ResolveEffect(gs, land, ast.Abilities[1].(*gameast.Activated).Effect)
		if !onTop(gs, 0, want) {
			t.Errorf("%s: the %s card is not on top of the library (top %v)", tc.name, tc.typ, gs.Seats[0].Library[0].Name)
		}
		if !permanentOnBattlefield(gs, land) {
			t.Errorf("%s put itself into the library", tc.name)
		}
	}
}

const graveyardToLibraryTopRows = `{"name": "Volrath's Stronghold", "oracle_text": "{T}: Add {C}.\n{1}{B}, {T}: Put target creature card from your graveyard on top of your library.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Volrath's Stronghold", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}, "timing_restriction": null, "raw": "{1}{b}, {t}: put target creature card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reclaim", "oracle_text": "Put target card from your graveyard on top of your library.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Reclaim", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}], "layer": null}, "raw": "put target card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Academy Ruins", "oracle_text": "{T}: Add {C}.\n{1}{U}, {T}: Put target artifact card from your graveyard on top of your library.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Academy Ruins", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}, "timing_restriction": null, "raw": "{1}{u}, {t}: put target artifact card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Salvage", "oracle_text": "Put target card from your graveyard on top of your library.", "type_line": "Sorcery", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Salvage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}], "layer": null}, "raw": "put target card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
