package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r18 g1706 #584/#593: Haliya, wearing Sword of Hours with three
// +1/+1 counters, dealt 6 combat damage; the d12 rolled 9, so "If the
// result is greater than the damage dealt or the result is 12, double the
// number of +1/+1 counters on that creature" should have made it six. The
// gated sentence is its own Static and never resolved. Verbatim prod row,
// 4 seats; seeds sweep both a passing and a failing roll.
func TestSwordOfHoursRollGate(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(rollResultGateRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sword of Hours")
	trig := ast.Abilities[1].(*gameast.Triggered)
	const dealt = 6
	sawPass, sawFail := false, false
	for seed := int64(1); seed <= 40 && !(sawPass && sawFail); seed++ {
		gs := NewGameState(4, rand.New(rand.NewSource(seed)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 25, "combat", "combat_damage"
		haliya := &Permanent{Card: &Card{Name: "Haliya", Owner: 2, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3},
			Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"+1/+1": 3}, Flags: map[string]int{}}
		sword := &Permanent{Card: &Card{Name: "Sword of Hours", AST: ast, Owner: 2, Types: []string{"artifact", "equipment"}},
			Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		sword.AttachedTo = haliya
		gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, haliya, sword)
		withTriggerEventCtx(gs, 3, dealt, func() { PushTriggeredAbilityNode(gs, sword, trig) })
		DrainStack(gs)
		roll := 0
		for _, e := range gs.EventLog {
			if e.Kind == "roll_die" {
				roll = e.Amount
			}
		}
		if roll == 0 {
			t.Fatalf("seed %d: no d12 rolled", seed)
		}
		want := 3
		if roll > dealt || roll == 12 {
			want = 6
			sawPass = true
		} else {
			sawFail = true
		}
		if got := haliya.Counters["+1/+1"]; got != want {
			t.Errorf("seed %d: rolled %d after %d damage, counters %d, want %d", seed, roll, dealt, got, want)
		}
	}
	if !sawPass || !sawFail {
		t.Fatalf("seed sweep did not cover both outcomes (pass=%v fail=%v)", sawPass, sawFail)
	}
}

const rollResultGateRows = `{"name": "Sword of Hours", "oracle_text": "Whenever equipped creature attacks, put a +1/+1 counter on it.\nWhenever equipped creature deals combat damage, roll a d12. If the result is greater than the damage dealt or the result is 12, double the number of +1/+1 counters on that creature.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sword of Hours", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature attacks, put a +1/+1 counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "roll_die", "args": [12], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature deals combat damage, roll a d12"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["the result is greater than the damage dealt or the result is 12", "double the number of +1/+1 counters on that creature"], "layer": null}, "raw": "if the result is greater than the damage dealt or the result is 12, double the number of +1/+1 counters on that creature"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
