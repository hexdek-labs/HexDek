package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "When this creature dies, if <it had ...>, return it to the battlefield
// ... with <N | one fewer> <kind> counters on it." The conditional's
// "return it" was read as a bounce of an arbitrary permanent, the "it had"
// conditions were not understood, and the counter count was fixed at one.
// Nine-Lives Familiar's row is from a candidate export (its per-card
// placeholder removed); Unstoppable Slasher's is live. 4 seats.
const returnCounterRows = `
{"name": "Nine-Lives Familiar", "oracle_text": "This creature enters with eight revival counters on it if you cast it.\nWhen this creature dies, if it had a revival counter on it, return it to the battlefield with one fewer revival counter on it at the beginning of the next end step.", "type_line": "Creature — Cat", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nine-Lives Familiar", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_if", "args": ["you cast it"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [8, "revival"], "layer": null}, "raw": "this creature enters with eight revival counters on it if you cast it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if it had a revival counter on it, return it to the battlefield with one fewer revival counter on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, if it had a revival counter on it, return it to the battlefield with one fewer revival counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unstoppable Slasher", "oracle_text": "Deathtouch\nWhenever this creature deals combat damage to a player, they lose half their life, rounded up.\nWhen this creature dies, if it had no counters on it, return it to the battlefield tapped under its owner's control with two stun counters on it.", "type_line": "Creature — Zombie Assassin", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Unstoppable Slasher", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "half_rounded_up", "target": {"__ast_type__": "Filter", "base": "them", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, they lose half their life, rounded up"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if it had no counters on it, return it to the battlefield tapped under its owner's control with two stun counters on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, if it had no counters on it, return it to the battlefield tapped under its owner's control with two stun counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func returnCounterGame(t *testing.T, name string, pow, tough int) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(returnCounterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(163)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	land := addBattlefield(gs, 0, "Swamp", 0, 0, "land")
	return gs, addBattlefieldWithAST(gs, 0, name, pow, tough, ast, "creature"), land
}

func returnCounterKill(gs *GameState, p *Permanent) *Permanent {
	DestroyPermanent(gs, p, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	gs.Phase, gs.Step = "ending", "end"
	FireDelayedTriggers(gs, gs.Phase, gs.Step)
	DrainStack(gs)
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card == p.Card {
			return q
		}
	}
	return nil
}

func TestReturnWithCounters_NineLivesFamiliar(t *testing.T) {
	gs, cat, swamp := returnCounterGame(t, "Nine-Lives Familiar", 1, 1)
	cat.Counters["revival"] = 8
	back := returnCounterKill(gs, cat)
	if back == nil || back.Counters["revival"] != 7 {
		t.Fatalf("it comes back with one fewer revival counter (7), got %v", back)
	}
	if !permanentOnBattlefield(gs, swamp) {
		t.Fatal("no other permanent is returned to hand")
	}
	gs.Phase, gs.Step = "main", "precombat_main"
	back.Counters["revival"] = 0
	if returnCounterKill(gs, back) != nil {
		t.Fatal("with no revival counter it stays dead")
	}
}

// Sibling (not on the benchmark): Unstoppable Slasher with no counters
// returns tapped with two stun counters.
func TestReturnWithCounters_UnstoppableSlasher(t *testing.T) {
	gs, slasher, _ := returnCounterGame(t, "Unstoppable Slasher", 2, 3)
	back := returnCounterKill(gs, slasher)
	if back == nil || back.Counters["stun"] != 2 || !back.Tapped {
		t.Fatalf("it returns tapped with two stun counters, got %v", back)
	}
}
