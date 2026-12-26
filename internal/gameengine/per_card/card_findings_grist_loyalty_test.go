package per_card

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"strings"
	"testing"
)

const auditGristLoyaltyRow = `{"name": "Grist, the Hunger Tide", "oracle_text": "As long as Grist isn't on the battlefield, it's a 1/1 Insect creature in addition to its other types.\n+1: Create a 1/1 black and green Insect creature token, then mill a card. If an Insect card was milled this way, put a loyalty counter on Grist and repeat this process.\n−2: You may sacrifice a creature. When you do, destroy target creature or planeswalker.\n−5: Each opponent loses life equal to the number of creature cards in your graveyard.", "type_line": "Legendary Planeswalker — Grist", "mana_cost": "{1}{B}{G}", "cmc": 3.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Grist, the Hunger Tide", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types"], "layer": null}, "raw": "as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 1/1 black and green insect creature token, then mill a card"], "layer": null}, "timing_restriction": null, "raw": "+1: create a 1/1 black and green insect creature token, then mill a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an insect card was milled this way", "put a loyalty counter on ~ and repeat this process"], "layer": null}, "raw": "if an insect card was milled this way, put a loyalty counter on ~ and repeat this process"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}}, "timing_restriction": null, "raw": "−2: you may sacrifice a creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, destroy target creature or planeswalker"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−5"]}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses life equal to the number of creature cards in your graveyard"], "layer": null}, "timing_restriction": null, "raw": "−5: each opponent loses life equal to the number of creature cards in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func auditGristInZone(t *testing.T) *gameengine.Card {
	t.Helper()
	co, err := astload.LoadReader(strings.NewReader(auditGristLoyaltyRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := co.Get("Grist, the Hunger Tide")
	if !ok {
		t.Fatal("Grist AST missing")
	}
	return &gameengine.Card{Name: "Grist, the Hunger Tide", AST: ast, Owner: 0, Types: []string{"legendary", "planeswalker", "grist"}, TypeLine: "Legendary Planeswalker \u2014 Grist", CMC: 3}
}

func TestCardFindings_GristLoyaltyCounts(t *testing.T) {
	t.Run("minus_five_counts_creature_card", func(t *testing.T) {
		gs := newGame(t, 3)
		for _, s := range gs.Seats {
			s.Life = 40
		}
		// A copied Grist on the battlefield can coexist with the actual
		// Grist card in the graveyard. Exercise only the count, not costs.
		src := addPerm(gs, 0, "Grist, the Hunger Tide", "planeswalker")
		src.Counters["loyalty"] = 6
		gs.Seats[0].Graveyard = []*gameengine.Card{auditGristInZone(t), addCard(gs, 0, "Bear", "creature"), addCard(gs, 0, "Walker", "planeswalker")}
		gristMinusFive(gs, src)
		for _, i := range []int{1, 2} {
			if gs.Seats[i].Life != 38 {
				t.Errorf("AUDIT_MISMATCH: seat %d life=%d want 38", i, gs.Seats[i].Life)
			}
		}
	})
	t.Run("plus_one_repeats_for_insect_card", func(t *testing.T) {
		gs := newGame(t, 2)
		for _, s := range gs.Seats {
			s.Life = 40
		}
		src := addPerm(gs, 0, "Grist, the Hunger Tide", "planeswalker")
		src.Counters["loyalty"] = 3
		gs.Seats[0].Library = []*gameengine.Card{auditGristInZone(t), addCard(gs, 0, "Forest", "land"), addCard(gs, 0, "Remaining", "land")}
		gristPlusOne(gs, src)
		if src.Counters["loyalty"] != 5 || len(gs.Seats[0].Library) != 1 {
			t.Errorf("AUDIT_MISMATCH: loyalty=%d library=%d want 5 and 1", src.Counters["loyalty"], len(gs.Seats[0].Library))
		}
	})
}
