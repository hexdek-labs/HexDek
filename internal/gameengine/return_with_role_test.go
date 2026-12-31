package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Not Dead After All: the granted "When this creature dies, return it to
// the battlefield tapped under its owner's control, then create a Wicked
// Role token attached to it." The ", then create a ... Role token
// attached to it" tail kept the return from being read at all. Row from a
// candidate export; 4 seats.
const roleReturnRows = `
{"name": "Not Dead After All", "oracle_text": "Until end of turn, target creature you control gains \"When this creature dies, return it to the battlefield tapped under its owner's control, then create a Wicked Role token attached to it.\" (Enchanted creature gets +1/+1. When this token is put into a graveyard, each opponent loses 1 life.)", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Not Dead After All", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "grant_abilities", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until_end_of_turn", 0, 0, [], [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return it to the battlefield tapped under its owner's control, then create a wicked role token attached to it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, return it to the battlefield tapped under its owner's control, then create a wicked role token attached to it"}], ["when this creature dies, return it to the battlefield tapped under its owner's control, then create a wicked role token attached to it"]], "layer": null}], "layer": null}, "raw": "until end of turn, target creature you control gains \"when this creature dies, return it to the battlefield tapped under its owner's control, then create a wicked role token attached to it.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestReturnWithRole_NotDeadAfterAll(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(roleReturnRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Not Dead After All")
	gs := NewGameState(4, rand.New(rand.NewSource(191)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	card := &Card{Name: "Not Dead After All", Owner: 0, Types: []string{"instant"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 0}}})
	ResolveStackTop(gs)
	DestroyPermanent(gs, wurm, nil)
	StateBasedActions(gs)
	DrainStack(gs)
	StateBasedActions(gs)
	var back *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == wurm.Card {
			back = p
		}
	}
	if back == nil || !back.Tapped {
		t.Fatal("Craw Wurm returns tapped")
	}
	if gs.PowerOf(back) != 7 || gs.ToughnessOf(back) != 5 {
		t.Fatalf("the Wicked Role gives +1/+1: %d/%d, want 7/5", gs.PowerOf(back), gs.ToughnessOf(back))
	}
}
