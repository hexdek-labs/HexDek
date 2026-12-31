package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "This spell costs {X} less to cast, where X is <count>" (cost_reduction_var)
// had no reader, so The Great Henge cost 9 with a 6-power creature out.
// The Henge's handler also implemented text the card doesn't have and is
// deleted: its mana ability's "You gain 2 life" sentence and its enter
// trigger now resolve from the card. Registry loaded; verbatim rows; four
// seats.
const costVarRows = `{"name": "The Great Henge", "oracle_text": "This spell costs {X} less to cast, where X is the greatest power among creatures you control.\n{T}: Add {G}{G}. You gain 2 life.\nWhenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card.", "type_line": "Legendary Artifact", "mana_cost": "{7}{G}{G}", "cmc": 9.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "The Great Henge", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduction_var", "args": ["x", "the greatest power among creatures you control"], "layer": null}, "raw": "this spell costs {x} less to cast, where x is the greatest power among creatures you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 2 life"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghalta, Primal Hunger", "oracle_text": "This spell costs {X} less to cast, where X is the total power of creatures you control.\nTrample (This creature can deal excess combat damage to the player or planeswalker it's attacking.)", "type_line": "Legendary Creature — Elder Dinosaur", "mana_cost": "{10}{G}{G}", "cmc": 12.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ghalta, Primal Hunger", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduction_var", "args": ["x", "the total power of creatures you control"], "layer": null}, "raw": "this spell costs {x} less to cast, where x is the total power of creatures you control"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Molten Monstrosity", "oracle_text": "This spell costs {X} less to cast, where X is the greatest power among creatures you control.\nTrample", "type_line": "Creature — Hellion", "mana_cost": "{7}{R}", "cmc": 8.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Molten Monstrosity", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduction_var", "args": ["x", "the greatest power among creatures you control"], "layer": null}, "raw": "this spell costs {x} less to cast, where x is the greatest power among creatures you control"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func costVarGame(t *testing.T) (*gameengine.GameState, func(string) *gameengine.Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(costVarRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(613)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 6, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
	}
	wurm := &gameengine.Card{Name: "Craw Wurm", Owner: 2, Types: []string{"creature", "wurm"}, BasePower: 6, BaseToughness: 4}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, &gameengine.Permanent{Card: wurm, Controller: 2, Owner: 2,
		Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}})
	return gs, func(n string) *gameengine.Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &gameengine.Card{Name: n, Owner: 2, AST: a}
	}
}

func TestCostVar_GreatHenge(t *testing.T) {
	gs, get := costVarGame(t)
	h := get("The Great Henge")
	h.Types, h.ManaCostString, h.CMC = []string{"legendary", "artifact"}, "{7}{G}{G}", 9
	if got := gameengine.CalculateTotalCost(gs, h, 2); got != 3 {
		t.Fatalf("a 6-power creature: The Great Henge costs 3, got %d", got)
	}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, h)
	gameengine.AddMana(gs, gs.Seats[2], "G", 3, "probe")
	if err := gameengine.CastSpell(gs, 2, h, nil); err != nil {
		t.Fatalf("cast The Great Henge: %v", err)
	}
	gameengine.DrainStack(gs)
	var henge *gameengine.Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card == h {
			henge = p
		}
	}
	if henge == nil || gs.Seats[2].Life != 40 {
		t.Fatalf("The Great Henge enters with no life gain of its own (life=%d)", gs.Seats[2].Life)
	}
	if err := gameengine.ActivateAbility(gs, 2, henge, 1, nil); err != nil {
		t.Fatalf("tap The Great Henge for mana: %v", err)
	}
	if gs.Seats[2].Life != 42 || gameengine.EnsureTypedPool(gs.Seats[2]).G != 2 {
		t.Fatalf("{T}: Add {G}{G}. You gain 2 life. life=%d G=%d", gs.Seats[2].Life, gameengine.EnsureTypedPool(gs.Seats[2]).G)
	}
}

// Siblings (not on the benchmark): Molten Monstrosity (greatest power) and
// Ghalta (total power).
func TestCostVar_MoltenMonstrosityAndGhalta(t *testing.T) {
	gs, get := costVarGame(t)
	m := get("Molten Monstrosity")
	m.Types, m.ManaCostString, m.CMC = []string{"creature"}, "{7}{R}", 8
	if got := gameengine.CalculateTotalCost(gs, m, 2); got != 2 {
		t.Fatalf("Molten Monstrosity with a 6-power creature costs 2, got %d", got)
	}
	g := get("Ghalta, Primal Hunger")
	g.Types, g.ManaCostString, g.CMC = []string{"legendary", "creature"}, "{10}{G}{G}", 12
	if got := gameengine.CalculateTotalCost(gs, g, 2); got != 6 {
		t.Fatalf("Ghalta with 6 total power costs 6, got %d", got)
	}
}
