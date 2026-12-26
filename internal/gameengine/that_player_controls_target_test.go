package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever this creature deals combat damage to a player, destroy target
// artifact or enchantment that player controls" (Sunder Shaman, Throat
// Slitter, Somnophore + ~45 more). The exporter drops "that player
// controls", so the target was picked from the whole table and in a
// 4-player game usually belonged to an opponent who was never hit. Rows
// are verbatim prod ast_dataset.jsonl.

func thatPlayerControlsGame(t *testing.T, name string, pow, tough int, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(thatPlayerControlsRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "combat_damage"
	for seat := 1; seat < 4; seat++ {
		gs.Seats[seat].Life = 40
	}
	// Seat 1 is the lowest-life, first-in-order opponent: every fallback
	// lands there. Seat 3 is the player actually dealt the damage.
	gs.Seats[1].Life = 20
	atk := addBattlefieldWithAST(gs, 0, name, pow, tough, ast, types...)
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	return gs, atk
}

func thatPlayerControlsDamage(gs *GameState, atk *Permanent) {
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
}

func TestThatPlayerControls_SunderShamanDestroysTheDamagedPlayersArtifact(t *testing.T) {
	gs, atk := thatPlayerControlsGame(t, "Sunder Shaman", 5, 5, "creature", "giant", "shaman")
	near := addBattlefield(gs, 1, "Sol Ring", 0, 0, "artifact")
	far := addBattlefield(gs, 3, "Mind Stone", 0, 0, "artifact")
	thatPlayerControlsDamage(gs, atk)
	if permOnBattlefield(gs, far) {
		t.Errorf("the damaged player's artifact survived")
	}
	if !permOnBattlefield(gs, near) {
		t.Errorf("an artifact of a player who was not dealt damage was destroyed")
	}
}

func TestThatPlayerControls_ThroatSlitterDestroysTheDamagedPlayersCreature(t *testing.T) {
	gs, atk := thatPlayerControlsGame(t, "Throat Slitter", 2, 2, "creature", "rat", "ninja")
	near := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	mid := addBattlefield(gs, 2, "Craw Wurm", 6, 4, "creature")
	far := addBattlefield(gs, 3, "Hill Giant", 3, 3, "creature")
	thatPlayerControlsDamage(gs, atk)
	if permOnBattlefield(gs, far) {
		t.Errorf("the damaged player's creature survived")
	}
	if !permOnBattlefield(gs, near) || !permOnBattlefield(gs, mid) {
		t.Errorf("a creature of a player who was not dealt damage was destroyed (seat1 alive=%v seat2 alive=%v)",
			permOnBattlefield(gs, near), permOnBattlefield(gs, mid))
	}
}

func TestThatPlayerControls_SomnophoreTapsTheDamagedPlayersCreature(t *testing.T) {
	gs, atk := thatPlayerControlsGame(t, "Somnophore", 2, 2, "creature", "illusion")
	near := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	far := addBattlefield(gs, 3, "Grizzly Bears", 2, 2, "creature")
	thatPlayerControlsDamage(gs, atk)
	if !far.Tapped || near.Tapped {
		t.Errorf("tapped: damaged player's creature=%v other opponent's=%v, want only the damaged player's", far.Tapped, near.Tapped)
	}
}

const thatPlayerControlsRows = `
{"name": "Sunder Shaman", "oracle_text": "This creature can't be blocked by more than one creature.\nWhenever this creature deals combat damage to a player, destroy target artifact or enchantment that player controls.", "type_line": "Creature — Giant Shaman", "mana_cost": "{R}{R}{G}{G}", "cmc": 4.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Sunder Shaman", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "block_restriction_max_one", "args": [], "layer": null}, "raw": "this creature can't be blocked by more than one creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, destroy target artifact or enchantment that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Throat Slitter", "oracle_text": "Ninjutsu {2}{B} ({2}{B}, Return an unblocked attacker you control to hand: Put this card onto the battlefield from your hand tapped and attacking.)\nWhenever this creature deals combat damage to a player, destroy target nonblack creature that player controls.", "type_line": "Creature — Rat Ninja", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Throat Slitter", "abilities": [{"__ast_type__": "Keyword", "name": "ninjutsu", "args": ["{2}{b}"], "raw": "ninjutsu {2}{b}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": ["B"], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, destroy target nonblack creature that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Somnophore", "oracle_text": "Flying\nWhenever this creature deals damage to a player, tap target creature that player controls. That creature doesn't untap during its controller's untap step for as long as this creature remains on the battlefield.", "type_line": "Creature — Illusion", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Somnophore", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_deals_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals damage to a player, tap target creature that player controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "stun_target", "args": [], "layer": null}, "raw": "that creature doesn't untap during its controller's untap step for as long as this creature remains on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
