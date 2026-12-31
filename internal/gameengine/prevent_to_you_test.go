package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Prevent all damage that would be dealt to you." applied only after
// Glacial Chasm's enter handler set a seat flag, so a Chasm that arrived
// any other way prevented nothing. It is now read from the static itself.
// Rows are verbatim; four seats.
const preventAllToYouRows = `{"name": "Glacial Chasm", "oracle_text": "Cumulative upkeep—Pay 2 life. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nWhen this land enters, sacrifice a land.\nCreatures you control can't attack.\nPrevent all damage that would be dealt to you.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Glacial Chasm", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep-pay", "args": [2], "raw": "cumulative upkeep-pay 2 life"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, sacrifice a land"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures you control can't attack"], "layer": null}, "raw": "creatures you control can't attack"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": null, "duration": "until_end_of_turn"}], "layer": null}, "raw": "prevent all damage that would be dealt to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Solitary Confinement", "oracle_text": "At the beginning of your upkeep, sacrifice this enchantment unless you discard a card.\nSkip your draw step.\nYou have shroud. (You can't be the target of spells or abilities.)\nPrevent all damage that would be dealt to you.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Solitary Confinement", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "raw": "at the beginning of your upkeep, sacrifice this enchantment unless you discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "skip_phase", "args": ["draw"], "layer": null}, "raw": "skip your draw step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "player_keyword_grant", "args": ["shroud"], "layer": null}, "raw": "you have shroud"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": null, "duration": "until_end_of_turn"}], "layer": null}, "raw": "prevent all damage that would be dealt to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func preventToYouGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(preventAllToYouRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(615)), nil)
	p := addBattlefieldWithAST(gs, 2, name, 0, 0, a, "land")
	return gs, p
}

func TestPreventToYou_GlacialChasm(t *testing.T) {
	gs, _ := preventToYouGame(t, "Glacial Chasm")
	if got := PreventDamageToPlayer(gs, 2, 6, nil); got != 0 {
		t.Fatalf("Glacial Chasm prevents all damage to its controller, got %d through", got)
	}
	if got := PreventDamageToPlayer(gs, 1, 6, nil); got != 6 {
		t.Fatalf("an opponent is not protected, got %d", got)
	}
}

// Sibling (not on the benchmark): Solitary Confinement.
func TestPreventToYou_SolitaryConfinement(t *testing.T) {
	gs, p := preventToYouGame(t, "Solitary Confinement")
	p.Card.Types = []string{"enchantment"}
	if got := PreventDamageToPlayer(gs, 2, 4, nil); got != 0 {
		t.Fatalf("Solitary Confinement prevents all damage to its controller, got %d", got)
	}
}
