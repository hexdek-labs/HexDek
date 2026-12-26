package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g803 #688-692: S2 controlled no creature (Ulrich was still on
// the stack) and Rhonas's Monument's "whenever you cast a creature spell,
// target creature you control gets +2/+2 and gains trample" went on the
// stack with target_count=0 and resolved. With no legal target it is
// removed (CR 603.3d). Row is the verbatim prod entry.
const rhonasMonumentNoTargetRow = `{"name": "Rhonas's Monument", "oracle_text": "Green creature spells you cast cost {1} less to cast.\nWhenever you cast a creature spell, target creature you control gets +2/+2 and gains trample until end of turn.", "type_line": "Legendary Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Rhonas's Monument", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["green creature", "{1}"], "layer": null}, "raw": "green creature spells you cast cost {1} less to cast"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a creature spell, target creature you control gets +2/+2 and gains trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func rhonasTriggerPushes(gs *GameState) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "stack_push" && e.Source == "Rhonas's Monument" {
			n++
		}
	}
	return n
}

func TestRhonasMonument_NoCreatureNoTrigger(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(rhonasMonumentNoTargetRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Rhonas's Monument")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 2, "main", "precombat_main"
	mon := addBattlefield(gs, 2, "Rhonas's Monument", 0, 0, "legendary", "artifact")
	mon.Card.AST = ast
	addBattlefield(gs, 3, "Opposing Bear", 2, 2, "creature")

	cast := func(name string) {
		c := &Card{Name: name, Owner: 2, Types: []string{"creature"}, Colors: []string{"G"}, BasePower: 2, BaseToughness: 2}
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, c)
		gs.Seats[2].ManaPool = 10
		if err := CastSpell(gs, 2, c, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
	}
	cast("Elvish Visionary")
	if n := rhonasTriggerPushes(gs); n != 0 {
		t.Fatalf("Rhonas's Monument's trigger went on the stack %d times with no creature to target", n)
	}
	// Now a creature is on the battlefield: the next cast triggers.
	cast("Llanowar Elves")
	if n := rhonasTriggerPushes(gs); n != 1 {
		t.Fatalf("Rhonas's Monument triggered %d times with a creature to target, want 1", n)
	}
}
