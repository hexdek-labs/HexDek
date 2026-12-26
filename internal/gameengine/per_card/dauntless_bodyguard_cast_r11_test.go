package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1002 #32-#36, g1005 #1236-#1242: Dauntless Bodyguard ("As
// this creature enters, choose another creature you control") pushed its
// etb_as node as a stack trigger when cast, which then resolved a generic
// "choice". The per_card OnETB hook makes the choice as it enters.
const dauntlessBodyguardRow = `{"name": "Dauntless Bodyguard", "oracle_text": "As this creature enters, choose another creature you control.\nSacrifice this creature: The chosen creature gains indestructible until end of turn.", "type_line": "Creature — Human Knight", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Dauntless Bodyguard", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_effect", "args": ["choose another creature you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose another creature you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["chosen creature gains kw eot"], "layer": null}, "timing_restriction": null, "raw": "sacrifice this creature: the chosen creature gains indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestDauntlessBodyguardR11_CastPushesNoTrigger(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(dauntlessBodyguardRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Dauntless Bodyguard")
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 4, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	thalia := addPerm(gs, 1, "Thalia, Guardian of Thraben", "legendary", "creature")
	thalia.Card.BasePower, thalia.Card.BaseToughness = 2, 1
	card := &gameengine.Card{Name: "Dauntless Bodyguard", Owner: 1, Types: []string{"creature", "human", "knight"}, AST: ast, CMC: 1, Colors: []string{"W"}, BasePower: 2, BaseToughness: 1}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, card)
	gameengine.AddMana(gs, gs.Seats[1], "W", 1, "probe")
	n0 := len(gs.EventLog)
	if err := gameengine.CastSpell(gs, 1, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	gameengine.DrainStack(gs)
	for _, ev := range gs.EventLog[n0:] {
		if ev.Kind == "triggered_ability" && ev.Source == "Dauntless Bodyguard" {
			t.Fatalf("Dauntless Bodyguard put a triggered ability on the stack as it entered (%v)", ev.Details)
		}
	}
}
