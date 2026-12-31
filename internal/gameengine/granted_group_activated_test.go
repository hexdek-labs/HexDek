package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "All Slivers have '<activated ability>'" (granted_group_activated.go):
// the group_quoted_ability_grant static was read by nothing, so no Sliver
// had the granted ability. Verbatim live rows, 4 seats.
func groupGrantGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(groupGrantRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "precombat_main", "main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	return gs, c
}

func groupGrantActivated(p *Permanent) int {
	for i, ab := range p.Card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return i
		}
	}
	return -1
}

func TestGroupGrant_AcidicSliver(t *testing.T) {
	gs, c := groupGrantGame(t)
	acidicAST, _ := c.Get("Acidic Sliver")
	addBattlefieldWithAST(gs, 0, "Acidic Sliver", 2, 2, acidicAST, "creature", "sliver")
	other := addBattlefieldWithAST(gs, 0, "Muscle Sliver", 1, 1, &gameast.CardAST{Name: "Muscle Sliver"}, "creature", "sliver")
	theirs := addBattlefieldWithAST(gs, 2, "Opposing Sliver", 1, 1, &gameast.CardAST{Name: "Opposing Sliver"}, "creature", "sliver")
	bear := addBattlefieldWithAST(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"}, "creature", "bear")
	RefreshBorrowedActivated(gs, 0)
	RefreshBorrowedActivated(gs, 2)
	if groupGrantActivated(bear) >= 0 {
		t.Fatalf("a non-Sliver got the Sliver ability")
	}
	if groupGrantActivated(theirs) < 0 {
		t.Errorf("an opponent's Sliver lacks the ability (All Slivers)")
	}
	idx := groupGrantActivated(other)
	if idx < 0 {
		t.Fatalf("Muscle Sliver has no activated ability under Acidic Sliver")
	}
	gs.Seats[0].ManaPool = 2
	if err := ActivateAbility(gs, 0, other, idx, []Target{{Kind: TargetKindSeat, Seat: 3}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p == other {
			t.Errorf("Muscle Sliver was not sacrificed for the cost")
		}
	}
	lost := 0
	for i := 1; i < 4; i++ {
		lost += 40 - gs.Seats[i].Life
	}
	if lost != 2 {
		t.Errorf("the granted ability dealt %d damage to opponents, want 2", lost)
	}
}

func TestGroupGrant_SpectralSliverLeaves(t *testing.T) {
	// Spectral Sliver: "{2}: This creature gets +1/+1 until end of turn."
	// The ability is there while the granter is, and gone after it leaves.
	gs, c := groupGrantGame(t)
	specAST, _ := c.Get("Spectral Sliver")
	spec := addBattlefieldWithAST(gs, 0, "Spectral Sliver", 2, 2, specAST, "creature", "sliver")
	other := addBattlefieldWithAST(gs, 0, "Muscle Sliver", 1, 1, &gameast.CardAST{Name: "Muscle Sliver"}, "creature", "sliver")
	RefreshBorrowedActivated(gs, 0)
	idx := groupGrantActivated(other)
	if idx < 0 {
		t.Fatalf("Muscle Sliver has no pump ability under Spectral Sliver")
	}
	gs.Seats[0].ManaPool = 2
	if err := ActivateAbility(gs, 0, other, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if got := gs.PowerOf(other); got != 2 {
		t.Errorf("Muscle Sliver power %d after the pump, want 2", got)
	}
	DestroyPermanent(gs, spec, nil)
	RefreshBorrowedActivated(gs, 0)
	if groupGrantActivated(other) >= 0 {
		t.Errorf("the granted ability outlived Spectral Sliver")
	}
}

const groupGrantRows = `{"name": "Acidic Sliver", "oracle_text": "All Slivers have \"{2}, Sacrifice this permanent: This permanent deals 2 damage to any target.\"", "type_line": "Creature — Sliver", "mana_cost": "{B}{R}", "cmc": 2.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Acidic Sliver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "group_quoted_ability_grant", "args": ["{2}, sacrifice this permanent: this permanent deals 2 damage to any target", {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{2}, sacrifice this permanent: this permanent deals 2 damage to any target"}, {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["tribe:sliver"]}], "layer": null}, "raw": "all slivers have \"{2}, sacrifice this permanent: this permanent deals 2 damage to any target.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spectral Sliver", "oracle_text": "All Sliver creatures have \"{2}: This creature gets +1/+1 until end of turn.\"", "type_line": "Creature — Sliver Spirit", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Spectral Sliver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "group_quoted_ability_grant", "args": ["{2}: this creature gets +1/+1 until end of turn", {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{2}: this creature gets +1/+1 until end of turn"}, {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["tribe:sliver"]}], "layer": null}, "raw": "all sliver creatures have \"{2}: this creature gets +1/+1 until end of turn.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
