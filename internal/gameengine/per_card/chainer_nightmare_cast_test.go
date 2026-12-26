package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 #613-#621: Chainer, Nightmare Adept's "Discard a card: You may
// cast a creature spell from your graveyard this turn" logged
// per_card_partial; S0 discarded four creatures over four turns and got
// nothing. Verbatim prod row.
const chainerNightmareRow = `{"name": "Chainer, Nightmare Adept", "oracle_text": "Discard a card: You may cast a creature spell from your graveyard this turn. Activate only once each turn.\nWhenever a nontoken creature you control enters, if you didn't cast it from your hand, it gains haste until your next turn.", "type_line": "Legendary Creature — Human Minion", "mana_cost": "{2}{B}{R}", "cmc": 4.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Chainer, Nightmare Adept", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may cast a creature spell from your graveyard this turn"], "layer": null}, "timing_restriction": "once_per_turn", "raw": "discard a card: you may cast a creature spell from your graveyard this turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you didn't cast it from your hand, it gains haste until your next turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control enters, if you didn't cast it from your hand, it gains haste until your next turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestChainerNightmareAdept_DiscardGrantsOneGraveyardCreatureCast(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(chainerNightmareRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Chainer, Nightmare Adept")
	if !ok {
		t.Fatal("no Chainer row")
	}
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 22, 0, "main", "precombat_main"
	chainer := addPerm(gs, 0, "Chainer, Nightmare Adept", "legendary", "creature", "human", "warlock")
	chainer.Card.AST = ast
	chainer.Card.BasePower, chainer.Card.BaseToughness = 3, 2
	lord := &gameengine.Card{Name: "Lord of Extinction", Owner: 0, Types: []string{"creature", "elemental"},
		CMC: 5, ManaCostString: "{3}{B}{G}", BasePower: 4, BaseToughness: 4}
	elder := &gameengine.Card{Name: "Sakura-Tribe Elder", Owner: 0, Types: []string{"creature", "snake", "shaman"},
		CMC: 2, ManaCostString: "{1}{G}", BasePower: 1, BaseToughness: 1}
	gs.Seats[0].Hand = []*gameengine.Card{lord}
	gs.Seats[0].Graveyard = []*gameengine.Card{elder}
	if err := gameengine.ActivateAbility(gs, 0, chainer, 0, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	grant := gameengine.GetZoneCastGrant(gs, lord)
	if grant == nil {
		t.Fatal("the discarded creature card got no cast-from-graveyard permission")
	}
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "G", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	if _, err := gameengine.CastFromZone(gs, 0, lord, gameengine.ZoneGraveyard, grant, nil); err != nil {
		t.Fatalf("casting the creature from the graveyard failed: %v", err)
	}
	gameengine.DrainStack(gs)
	if !permanentOnBattlefield(gs, 0, "Lord of Extinction") {
		t.Fatal("Lord of Extinction did not enter from the graveyard")
	}
	gameengine.AddMana(gs, gs.Seats[0], "G", 2, "test")
	if g2 := gameengine.GetZoneCastGrant(gs, elder); g2 != nil {
		if _, err := gameengine.CastFromZone(gs, 0, elder, gameengine.ZoneGraveyard, g2, nil); err == nil {
			t.Fatal("cast a second creature from the graveyard off one activation")
		}
	}
}
