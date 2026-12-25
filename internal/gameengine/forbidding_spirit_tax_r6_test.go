package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g506 #1365/#1450: Forbidding Spirit's "until your next turn,
// creatures can't attack you or planeswalkers you control unless their
// controller pays {2} for each of those creatures" resolved as an unread
// residual; the opponent attacked with three creatures and paid nothing.
// Row as exported by scripts/export_ast_dataset.py.
const forbiddingSpiritRow = `{"name": "Forbidding Spirit", "oracle_text": "When this creature enters, until your next turn, creatures can't attack you or planeswalkers you control unless their controller pays {2} for each of those creatures.", "type_line": "Creature \u2014 Spirit Cleric", "ast": {"__ast_type__": "CardAST", "name": "Forbidding Spirit", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "until_duration_effect", "args": ["until your next turn, creatures can't attack you or planeswalkers you control unless their controller pays {2} for each of those creatures"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, until your next turn, creatures can't attack you or planeswalkers you control unless their controller pays {2} for each of those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func forbiddingSpiritGame(t *testing.T) *GameState {
	t.Helper()
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	corpus, err := astload.LoadReader(strings.NewReader(forbiddingSpiritRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Forbidding Spirit")
	if !ok {
		t.Fatal("row not loaded")
	}
	fs := addBattlefield(gs, 0, "Forbidding Spirit", 3, 3, "creature", "spirit", "cleric")
	fs.Card.AST = ast
	FirePermanentETBTriggers(gs, fs)
	DrainStack(gs)
	return gs
}

func TestForbiddingSpirit_OpponentCannotAttackWithoutPaying(t *testing.T) {
	gs := forbiddingSpiritGame(t)
	gs.Active = 1
	gs.Phase, gs.Step = "combat", "declare_attackers"
	addBattlefield(gs, 1, "Raider A", 2, 2, "creature")
	addBattlefield(gs, 1, "Raider B", 2, 2, "creature")
	if got := propagandaTaxFor(gs, 0); got != 2 {
		t.Fatalf("attack tax on the Spirit's controller %d, want 2 per creature", got)
	}
	attackers := DeclareAttackers(gs, 1)
	if len(attackers) != 0 {
		t.Fatalf("%d creatures attacked with no mana to pay the {2} tax", len(attackers))
	}
}

func TestForbiddingSpirit_TaxEndsAtControllersNextTurn(t *testing.T) {
	gs := forbiddingSpiritGame(t)
	UntapAll(gs, 0)
	if got := propagandaTaxFor(gs, 0); got != 0 {
		t.Fatalf("attack tax %d after its controller's next turn began, want 0", got)
	}
}
