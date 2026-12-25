package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g502: Court of Ambition's controller was the monarch, but its
// upkeep trigger made opponents lose 3, not 6. The "If you're the monarch,
// instead ..." sentence was never read. Verbatim prod AST row.
const courtOfAmbitionRow = `{"name": "Court of Ambition", "oracle_text": "When this enchantment enters, you become the monarch.\nAt the beginning of your upkeep, each opponent loses 3 life unless they discard a card. If you're the monarch, instead each opponent loses 6 life unless they discard two cards.", "type_line": "Enchantment", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Court of Ambition", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_monarch_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, you become the monarch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses 3 life unless they discard a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, each opponent loses 3 life unless they discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "state_flag_check", "args": ["monarch"], "layer": null}, "instead each opponent loses 6 life unless they discard two cards"], "layer": null}, "raw": "if you're the monarch, instead each opponent loses 6 life unless they discard two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCourtOfAmbition_MonarchUpgrade(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(courtOfAmbitionRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Court of Ambition")
	var upkeep gameast.Effect
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Phase == "upkeep" {
			upkeep = tr.Effect
		}
	}
	if upkeep == nil {
		t.Fatal("no upkeep trigger")
	}
	run := func(monarch bool) int {
		gs := NewGameState(2, rand.New(rand.NewSource(61)), nil)
		gs.Turn, gs.Active = 3, 0
		court := addBattlefieldWithAST(gs, 0, "Court of Ambition", 0, 0, ast, "enchantment")
		if monarch {
			BecomeMonarch(gs, 0)
		}
		before := gs.Seats[1].Life
		ResolveEffect(gs, court, upkeep)
		return before - gs.Seats[1].Life
	}
	if lost := run(false); lost != 3 {
		t.Fatalf("not the monarch: opponent lost %d, want 3", lost)
	}
	if lost := run(true); lost != 6 {
		t.Fatalf("the monarch: opponent lost %d, want 6", lost)
	}
}
