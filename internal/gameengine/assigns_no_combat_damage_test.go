package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "If you do, this creature assigns no combat damage this turn"
// (assigns_no_combat_damage.go): no_combat_damage_this_turn was the Fog
// flag, so after Ophidian's draw no creature on any side dealt combat
// damage. Verbatim live rows, 4 seats, seat 0 attacks seat 3.
func noDmgGame(t *testing.T, name string) (*GameState, *Permanent, *gameast.Triggered) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(noDmgRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "declare_blockers"
	for _, s := range gs.Seats {
		s.Life = 40
		for i := 0; i < 5; i++ {
			s.Library = append(s.Library, &Card{Name: "Card", Owner: s.Idx, Types: []string{"sorcery"}})
		}
	}
	p := addBattlefieldWithAST(gs, 0, name, 3, 3, ast, "creature")
	setPermFlag(p, flagAttacking, true)
	SetAttackerDefender(p, 3)
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			return gs, p, tr
		}
	}
	t.Fatalf("%s has no trigger", name)
	return nil, nil, nil
}

func TestNoCombatDamage_OphidianOnlyItself(t *testing.T) {
	gs, oph, tr := noDmgGame(t, "Ophidian")
	bear := addBattlefieldWithAST(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"}, "creature")
	setPermFlag(bear, flagAttacking, true)
	SetAttackerDefender(bear, 3)
	hand := len(gs.Seats[0].Hand)
	PushTriggeredAbilityNode(gs, oph, tr)
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("Ophidian's trigger drew %d cards, want 1", len(gs.Seats[0].Hand)-hand)
	}
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{oph, bear}, map[*Permanent][]*Permanent{oph: nil, bear: nil}, false)
	if got := gs.Seats[3].Life; got != 38 {
		t.Fatalf("defender at %d life, want 38 (the Bear's 2; Ophidian assigns none)", got)
	}
}

func TestNoCombatDamage_KeeperOfTresserhorn(t *testing.T) {
	// "It assigns no combat damage this turn and defending player loses 2
	// life" (a damage_effect node holding the sentence as text): the
	// defender loses 2 and takes no combat damage from the Keeper. It
	// used to deal 1 damage to a default target and nothing else.
	gs, keeper, tr := noDmgGame(t, "Keeper of Tresserhorn")
	PushTriggeredAbilityNode(gs, keeper, tr)
	DrainStack(gs)
	if got := gs.Seats[3].Life; got != 38 {
		t.Fatalf("defender at %d life after the trigger, want 38", got)
	}
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{keeper}, map[*Permanent][]*Permanent{keeper: nil}, false)
	if got := gs.Seats[3].Life; got != 38 {
		t.Errorf("Keeper still dealt combat damage: defender at %d", got)
	}
	// The mark goes at cleanup.
	ScanExpiredDurations(gs, "ending", "cleanup")
	if assignsNoCombatDamage(keeper) {
		t.Errorf("the no-combat-damage mark outlived the turn")
	}
}

const noDmgRows = `{"name": "Keeper of Tresserhorn", "oracle_text": "Whenever this creature attacks and isn't blocked, it assigns no combat damage this turn and defending player loses 2 life.", "type_line": "Creature — Avatar", "mana_cost": "{5}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Keeper of Tresserhorn", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "damage_effect", "args": ["it assigns no combat damage this turn and defending player loses 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, it assigns no combat damage this turn and defending player loses 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Floral Spuzzem", "oracle_text": "Whenever this creature attacks and isn't blocked, you may destroy target artifact defending player controls. If you do, this creature assigns no combat damage this turn.", "type_line": "Creature — Elemental", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Floral Spuzzem", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["destroy target artifact defending player controls"]}, "body": {"__ast_type__": "Modification", "kind": "no_combat_damage_this_turn", "args": [], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, you may destroy target artifact defending player controls. if you do, this creature assigns no combat damage this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ophidian", "oracle_text": "Whenever this creature attacks and isn't blocked, you may draw a card. If you do, this creature assigns no combat damage this turn.", "type_line": "Creature — Snake", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ophidian", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["draw a card"]}, "body": {"__ast_type__": "Modification", "kind": "no_combat_damage_this_turn", "args": [], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks and isn't blocked, you may draw a card. if you do, this creature assigns no combat damage this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// "<player> loses / gains N life" left as text (residual_player_life.go):
// Fall to Earth's "each player gains 3 life", Aria of Flame's "each
// opponent gains 10 life". 4 seats, the source on seat 0.
func TestResidualPlayerLife(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1)), nil)
	for _, s := range gs.Seats {
		s.Life = 40
	}
	src := addBattlefieldWithAST(gs, 0, "Source", 1, 1, &gameast.CardAST{Name: "Source"}, "enchantment")
	if !resolveResidualByText(gs, src, "each player gains 3 life") {
		t.Fatalf("'each player gains 3 life' not claimed")
	}
	for i, s := range gs.Seats {
		if s.Life != 43 {
			t.Errorf("seat %d at %d after 'each player gains 3 life', want 43", i, s.Life)
		}
	}
	resolveResidualByText(gs, src, "each opponent gains 10 life")
	if gs.Seats[0].Life != 43 || gs.Seats[1].Life != 53 || gs.Seats[3].Life != 53 {
		t.Errorf("'each opponent gains 10 life': lives %d %d %d %d, want 43 53 53 53",
			gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life, gs.Seats[3].Life)
	}
}
