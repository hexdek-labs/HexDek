package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — manifest dread. Twist Reality's "• Manifest dread." mode did
// nothing (the modal executor had no case for it but reported the spell
// handled), and the manifest_dread effect kind (Unsettling Twins,
// Innocuous Rat, Dissection Tools …) did a plain one-card manifest
// instead of looking at two and milling the other. Rows are verbatim prod
// ast_dataset.jsonl entries (2026-12-23 export).
const manifestDreadRows = `
{"name": "Twist Reality", "oracle_text": "Choose one —\n• Counter target spell.\n• Manifest dread. (Look at the top two cards of your library. Put one onto the battlefield face down as a 2/2 creature and the other into your graveyard. Turn it face up any time for its mana cost if it's a creature card.)", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Twist Reality", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • counter target spell. ; • manifest dread"], "layer": null}, "raw": "choose one — • counter target spell. ; • manifest dread"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unsettling Twins", "oracle_text": "When this creature enters, manifest dread. (Look at the top two cards of your library. Put one onto the battlefield face down as a 2/2 creature and the other into your graveyard. Turn it face up any time for its mana cost if it's a creature card.)", "type_line": "Creature — Human", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Unsettling Twins", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "manifest_dread", "args": ["manifest dread"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, manifest dread"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": true, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func manifestDreadAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(manifestDreadRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func faceDownCount(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Flags != nil && p.Flags["manifest_dread"] > 0 {
			n++
		}
	}
	return n
}

// Twist Reality with no spell to counter: manifest dread — one face-down
// 2/2, the other looked-at card into the graveyard.
func TestManifestDread_TwistRealityModeManifests(t *testing.T) {
	gs := sbGame(t)
	card := &Card{Name: "Twist Reality", Owner: 0, Types: []string{"instant"}, ManaCostString: "{1}{U}{U}", CMC: 3,
		AST: manifestDreadAST(t, "Twist Reality")}
	sbCast(t, gs, card, 3)
	if got := faceDownCount(gs, 0); got != 1 {
		t.Errorf("face-down manifests %d, want 1", got)
	}
	if got := len(gs.Seats[0].Library); got != 1 {
		t.Errorf("library %d, want 1 (two looked at, one manifested, one milled)", got)
	}
}

// Unsettling Twins: "When this creature enters, manifest dread."
func TestManifestDread_UnsettlingTwinsLooksAtTwo(t *testing.T) {
	gs := sbGame(t)
	card := &Card{Name: "Unsettling Twins", Owner: 0, Types: []string{"creature", "human"}, ManaCostString: "{3}{W}", CMC: 4,
		BasePower: 2, BaseToughness: 2, AST: manifestDreadAST(t, "Unsettling Twins")}
	gy := len(gs.Seats[0].Graveyard)
	sbCast(t, gs, card, 4)
	if got := len(gs.Seats[0].Library); got != 1 {
		t.Errorf("library %d, want 1", got)
	}
	if got := len(gs.Seats[0].Graveyard) - gy; got != 1 {
		t.Errorf("graveyard +%d, want +1 (the card not manifested)", got)
	}
}
