package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1205 #1753: Giant Inheritance's "When this Aura is put into a
// graveyard from the battlefield, return it to its owner's hand" resolved
// and the card stayed in the graveyard. Verbatim prod row.
const giantInheritanceReturnRow = `{"name": "Giant Inheritance", "oracle_text": "Enchant creature\nEnchanted creature gets +5/+5 and has \"Whenever this creature attacks, create a Monster Role token attached to up to one target attacking creature.\" (Enchanted creature gets +1/+1 and has trample.)\nWhen this Aura is put into a graveyard from the battlefield, return it to its owner's hand.", "type_line": "Enchantment — Aura", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Giant Inheritance", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [5, 5, "\"whenever this creature attacks, create a monster role token attached to up to one target attacking creature.\"", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +5/+5 and has \"whenever this creature attacks, create a monster role token attached to up to one target attacking creature.\""}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura is put into a graveyard from the battlefield, return it to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestAuraReturnToHand_GiantInheritance(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(giantInheritanceReturnRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Giant Inheritance")
	if !ok {
		t.Fatal("no Giant Inheritance row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 53, 0, "main", "precombat_main"
	host := addBattlefield(gs, 1, "Host", 2, 2, "creature")
	host.Owner = 1
	aura := addBattlefield(gs, 1, "Giant Inheritance", 0, 0, "enchantment", "aura")
	aura.Card.AST = ast
	aura.Owner = 1
	aura.Card.Owner = 1
	aura.AttachedTo = host
	DestroyPermanent(gs, host, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	inHand := false
	for _, c := range gs.Seats[1].Hand {
		if c == aura.Card {
			inHand = true
		}
	}
	if !inHand {
		t.Fatal("Giant Inheritance did not return to its owner's hand")
	}
	for _, c := range gs.Seats[1].Graveyard {
		if c == aura.Card {
			t.Fatal("Giant Inheritance is still in the graveyard")
		}
	}
}
