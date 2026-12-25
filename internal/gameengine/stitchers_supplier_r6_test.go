package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g503: Stitcher's Supplier ("When this creature enters or dies,
// mill three cards") milled nothing on entering (the effect resolved as an
// inert trigger fragment) and had no dies trigger at all. Row as exported
// by scripts/export_ast_dataset.py.
const stitcherRow = `{"name": "Stitcher's Supplier", "oracle_text": "When this creature enters or dies, mill three cards. (Put the top three cards of your library into your graveyard.)", "type_line": "Creature \u2014 Zombie", "ast": {"__ast_type__": "CardAST", "name": "Stitcher's Supplier", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "or_dies_trigger_tail", "args": ["or dies, mill three cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters or dies, mill three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func stitcherPerm(t *testing.T, gs *GameState) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(stitcherRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Stitcher's Supplier")
	if !ok {
		t.Fatal("row not loaded")
	}
	p := addBattlefield(gs, 0, "Stitcher's Supplier", 1, 1, "creature")
	p.Card.AST = ast
	return p
}

func TestStitchersSupplier_MillsThreeOnEnterAndOnDeath(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addLibrary(gs, 0, "C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8")
	sup := stitcherPerm(t, gs)
	FirePermanentETBTriggers(gs, sup)
	DrainStack(gs)
	if got := len(gs.Seats[0].Library); got != 5 {
		t.Fatalf("library %d after entering, want 5 (mill three)", got)
	}
	DestroyPermanent(gs, sup, nil)
	DrainStack(gs)
	if got := len(gs.Seats[0].Library); got != 2 {
		t.Fatalf("library %d after dying, want 2 (mill three more)", got)
	}
}
