package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g503/g505: Growing Rites of Itlimoc's "At the beginning of your
// end step, if you control four or more creatures, transform Growing Rites
// of Itlimoc" went on the stack every end step and resolved
// conditional_effect_false. The clause exports as a conditional_effect
// carrying "if X, Y", which the intervening-if probe (CR 603.4) did not
// read. Row as exported by scripts/export_ast_dataset.py.
const growingRitesRow = `{"name": "Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun", "oracle_text": "When Growing Rites of Itlimoc enters, look at the top four cards of your library. You may reveal a creature card from among them and put it into your hand. Put the rest on the bottom of your library in any order.\nAt the beginning of your end step, if you control four or more creatures, transform Growing Rites of Itlimoc.\n(Transforms from Growing Rites of Itlimoc.)\n{T}: Add {G}.\n{T}: Add {G} for each creature you control.", "type_line": "Legendary Enchantment // Legendary Land", "ast": {"__ast_type__": "CardAST", "name": "Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, look at the top four cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["creature"]}, "destination": "hand", "count": 1, "optional": true, "shuffle_after": false, "reveal": true, "rest": null}], "layer": null}, "raw": "you may reveal a creature card from among them and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "library_bottom", "args": [], "layer": null}, "raw": "put the rest on the bottom of your library in any order"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you control four or more creatures, transform ~"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if you control four or more creatures, transform ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{G}", "creature you control"], "layer": null}, "timing_restriction": null, "raw": "{t}: add {g} for each creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func growingRitesGame(t *testing.T, creatures int) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(growingRitesRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun")
	if !ok {
		t.Fatal("row not loaded")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(5)), nil)
	gs.EventPolicy = EventLogFull
	gs.Turn, gs.Active = 4, 0
	rites := addBattlefield(gs, 0, "Growing Rites of Itlimoc", 0, 0, "enchantment", "legendary")
	rites.Card.AST = ast
	for i := 0; i < creatures; i++ {
		addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	}
	return gs
}

func TestGrowingRites_NoEndStepTriggerBelowFourCreatures(t *testing.T) {
	gs := growingRitesGame(t, 2)
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Growing Rites of Itlimoc"); n != 0 {
		t.Fatalf("Growing Rites put %d end-step abilities on the stack with 2 creatures; intervening if false, want 0", n)
	}
}

func TestGrowingRites_EndStepTriggersWithFourCreatures(t *testing.T) {
	gs := growingRitesGame(t, 4)
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Growing Rites of Itlimoc"); n != 1 {
		t.Fatalf("Growing Rites put %d end-step abilities on the stack with 4 creatures, want 1", n)
	}
}
