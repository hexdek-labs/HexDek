package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g506: Teleportation Circle ("At the beginning of your end step,
// exile up to one target artifact or creature you control, then return that
// card to the battlefield under its owner's control") exiled Sol Ring and
// never returned it. The immediate-flicker detector skipped any ability
// whose text contained "beginning of", which here is the trigger condition,
// not a delayed return. Verbatim prod AST row.
const teleportationCircleRow = `{"name": "Teleportation Circle", "oracle_text": "At the beginning of your end step, exile up to one target artifact or creature you control, then return that card to the battlefield under its owner's control.", "type_line": "Enchantment", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Teleportation Circle", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, exile up to one target artifact or creature you control, then return that card to the battlefield under its owner's control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestTeleportationCircle_ReturnsTheExiledCard(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(teleportationCircleRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Teleportation Circle")
	gs := NewGameState(2, rand.New(rand.NewSource(47)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "ending", "end"
	circle := addBattlefieldWithAST(gs, 0, "Teleportation Circle", 0, 0, ast, "enchantment")
	ring := addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	ringCard := ring.Card
	trig, ok := ast.Abilities[0].(*gameast.Triggered)
	if !ok {
		t.Fatal("no triggered ability")
	}
	ResolveEffect(gs, circle, trig.Effect)
	DrainStack(gs)
	back := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == ringCard {
			back = true
		}
	}
	if !back {
		t.Fatal("Sol Ring was exiled and not returned")
	}
	for _, x := range gs.Seats[0].Exile {
		if x == ringCard {
			t.Fatal("Sol Ring is still in exile")
		}
	}
}
