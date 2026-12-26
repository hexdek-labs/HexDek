package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Noetic Scales ("At the beginning of each player's upkeep, return to its
// owner's hand each creature that player controls with power greater than
// the number of cards in their hand"). The return_effect residual bounced
// one creature through the generic Bounce default, ignoring both the power
// comparison and "each". Row is the verbatim prod ast_dataset.jsonl entry.
const noeticScalesRow = `
{"name": "Noetic Scales", "oracle_text": "At the beginning of each player's upkeep, return to its owner's hand each creature that player controls with power greater than the number of cards in their hand.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Noetic Scales", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "trigger_fragment_upkeep", "args": [], "layer": null}, {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return to its owner's hand each creature that player controls with power greater than the number of cards in their hand"], "layer": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, return to its owner's hand each creature that player controls with power greater than the number of cards in their hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestNoeticScales4P_BouncesTheActivePlayersBigCreatures(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(noeticScalesRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Noetic Scales")
	gs := newTestGame(t, 4)
	gs.Turn = 5
	scales := addBattlefield(gs, 3, "Noetic Scales", 0, 0, "artifact")
	scales.Card.AST = ast
	// Seat 2 (active) holds two cards: power 3 and 4 go back, power 2
	// stays. Seat 1's power-5 creature isn't "that player's".
	addHand(gs, 2, "Card A", "Card B")
	small := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	mid := addBattlefield(gs, 2, "Hill Giant", 3, 3, "creature")
	big := addBattlefield(gs, 2, "Gray Ogre", 4, 4, "creature")
	other := addBattlefield(gs, 1, "Craw Wurm", 5, 4, "creature")
	gs.Active = 2
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if !permanentOnBattlefield(gs, small) {
		t.Fatal("a power-2 creature was bounced with two cards in hand")
	}
	if permanentOnBattlefield(gs, mid) || permanentOnBattlefield(gs, big) {
		t.Fatal("a creature with power greater than its controller's hand size stayed")
	}
	if !permanentOnBattlefield(gs, other) {
		t.Fatal("another player's creature was bounced during seat 2's upkeep")
	}
	if len(gs.Seats[2].Hand) != 4 {
		t.Fatalf("seat 2 hand %d, want 4", len(gs.Seats[2].Hand))
	}
}
