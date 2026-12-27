package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever this creature attacks, you may goad target creature defending
// player controls" (Goblin Racketeer), "... goad each creature that player
// controls" (Komainu Battle Armor), "goad target creature that player
// controls" (Alela). The goad args carry no controller, so the goad went
// to the first opponent's creature instead of the defending / damaged
// player's. 4 seats: seat 0 attacks seat 3; seat 1 holds the bait. Rows
// are verbatim prod ast_dataset.jsonl.

func goadScopeGame(t *testing.T, name string, types ...string) (*GameState, *Permanent, *gameast.CardAST, *Permanent, []*Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(goadScopeRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Turn, gs.Active = 6, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	atk := addBattlefieldWithAST(gs, 0, name, 3, 3, ast, types...)
	setPermFlag(atk, flagAttacking, true)
	SetAttackerDefender(atk, 3)
	bait := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	def := []*Permanent{addBattlefield(gs, 3, "Grizzly Bears", 2, 2, "creature"), addBattlefield(gs, 3, "Hill Giant", 3, 3, "creature")}
	return gs, atk, ast, bait, def
}

func TestGoadScope_GoblinRacketeerGoadsTheDefendersCreature(t *testing.T) {
	gs, atk, ast, bait, def := goadScopeGame(t, "Goblin Racketeer", "creature", "goblin", "mercenary")
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			PushTriggeredAbilityNode(gs, atk, tr)
		}
	}
	DrainStack(gs)
	if IsGoaded(bait, gs.Turn) {
		t.Errorf("goaded seat 1's creature; seat 3 is the defending player")
	}
	if !IsGoaded(def[0], gs.Turn) && !IsGoaded(def[1], gs.Turn) {
		t.Errorf("no creature of the defending player was goaded")
	}
}

func TestGoadScope_KomainuGoadsEachOfTheDamagedPlayersCreatures(t *testing.T) {
	gs, atk, _, bait, def := goadScopeGame(t, "Komainu Battle Armor", "artifact", "creature", "equipment", "dog")
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if IsGoaded(bait, gs.Turn) {
		t.Errorf("goaded seat 1's creature; seat 3 was dealt the damage")
	}
	for _, p := range def {
		if !IsGoaded(p, gs.Turn) {
			t.Errorf("%s (damaged player's) was not goaded", p.Card.Name)
		}
	}
}

func TestGoadScope_AlelaGoadsTheDamagedPlayersCreature(t *testing.T) {
	gs, atk, _, bait, def := goadScopeGame(t, "Alela, Cunning Conqueror", "creature", "faerie", "warlock")
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if IsGoaded(bait, gs.Turn) {
		t.Errorf("goaded seat 1's creature; seat 3 was dealt the damage")
	}
	if !IsGoaded(def[0], gs.Turn) && !IsGoaded(def[1], gs.Turn) {
		t.Errorf("no creature of the damaged player was goaded")
	}
}

const goadScopeRows = `
{"name": "Alela, Cunning Conqueror", "oracle_text": "Flying\nWhenever you cast your first spell during each opponent's turn, create a 1/1 black Faerie Rogue creature token with flying.\nWhenever one or more Faeries you control deal combat damage to a player, goad target creature that player controls.", "type_line": "Legendary Creature — Faerie Warlock", "mana_cost": "{2}{U}{B}", "cmc": 4.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Alela, Cunning Conqueror", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your first spell during each opponent's turn, create a 1/1 black faerie rogue creature token with flying"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast your first spell during each opponent's turn, create a 1/1 black faerie rogue creature token with flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "goad", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more faeries you control deal combat damage to a player, goad target creature that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Komainu Battle Armor", "oracle_text": "Menace\nEquipped creature gets +2/+2 and has menace.\nWhenever this creature or equipped creature deals combat damage to a player, goad each creature that player controls.\nReconfigure {4} ({4}: Attach to target creature you control; or unattach from a creature. Reconfigure only as a sorcery. While attached, this isn't a creature.)", "type_line": "Artifact Creature — Equipment Dog", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Komainu Battle Armor", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff_grant", "args": [2, 2, "menace", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+2 and has menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "goad", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or equipped creature deals combat damage to a player, goad each creature that player controls"}, {"__ast_type__": "Keyword", "name": "reconfigure", "args": ["{4}"], "raw": "reconfigure {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Racketeer", "oracle_text": "Whenever this creature attacks, you may goad target creature defending player controls. (Until your next turn, that creature attacks each combat if able and attacks a player other than you if able.)", "type_line": "Creature — Goblin Rogue", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Racketeer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "goad", "args": ["target_creature_defender"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, you may goad target creature defending player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
