package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "All Slivers have 'When this permanent enters, ...'" (granted triggered
// abilities, granted_group_activated.go refreshGrantedTriggers): the
// group grant's triggered ability was never on any Sliver. Verbatim live
// rows, 4 seats.
func grantedTrigGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	gs, _ := groupGrantGame(t)
	c, err := astload.LoadReader(strings.NewReader(grantedTrigRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range gs.Seats {
		for i := 0; i < 5; i++ {
			s.Library = append(s.Library, &Card{Name: "Card", Owner: s.Idx, Types: []string{"sorcery"}})
		}
	}
	return gs, c
}

// enterSliver puts a vanilla Sliver onto seat 0's battlefield the way a
// token or reanimated card enters.
func enterSliver(gs *GameState, name string) *Permanent {
	p := &Permanent{Card: &Card{Name: name, AST: &gameast.CardAST{Name: name}, Owner: 0, Types: []string{"creature", "sliver"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
	return p
}

func TestGrantedTrigger_HarmonicSliver(t *testing.T) {
	gs, c := grantedTrigGame(t)
	harm, _ := c.Get("Harmonic Sliver")
	addBattlefieldWithAST(gs, 0, "Harmonic Sliver", 1, 1, harm, "creature", "sliver")
	relic := addBattlefieldWithAST(gs, 2, "Relic", 0, 0, &gameast.CardAST{Name: "Relic"}, "artifact")
	enterSliver(gs, "Muscle Sliver")
	for _, p := range gs.Seats[2].Battlefield {
		if p == relic {
			t.Fatalf("a Sliver entered under Harmonic Sliver and the artifact survived")
		}
	}
}

func TestGrantedTrigger_DormantSliverDraws(t *testing.T) {
	gs, c := grantedTrigGame(t)
	dorm, _ := c.Get("Dormant Sliver")
	addBattlefieldWithAST(gs, 0, "Dormant Sliver", 2, 2, dorm, "creature", "sliver")
	hand := len(gs.Seats[0].Hand)
	enterSliver(gs, "Muscle Sliver")
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("a Sliver entered under Dormant Sliver: drew %d, want 1", got)
	}
	// A non-Sliver entering draws nothing.
	bear := &Permanent{Card: &Card{Name: "Bear", AST: &gameast.CardAST{Name: "Bear"}, Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
	hand = len(gs.Seats[0].Hand)
	FirePermanentETBTriggers(gs, bear)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 0 {
		t.Errorf("a Bear entering drew %d", got)
	}
}

const grantedTrigRows = `{"name": "Harmonic Sliver", "oracle_text": "All Slivers have \"When this permanent enters, destroy target artifact or enchantment.\"", "type_line": "Creature — Sliver", "mana_cost": "{1}{G}{W}", "cmc": 3.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Harmonic Sliver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "group_quoted_ability_grant", "args": ["when this permanent enters, destroy target artifact or enchantment", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this permanent enters, destroy target artifact or enchantment"}, {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["tribe:sliver"]}], "layer": null}, "raw": "all slivers have \"when this permanent enters, destroy target artifact or enchantment.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dormant Sliver", "oracle_text": "All Sliver creatures have defender.\nAll Slivers have \"When this permanent enters, draw a card.\"", "type_line": "Creature — Sliver", "mana_cost": "{2}{G}{U}", "cmc": 4.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Dormant Sliver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "global_typed_have", "args": ["all sliver", "defender"], "layer": null}, "raw": "all sliver creatures have defender"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "group_quoted_ability_grant", "args": ["when this permanent enters, draw a card", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this permanent enters, draw a card"}, {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["tribe:sliver"]}], "layer": null}, "raw": "all slivers have \"when this permanent enters, draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
