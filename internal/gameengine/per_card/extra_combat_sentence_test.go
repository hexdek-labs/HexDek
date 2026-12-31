package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "After this main phase, there is an additional combat phase followed by
// an additional main phase." exported as an arg-less static that neither
// the spell-body nor the ability-continuation reader took; Aggravated
// Assault's handler refused to run once its cost was paid. Runs with the
// registry loaded; rows are verbatim; four seats.
const extraCombatRows = `{"name": "Aggravated Assault", "oracle_text": "{3}{R}{R}: Untap all creatures you control. After this main phase, there is an additional combat phase followed by an additional main phase. Activate only as a sorcery.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Aggravated Assault", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "sorcery", "raw": "{3}{r}{r}: untap all creatures you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "extra_combat_phase_static", "args": [], "layer": null}, "raw": "after this main phase, there is an additional combat phase followed by an additional main phase"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Relentless Assault", "oracle_text": "Untap all creatures that attacked this turn. After this main phase, there is an additional combat phase followed by an additional main phase.", "type_line": "Sorcery", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Relentless Assault", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap all creatures that attacked this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "extra_combat_phase_static", "args": [], "layer": null}, "raw": "after this main phase, there is an additional combat phase followed by an additional main phase"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func extraCombatGame(t *testing.T) (*gameengine.GameState, func(string) *gameengine.Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(extraCombatRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(506)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 3, 5, "main", "postcombat_main"
	return gs, func(n string) *gameengine.Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &gameengine.Card{Name: n, Owner: 3, AST: a}
	}
}

func TestExtraCombat_AggravatedAssault(t *testing.T) {
	gs, get := extraCombatGame(t)
	aa := &gameengine.Permanent{Card: get("Aggravated Assault"), Controller: 3, Owner: 3, Flags: map[string]int{}, Counters: map[string]int{}}
	aa.Card.Types = []string{"enchantment"}
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, aa)
	wurm := &gameengine.Permanent{Card: &gameengine.Card{Name: "Craw Wurm", Owner: 3, Types: []string{"creature"}}, Controller: 3, Owner: 3,
		Tapped: true, Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, wurm)
	gameengine.AddMana(gs, gs.Seats[3], "R", 5, "probe")
	if err := gameengine.ActivateAbility(gs, 3, aa, 0, nil); err != nil {
		t.Fatalf("activate Aggravated Assault: %v", err)
	}
	gameengine.DrainStack(gs)
	if wurm.Tapped {
		t.Fatal("Aggravated Assault untaps the creatures")
	}
	if len(gs.PendingExtraCombats) != 1 {
		t.Fatalf("an additional combat phase follows, pending=%d", len(gs.PendingExtraCombats))
	}
}

// Sibling (not on the benchmark): Relentless Assault, the sorcery.
func TestExtraCombat_RelentlessAssault(t *testing.T) {
	gs, get := extraCombatGame(t)
	ra := get("Relentless Assault")
	ra.Types = []string{"sorcery"}
	gameengine.PushStackItem(gs, &gameengine.StackItem{Kind: "spell", Card: ra, Controller: 3, Effect: gameengine.CollectSpellEffectOf(ra)})
	gameengine.ResolveStackTop(gs)
	if len(gs.PendingExtraCombats) != 1 {
		t.Fatalf("Relentless Assault gives an additional combat phase, pending=%d", len(gs.PendingExtraCombats))
	}
}
