package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Modular (CR 702.43a) was never applied: ApplyModularETB/ApplyModularDeath
// had no caller, so Arcbound Ravager (0/0, Modular 1) entered with no
// counter and died at once (tape r3 g205 #713-#716). The row is the
// verbatim prod ast_dataset.jsonl entry.
const modularRows = `{"name": "Arcbound Ravager", "oracle_text": "Sacrifice an artifact: Put a +1/+1 counter on this creature.\nModular 1 (This creature enters with a +1/+1 counter on it. When it dies, you may put its +1/+1 counters on target artifact creature.)", "type_line": "Artifact Creature — Beast", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Arcbound Ravager", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "sacrifice an artifact: put a +1/+1 counter on this creature"}, {"__ast_type__": "Keyword", "name": "modular", "args": [1], "raw": "modular 1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func castArcboundRavager(t *testing.T, gs *GameState) *Permanent {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(modularRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Arcbound Ravager")
	card := &Card{Name: "Arcbound Ravager", Owner: 0, Types: []string{"artifact", "creature", "beast"},
		ManaCostString: "{2}", CMC: 2, BasePower: 0, BaseToughness: 0, AST: ast}
	sbCast(t, gs, card, 2)
	StateBasedActions(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			return p
		}
	}
	return nil
}

func TestModular_ArcboundRavagerEntersWithACounter(t *testing.T) {
	gs := sbGame(t)
	rav := castArcboundRavager(t, gs)
	if rav == nil {
		t.Fatal("Arcbound Ravager died on entry; Modular 1 means it enters with a +1/+1 counter")
	}
	if n := rav.Counters["+1/+1"]; n != 1 {
		t.Errorf("Arcbound Ravager has %d +1/+1 counters, want 1", n)
	}
}

func TestModular_CountersMoveToAnArtifactCreatureOnDeath(t *testing.T) {
	gs := sbGame(t)
	worker := addBattlefield(gs, 0, "Ornithopter", 0, 2, "artifact", "creature", "thopter")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	rav := castArcboundRavager(t, gs)
	if rav == nil {
		t.Fatal("Arcbound Ravager died on entry")
	}
	rav.Counters["+1/+1"] = 3
	DestroyPermanent(gs, rav, nil)
	DrainStack(gs)
	if n := worker.Counters["+1/+1"]; n != 3 {
		t.Errorf("Ornithopter got %d +1/+1 counters from modular, want 3", n)
	}
	if n := bear.Counters["+1/+1"]; n != 0 {
		t.Errorf("a non-artifact creature got %d modular counters", n)
	}
}
