package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1002 #2464 / #2625, g1003 #653: Mardu Siegebreaker's attack
// trigger logged condition_unrecognized for_each and made no tokens, and
// its ETB exile had lost "until this creature leaves the battlefield".
// Verbatim prod row.
const marduSiegebreakerRow = `{"name": "Mardu Siegebreaker", "oracle_text": "Deathtouch, haste\nWhen this creature enters, exile up to one other target creature you control until this creature leaves the battlefield.\nWhenever this creature attacks, for each opponent, create a tapped token that's a copy of the exiled card attacking that opponent. At the beginning of your next end step, sacrifice those tokens.", "type_line": "Creature — Human Warrior", "mana_cost": "{1}{R}{W}{B}", "cmc": 4.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Mardu Siegebreaker", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "up_to_n", "count": 1, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, exile up to one other target creature you control until this creature leaves the battlefield"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["opponent"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["create a tapped token that's a copy of the exiled card attacking that opponent"], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, for each opponent, create a tapped token that's a copy of the exiled card attacking that opponent"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "sacrifice_those_tokens", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your next end step, sacrifice those tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestMarduSiegebreaker_ExilesThenCopiesPerOpponent(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(marduSiegebreakerRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Mardu Siegebreaker")
	if !ok {
		t.Fatal("no Mardu Siegebreaker row")
	}
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 26, 1, "main", "precombat_main"
	giant := addPerm(gs, 1, "Hill Giant", "creature", "giant")
	giant.Card.BasePower, giant.Card.BaseToughness = 3, 3
	soldier := addPerm(gs, 1, "Soldier Token", "token", "creature", "soldier")
	soldier.Card.BasePower, soldier.Card.BaseToughness = 1, 1
	siege := addPerm(gs, 1, "Mardu Siegebreaker", "creature", "human", "warrior")
	siege.Card.AST = ast
	siege.Card.BasePower, siege.Card.BaseToughness = 4, 4
	gameengine.FirePermanentETBTriggers(gs, siege)
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == giant {
			t.Fatal("Hill Giant was not exiled")
		}
	}
	if len(siege.LinkedExile) != 1 || siege.LinkedExile[0] != giant.Card {
		t.Fatalf("the exiled Hill Giant is not linked to the Siegebreaker (%d linked)", len(siege.LinkedExile))
	}

	gs.Phase, gs.Step = "combat", "declare_attackers"
	declare(siege)
	fireAttack(gs, siege)
	gameengine.DrainStack(gs)
	defenders := map[int]bool{}
	var copies []*gameengine.Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() && p.Card.DisplayName() == "Hill Giant" {
			copies = append(copies, p)
			if !p.Tapped {
				t.Error("a Hill Giant copy entered untapped")
			}
			d, ok := gameengine.AttackerDefender(p)
			if !ok {
				t.Error("a Hill Giant copy is not attacking")
			}
			defenders[d] = true
		}
	}
	if len(copies) != 3 || len(defenders) != 3 || defenders[1] {
		t.Fatalf("%d copies attacking %v, want one attacking each of the three opponents", len(copies), defenders)
	}

	gs.Phase, gs.Step = "ending", "end"
	gameengine.FireDelayedTriggers(gs, "ending", "end")
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() && p.Card.DisplayName() == "Hill Giant" {
			t.Fatal("a Hill Giant copy survived the end step")
		}
	}
	if !permanentOnBattlefield(gs, 1, "Soldier Token") {
		t.Fatal("the end-step sacrifice hit an unrelated token")
	}
}
