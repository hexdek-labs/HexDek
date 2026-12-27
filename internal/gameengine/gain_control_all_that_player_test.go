package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Hellkite Tyrant: "Whenever this creature deals combat damage to a player,
// gain control of all artifacts that player controls." The effect was an
// untyped_effect nothing resolved (lane 28, #1847). Seat 0 hits seat 3;
// seat 1 (the lowest-life, first-in-order opponent) also has an artifact.
// 4 seats; verbatim prod row.
func TestGainControlAllThatPlayer_HellkiteTyrantTakesTheDamagedPlayersArtifacts(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(gainControlAllThatPlayerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Hellkite Tyrant")
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "combat_damage"
	for seat := 1; seat < 4; seat++ {
		gs.Seats[seat].Life = 40
	}
	gs.Seats[1].Life = 20
	atk := addBattlefieldWithAST(gs, 0, "Hellkite Tyrant", 6, 5, ast, "creature", "dragon")
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	near := addBattlefield(gs, 1, "Sol Ring", 0, 0, "artifact")
	far1 := addBattlefield(gs, 3, "Mind Stone", 0, 0, "artifact")
	far2 := addBattlefield(gs, 3, "Arcane Signet", 0, 0, "artifact")
	bear := addBattlefield(gs, 3, "Grizzly Bears", 2, 2, "creature")
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	for _, p := range []*Permanent{far1, far2} {
		if p.Controller != 0 {
			t.Errorf("%s is still controlled by seat %d, want seat 0", p.Card.Name, p.Controller)
		}
	}
	if near.Controller != 1 {
		t.Errorf("an artifact of a player who was not dealt damage changed control")
	}
	if bear.Controller != 3 {
		t.Errorf("a creature changed control")
	}
}

const gainControlAllThatPlayerRows = `
{"name": "Hellkite Tyrant", "oracle_text": "Flying, trample\nWhenever this creature deals combat damage to a player, gain control of all artifacts that player controls.\nAt the beginning of your upkeep, if you control twenty or more artifacts, you win the game.", "type_line": "Creature — Dragon", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hellkite Tyrant", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["gain control of all artifacts that player controls"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, gain control of all artifacts that player controls"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control twenty or more artifacts"]}, "body": {"__ast_type__": "WinGame", "kind": "win_game", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if you control twenty or more artifacts, you win the game"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
