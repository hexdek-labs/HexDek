package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever this creature attacks and isn't blocked" (unblocked_attack_
// triggers.go, CR 508.3f / 509.3g): attack_unblocked was an alias of
// "attack", so the ability triggered as attackers were declared, blocked
// or not. Verbatim live rows, 4 seats, seat 0 attacks seat 3.
func unblockedGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(unblockedRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	for _, s := range gs.Seats {
		s.Life = 40
		for i := 0; i < 3; i++ {
			s.Hand = append(s.Hand, &Card{Name: "Card", Owner: s.Idx, Types: []string{"sorcery"}})
		}
	}
	return gs, c
}

func unblockedAttacker(t *testing.T, gs *GameState, c *astload.Corpus, name string, types ...string) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	atk := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, types...)
	return atk
}

func unblockedDeclare(gs *GameState, atk *Permanent) {
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	fireAttackTriggers(gs, 0, []*Permanent{atk})
	DrainStack(gs)
}

func TestUnblockedTrigger_AbyssalNightstalker(t *testing.T) {
	// Declared and left unblocked: the defender discards, in the declare
	// blockers step and not before.
	gs, c := unblockedGame(t)
	atk := unblockedAttacker(t, gs, c, "Abyssal Nightstalker", "creature")
	unblockedDeclare(gs, atk)
	if got := len(gs.Seats[3].Hand); got != 3 {
		t.Fatalf("defender discarded as attackers were declared: hand %d, want 3", got)
	}
	gs.Step = "declare_blockers"
	fireBlockTriggers(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: nil})
	DrainStack(gs)
	if got := len(gs.Seats[3].Hand); got != 2 {
		t.Fatalf("unblocked Nightstalker: defender hand %d, want 2", got)
	}

	// Blocked: no discard at all.
	gs, c = unblockedGame(t)
	atk = unblockedAttacker(t, gs, c, "Abyssal Nightstalker", "creature")
	wall := addBattlefieldWithAST(gs, 3, "Wall", 0, 4, &gameast.CardAST{Name: "Wall"}, "creature")
	unblockedDeclare(gs, atk)
	gs.Step = "declare_blockers"
	fireBlockTriggers(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: {wall}})
	DrainStack(gs)
	if got := len(gs.Seats[3].Hand); got != 3 {
		t.Fatalf("blocked Nightstalker made the defender discard: hand %d, want 3", got)
	}
}

func TestUnblockedTrigger_StinkdrinkerBanditRogue(t *testing.T) {
	// "Whenever a Rogue you control attacks and isn't blocked, it gets
	// +2/+1": another unblocked Rogue gets the pump; a blocked one doesn't.
	gs, c := unblockedGame(t)
	unblockedAttacker(t, gs, c, "Stinkdrinker Bandit", "creature", "goblin", "rogue")
	rogue := addBattlefieldWithAST(gs, 0, "Rogue", 2, 2, &gameast.CardAST{Name: "Rogue"}, "creature", "rogue")
	blocked := addBattlefieldWithAST(gs, 0, "Rogue Two", 2, 2, &gameast.CardAST{Name: "Rogue Two"}, "creature", "rogue")
	wall := addBattlefieldWithAST(gs, 3, "Wall", 0, 4, &gameast.CardAST{Name: "Wall"}, "creature")
	for _, a := range []*Permanent{rogue, blocked} {
		setPermFlag(a, flagAttacking, true)
		SetAttackerDefender(a, 3)
	}
	fireAttackTriggers(gs, 0, []*Permanent{rogue, blocked})
	DrainStack(gs)
	gs.Step = "declare_blockers"
	fireBlockTriggers(gs, []*Permanent{rogue, blocked}, map[*Permanent][]*Permanent{rogue: nil, blocked: {wall}})
	DrainStack(gs)
	if got := gs.PowerOf(rogue); got != 4 {
		t.Errorf("unblocked Rogue power %d, want 4", got)
	}
	if got := gs.PowerOf(blocked); got != 2 {
		t.Errorf("blocked Rogue power %d, want 2", got)
	}
}

const unblockedRows = `{"name": "Abyssal Nightstalker", "oracle_text": "Whenever this creature attacks and isn't blocked, defending player discards a card.", "type_line": "Creature — Nightstalker", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Abyssal Nightstalker", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["defending"]}, "chosen_by": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, defending player discards a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stinkdrinker Bandit", "oracle_text": "Prowl {1}{B} (You may cast this for its prowl cost if you dealt combat damage to a player this turn with a Goblin or Rogue.)\nWhenever a Rogue you control attacks and isn't blocked, it gets +2/+1 until end of turn.", "type_line": "Creature — Goblin Rogue", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Stinkdrinker Bandit", "abilities": [{"__ast_type__": "Keyword", "name": "prowl", "args": ["{1}{b}"], "raw": "prowl {1}{b}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a rogue you control attacks and isn't blocked, it gets +2/+1 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
