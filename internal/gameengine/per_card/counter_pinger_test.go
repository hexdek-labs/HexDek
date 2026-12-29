package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Walking Ballista's abilities are its parsed text, the same shape as
// Triskelion's (which has no handler): "remove a +1/+1 counter from this
// creature: it deals 1 damage to any target" removes one counter (the cost)
// and hits the announced target. Its handler read target keys nobody sets,
// removed a second counter on top of the cost, and pinged nothing; the
// parsed damage then hit whatever the engine picked. Production
// ActivateAbility with the registered handlers, four seats, real rows.
const ballistaRows = `{"name": "Walking Ballista", "oracle_text": "This creature enters with X +1/+1 counters on it.\n{4}: Put a +1/+1 counter on this creature.\nRemove a +1/+1 counter from this creature: It deals 1 damage to any target.", "type_line": "Artifact Creature — Construct", "mana_cost": "{X}{X}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Walking Ballista", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{4}: put a +1/+1 counter on this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "remove a +1/+1 counter from this creature: it deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Triskelion", "oracle_text": "This creature enters with three +1/+1 counters on it.\nRemove a +1/+1 counter from this creature: It deals 1 damage to any target.", "type_line": "Artifact Creature — Construct", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Triskelion", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [3, "+1/+1"], "layer": null}, "raw": "this creature enters with three +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "remove a +1/+1 counter from this creature: it deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCounterPinger_RemovesOneCounterHitsTheTarget(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(ballistaRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Triskelion", "Walking Ballista"} {
		t.Run(name, func(t *testing.T) {
			ast, ok := corpus.Get(name)
			if !ok {
				t.Fatalf("no row for %s", name)
			}
			gs := gameengine.NewGameState(4, rand.New(rand.NewSource(21)), nil)
			gs.Cards = corpus
			gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 8, "main", "precombat_main"
			for s := 0; s < 4; s++ {
				gs.Seats[s].Life = 40
			}
			src := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: []string{"artifact", "creature", "construct"}},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"+1/+1": 3}, Flags: map[string]int{}}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
			ping := -1
			for i, ab := range ast.Abilities {
				if a, ok := ab.(*gameast.Activated); ok && strings.HasPrefix(a.Raw, "remove a +1/+1 counter") {
					ping = i
				}
			}
			if ping < 0 {
				t.Fatalf("%s: no remove-a-counter ability", name)
			}
			for i := 1; i <= 2; i++ {
				err := gameengine.ActivateAbility(gs, 0, src, ping, []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 2}})
				if err != nil {
					t.Fatalf("%s activation %d: %v", name, i, err)
				}
				gameengine.DrainStack(gs)
				gameengine.StateBasedActions(gs)
				if got := src.Counters["+1/+1"]; got != 3-i {
					t.Errorf("%s after %d activations: %d counters, want %d", name, i, got, 3-i)
				}
				if got := gs.Seats[2].Life; got != 40-i {
					t.Errorf("%s after %d activations: seat 2 at %d life, want %d", name, i, got, 40-i)
				}
				for _, s := range []int{1, 3} {
					if gs.Seats[s].Life != 40 {
						t.Errorf("%s pinged seat %d, which was not the target", name, s)
					}
				}
			}
			// The last counter: a 0/0 with no counters dies (CR 704.5f).
			if err := gameengine.ActivateAbility(gs, 0, src, ping, []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 2}}); err != nil {
				t.Fatalf("%s third activation: %v", name, err)
			}
			gameengine.DrainStack(gs)
			gameengine.StateBasedActions(gs)
			if gs.Seats[2].Life != 37 {
				t.Errorf("%s after three activations: seat 2 at %d life, want 37", name, gs.Seats[2].Life)
			}
			for _, p := range gs.Seats[0].Battlefield {
				if p == src {
					t.Errorf("%s with no counters left is still on the battlefield as a %d/%d", name, gs.PowerOf(p), gs.ToughnessOf(p))
				}
			}
		})
	}
}
