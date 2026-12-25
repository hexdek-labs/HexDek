package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever one or more creatures you control deal combat damage to a
// player" fires once per damaged player when any matching creature
// connects, whether or not the bearer attacked. It was aliased to the
// bearer's own combat damage: an enchantment bearer never triggered and a
// creature bearer only when it hit. Rows are verbatim prod
// ast_dataset.jsonl entries (2026-10-16 export).
const groupCombatDamageRows = `
{"name": "Professional Face-Breaker", "oracle_text": "Menace\nWhenever one or more creatures you control deal combat damage to a player, create a Treasure token.\nSacrifice a Treasure: Exile the top card of your library. You may play that card this turn.", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Professional Face-Breaker", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control deal combat damage to a player, create a treasure token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "treasure", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "library_top", "quantifier": "one", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "sacrifice a treasure: exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_exiled", "args": ["this_turn"], "layer": null}], "layer": null}, "raw": "you may play that card this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ongoing Investigation", "oracle_text": "Whenever one or more creatures you control deal combat damage to a player, investigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")\n{1}{G}, Exile a creature card from your graveyard: Investigate. You gain 2 life.", "type_line": "Enchantment", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ongoing Investigation", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control deal combat damage to a player, investigate"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile a creature card from your graveyard"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}{g}, exile a creature card from your graveyard: investigate"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prosperous Thief", "oracle_text": "Ninjutsu {1}{U} ({1}{U}, Return an unblocked attacker you control to hand: Put this card onto the battlefield from your hand tapped and attacking.)\nWhenever one or more Ninja or Rogue creatures you control deal combat damage to a player, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Creature — Human Ninja", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Prosperous Thief", "abilities": [{"__ast_type__": "Keyword", "name": "ninjutsu", "args": ["{1}{u}"], "raw": "ninjutsu {1}{u}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more ninja or rogue creatures you control deal combat damage to a player, create a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func groupCDAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(groupCombatDamageRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func groupCDGame(t *testing.T, seats int) *GameState {
	t.Helper()
	gs := NewGameState(seats, rand.New(rand.NewSource(42)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "combat", "combat_damage"
	return gs
}

func groupCDAttack(defender int, ps ...*Permanent) {
	for _, p := range ps {
		setPermFlag(p, flagAttacking, true)
		setAttackerDefender(p, defender)
	}
}

func groupCDTokens(gs *GameState, seat int, sub string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && p.IsToken() && strings.Contains(strings.ToLower(strings.Join(p.Card.Types, " ")+" "+p.Card.Name), sub) {
			n++
		}
	}
	return n
}

// Ongoing Investigation (an enchantment): two creatures connect, one Clue.
func TestGroupCombatDamage_EnchantmentBearerTriggersOnce(t *testing.T) {
	gs := groupCDGame(t, 2)
	addBattlefieldWithAST(gs, 0, "Ongoing Investigation", 0, 0, groupCDAST(t, "Ongoing Investigation"), "enchantment")
	a := addBattlefield(gs, 0, "Bear A", 2, 2, "creature", "bear")
	b := addBattlefield(gs, 0, "Bear B", 2, 2, "creature", "bear")
	groupCDAttack(1, a, b)
	DealCombatDamageStep(gs, []*Permanent{a, b}, map[*Permanent][]*Permanent{}, false)
	if got := groupCDTokens(gs, 0, "clue"); got != 1 {
		t.Fatalf("%d Clues, want 1", got)
	}
}

// Professional Face-Breaker: it stays home, a Bear connects -> a Treasure;
// it attacks with a Bear -> one more Treasure, not two.
func TestGroupCombatDamage_CreatureBearerNeedNotAttack(t *testing.T) {
	gs := groupCDGame(t, 2)
	fb := addBattlefieldWithAST(gs, 0, "Professional Face-Breaker", 2, 3, groupCDAST(t, "Professional Face-Breaker"), "creature", "human", "warrior")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	groupCDAttack(1, bear)
	DealCombatDamageStep(gs, []*Permanent{bear}, map[*Permanent][]*Permanent{}, false)
	if got := groupCDTokens(gs, 0, "treasure"); got != 1 {
		t.Fatalf("Face-Breaker at home: %d Treasures, want 1", got)
	}
	groupCDAttack(1, fb)
	DealCombatDamageStep(gs, []*Permanent{fb, bear}, map[*Permanent][]*Permanent{}, false)
	if got := groupCDTokens(gs, 0, "treasure"); got != 2 {
		t.Fatalf("Face-Breaker and a Bear connect: %d Treasures in total, want 2 (one per step)", got)
	}
}

// Prosperous Thief: only Ninja or Rogue creatures count.
func TestGroupCombatDamage_ActorFilter(t *testing.T) {
	gs := groupCDGame(t, 2)
	addBattlefieldWithAST(gs, 0, "Prosperous Thief", 2, 2, groupCDAST(t, "Prosperous Thief"), "creature", "human", "ninja")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	groupCDAttack(1, bear)
	DealCombatDamageStep(gs, []*Permanent{bear}, map[*Permanent][]*Permanent{}, false)
	if got := groupCDTokens(gs, 0, "treasure"); got != 0 {
		t.Fatalf("a Bear connected: %d Treasures, want 0", got)
	}
	rogue := addBattlefield(gs, 0, "Rogue", 1, 1, "creature", "human", "rogue")
	groupCDAttack(1, rogue)
	DealCombatDamageStep(gs, []*Permanent{rogue}, map[*Permanent][]*Permanent{}, false)
	if got := groupCDTokens(gs, 0, "treasure"); got != 1 {
		t.Fatalf("a Rogue connected: %d Treasures, want 1", got)
	}
}

// "to a player" triggers once for each player dealt damage.
func TestGroupCombatDamage_OncePerDamagedPlayer(t *testing.T) {
	gs := groupCDGame(t, 3)
	addBattlefieldWithAST(gs, 0, "Ongoing Investigation", 0, 0, groupCDAST(t, "Ongoing Investigation"), "enchantment")
	a := addBattlefield(gs, 0, "Bear A", 2, 2, "creature", "bear")
	b := addBattlefield(gs, 0, "Bear B", 2, 2, "creature", "bear")
	groupCDAttack(1, a)
	groupCDAttack(2, b)
	DealCombatDamageStep(gs, []*Permanent{a, b}, map[*Permanent][]*Permanent{}, false)
	if got := groupCDTokens(gs, 0, "clue"); got != 2 {
		t.Fatalf("two players hit: %d Clues, want 2", got)
	}
}
