package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever this creature attacks, tap all creatures defending player
// controls" (Torrent Elemental), "it deals 1 damage to each creature
// defending player controls" (Swathcutter Giant), "it deals that much
// damage to each creature that player controls" (Balefire Dragon). The
// exporter drops the player qualifier, so the effect hit every creature on
// the table -- the attacker's own included. Rows are verbatim prod
// ast_dataset.jsonl; 4 seats, seat 0 attacks seat 3.

func massScopeGame(t *testing.T, name string, pow, tough int, types ...string) (*GameState, *Permanent, *gameast.CardAST) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(massScopeRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	atk := addBattlefieldWithAST(gs, 0, name, pow, tough, ast, types...)
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	return gs, atk, ast
}

func massScopeAttackTrigger(gs *GameState, atk *Permanent, ast *gameast.CardAST) {
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Event == "attack" {
			PushTriggeredAbilityNode(gs, atk, tr)
		}
	}
	DrainStack(gs)
}

func TestMassPlayerScope_TorrentElementalTapsOnlyTheDefendersCreatures(t *testing.T) {
	gs, atk, ast := massScopeGame(t, "Torrent Elemental", 3, 5, "creature", "elemental")
	mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	other := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	def := addBattlefield(gs, 3, "Craw Wurm", 6, 4, "creature")
	massScopeAttackTrigger(gs, atk, ast)
	if !def.Tapped {
		t.Errorf("the defending player's creature was not tapped")
	}
	if mine.Tapped || other.Tapped {
		t.Errorf("tapped a creature the defending player doesn't control (own=%v other opponent=%v)", mine.Tapped, other.Tapped)
	}
}

func TestMassPlayerScope_SwathcutterGiantDamagesOnlyTheDefendersCreatures(t *testing.T) {
	gs, atk, ast := massScopeGame(t, "Swathcutter Giant", 5, 5, "creature", "giant", "soldier")
	mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	other := addBattlefield(gs, 2, "Hill Giant", 3, 3, "creature")
	def := addBattlefield(gs, 3, "Craw Wurm", 6, 4, "creature")
	massScopeAttackTrigger(gs, atk, ast)
	if def.MarkedDamage != 1 {
		t.Errorf("defending player's creature has %d damage, want 1", def.MarkedDamage)
	}
	if mine.MarkedDamage != 0 || other.MarkedDamage != 0 || atk.MarkedDamage != 0 {
		t.Errorf("damaged a creature the defending player doesn't control (own=%d giant=%d other opponent=%d)",
			mine.MarkedDamage, atk.MarkedDamage, other.MarkedDamage)
	}
}

func TestMassPlayerScope_BalefireDragonHitsOnlyTheDamagedPlayersCreatures(t *testing.T) {
	gs, atk, _ := massScopeGame(t, "Balefire Dragon", 6, 6, "creature", "dragon")
	gs.Step = "combat_damage"
	mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	other := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	def := addBattlefield(gs, 3, "Craw Wurm", 6, 4, "creature")
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if permOnBattlefield(gs, def) {
		t.Errorf("the damaged player's creature survived 6 damage")
	}
	if !permOnBattlefield(gs, mine) || !permOnBattlefield(gs, other) || !permOnBattlefield(gs, atk) {
		t.Errorf("killed a creature the damaged player doesn't control (own bear=%v dragon=%v other opponent=%v)",
			permOnBattlefield(gs, mine), permOnBattlefield(gs, atk), permOnBattlefield(gs, other))
	}
}

const massScopeRows = `
{"name": "Torrent Elemental", "oracle_text": "Flying\nWhenever this creature attacks, tap all creatures defending player controls.\n{3}{B/G}{B/G}: Put this card from exile onto the battlefield tapped. Activate only as a sorcery.", "type_line": "Creature — Elemental", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Torrent Elemental", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, tap all creatures defending player controls"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b/g}", "generic": 0, "color": ["B", "G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b/g}", "generic": 0, "color": ["B", "G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put this card from exile onto the battlefield tapped"], "layer": null}, "timing_restriction": "sorcery", "raw": "{3}{b/g}{b/g}: put this card from exile onto the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Balefire Dragon", "oracle_text": "Flying\nWhenever this creature deals combat damage to a player, it deals that much damage to each creature that player controls.", "type_line": "Creature — Dragon", "mana_cost": "{5}{R}{R}", "cmc": 7.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Balefire Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, it deals that much damage to each creature that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Swathcutter Giant", "oracle_text": "Vigilance\nWhenever this creature attacks, it deals 1 damage to each creature defending player controls.", "type_line": "Creature — Giant Soldier", "mana_cost": "{4}{R}{W}", "cmc": 6.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Swathcutter Giant", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, it deals 1 damage to each creature defending player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
