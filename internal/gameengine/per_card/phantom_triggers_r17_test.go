package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const phantomR17Rows = `{"name": "Hollowhenge Overlord", "oracle_text": "Flash\nAt the beginning of your upkeep, for each creature you control that's a Wolf or a Werewolf, create a 2/2 green Wolf creature token.", "type_line": "Creature — Wolf", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hollowhenge Overlord", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["creature you control that's a wolf or a werewolf"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["green", "wolf"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, for each creature you control that's a wolf or a werewolf, create a 2/2 green wolf creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Varchild, Betrayer of Kjeldor", "oracle_text": "Whenever Varchild deals combat damage to a player, that player creates that many 1/1 red Survivor creature tokens.\nSurvivors your opponents control can't block, and they can't attack you or planeswalkers you control.\nWhen Varchild leaves the battlefield, gain control of all Survivors.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Varchild, Betrayer of Kjeldor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["varchild_betrayer_of_kjeldor"], "layer": null}, "raw": "<long-tail:varchild_betrayer_of_kjeldor>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Guardian Project", "oracle_text": "Whenever a nontoken creature you control enters, if it doesn't have the same name as another creature you control or a creature card in your graveyard, draw a card.", "type_line": "Enchantment", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Guardian Project", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it doesn't have the same name as another creature you control or a creature card in your graveyard"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control enters, if it doesn't have the same name as another creature you control or a creature card in your graveyard, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func phantomR17AST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(phantomR17Rows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

// Tape r17 g1605 #672-#678: every Hollowhenge Wolf token put a Guardian
// Project ("Whenever a nontoken creature you control enters, ...") trigger
// on the stack; none drew. A nontoken creature with a fresh name still
// draws.
func TestGuardianProjectR17_TokensDoNotTrigger(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 22, 1, "main", "precombat_main"
	gp := addPerm(gs, 1, "Guardian Project", "enchantment")
	gp.Card.AST = phantomR17AST(t, "Guardian Project")
	addLibrary(gs, 1, "A", "B", "C")
	gameengine.CreateCreatureToken(gs, 1, "Wolf Token", []string{"creature", "wolf"}, 2, 2)
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, "Guardian Project"); got != 0 {
		t.Fatalf("Guardian Project put %d trigger(s) on the stack for a token creature, want 0", got)
	}
	hand := len(gs.Seats[1].Hand)
	overlord := &gameengine.Card{Name: "Hollowhenge Overlord", Owner: 1, Types: []string{"creature", "wolf"},
		AST: phantomR17AST(t, "Hollowhenge Overlord"), BasePower: 4, BaseToughness: 4}
	enterBattlefieldWithETB(gs, 1, overlord, false)
	gameengine.DrainStack(gs)
	if len(gs.Seats[1].Hand) != hand+1 {
		t.Fatalf("a nontoken creature with a new name should draw a card: hand %d -> %d", hand, len(gs.Seats[1].Hand))
	}
}

// Tape r17 g1605 #330-#340: Varchild "triggered" when another player's
// Thopter dealt combat damage to Varchild's controller, and again when
// another creature died. Only Varchild's own damage and leaving count.
func TestVarchildR17_OtherCreaturesEventsDoNotTrigger(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 15, 2, "combat", "combat_damage"
	v := addPerm(gs, 0, varchildName, "legendary", "creature", "human", "warrior")
	v.Card.AST = phantomR17AST(t, varchildName)
	v.Card.BasePower, v.Card.BaseToughness = 3, 3
	thopter := addPerm(gs, 2, "Thopter Token", "token", "artifact", "creature", "thopter")
	thopter.Card.BasePower, thopter.Card.BaseToughness = 1, 1
	gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
		"source_perm": thopter, "source_seat": 2, "defender_seat": 0, "amount": 1,
	})
	other := addPerm(gs, 2, "Loyal Apprentice", "creature", "human", "artificer")
	gameengine.FireCardTrigger(gs, "permanent_ltb", map[string]interface{}{
		"perm": other, "controller_seat": 2,
	})
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, varchildName); got != 0 {
		t.Fatalf("Varchild put %d trigger(s) on the stack for other creatures' events, want 0", got)
	}
}
