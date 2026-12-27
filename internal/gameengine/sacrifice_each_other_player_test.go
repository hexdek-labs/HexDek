package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Each other player sacrifices a creature of their choice" — the
// Sacrifice actor each_other_player. Verbatim prod row; 4 seats, the
// controller on seat 1, seat 3 already out of the game.
func TestSacrifice_EachOtherPlayer(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(eachOtherPlayerSacRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Rampage of the Valkyries")
	if !ok {
		t.Fatal("fixture missing")
	}
	var tr *gameast.Triggered
	for _, ab := range ast.Abilities {
		if x, ok := ab.(*gameast.Triggered); ok {
			if s, ok := x.Effect.(*gameast.Sacrifice); ok && s.Actor == "each_other_player" {
				tr = x
			}
		}
	}
	if tr == nil {
		t.Fatal("no each_other_player sacrifice trigger")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
	gs.Turn, gs.Active = 5, 1
	for s := 0; s < 4; s++ {
		addBattlefield(gs, s, "Bear", 2, 2, "creature")
		addBattlefield(gs, s, "Bear", 2, 2, "creature")
	}
	gs.Seats[3].Lost = true
	src := addBattlefieldWithAST(gs, 1, "Rampage of the Valkyries", 0, 0, ast, "enchantment")
	PushTriggeredAbilityNode(gs, src, tr)
	DrainStack(gs)
	creatures := func(seat int) int {
		n := 0
		for _, p := range gs.Seats[seat].Battlefield {
			if p.IsCreature() {
				n++
			}
		}
		return n
	}
	for seat, want := range map[int]int{0: 1, 1: 2, 2: 1, 3: 2} {
		if got := creatures(seat); got != want {
			t.Errorf("seat %d has %d creatures, want %d", seat, got, want)
		}
	}
}

const eachOtherPlayerSacRows = `
{"name": "Rampage of the Valkyries", "oracle_text": "When this enchantment enters, create a 4/4 white Angel creature token with flying and vigilance.\nWhenever an Angel you control dies, each other player sacrifices a creature of their choice.", "type_line": "Enchantment", "mana_cost": "{3}{W}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Rampage of the Valkyries", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [4, 4], "types": ["angel"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, create a 4/4 white angel creature token with flying and vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "each_other_player"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an angel you control dies, each other player sacrifices a creature of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
