package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1442: Tromokratis's two statics were read by nothing.
//   - "Tromokratis has hexproof unless it's attacking or blocking."
//   - "Tromokratis can't be blocked unless all creatures defending player
//     controls block it."
//
// Row is the verbatim prod ast_dataset.jsonl entry.
const tromokratisRows = `
{"name": "Tromokratis", "oracle_text": "Tromokratis has hexproof unless it's attacking or blocking.\nTromokratis can't be blocked unless all creatures defending player controls block it. (If any creature that player controls doesn't block this creature, it can't be blocked.)", "type_line": "Legendary Creature — Kraken", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Tromokratis", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has hexproof unless it's attacking or blocking"], "layer": null}, "raw": "~ has hexproof unless it's attacking or blocking"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["~ can't be blocked"], "layer": null}, "raw": "~ can't be blocked unless all creatures defending player controls block it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func tromokratisGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(tromokratisRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Tromokratis")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(13)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_blockers"
	tromo := addBattlefieldWithAST(gs, 0, "Tromokratis", 8, 8, ast, "creature")
	RegisterContinuousEffectsForPermanent(gs, tromo)
	gs.InvalidateCharacteristicsCache()
	return gs, tromo
}

func TestTromokratis_HexproofUnlessAttackingOrBlocking(t *testing.T) {
	gs, tromo := tromokratisGame(t)
	if !keywordActive(gs, tromo, "hexproof") {
		t.Fatal("Tromokratis has no hexproof while neither attacking nor blocking")
	}
	setPermFlag(tromo, flagAttacking, true)
	gs.InvalidateCharacteristicsCache()
	if keywordActive(gs, tromo, "hexproof") {
		t.Error("Tromokratis kept hexproof while attacking")
	}
	setPermFlag(tromo, flagAttacking, false)
	setPermFlag(tromo, flagBlocking, true)
	gs.InvalidateCharacteristicsCache()
	if keywordActive(gs, tromo, "hexproof") {
		t.Error("Tromokratis kept hexproof while blocking")
	}
}

func TestTromokratis_BlockedOnlyByAllDefenders(t *testing.T) {
	gs, tromo := tromokratisGame(t)
	a := addBattlefield(gs, 1, "Wall A", 0, 9, "creature")
	b := addBattlefield(gs, 1, "Wall B", 0, 9, "creature")
	setPermFlag(tromo, flagAttacking, true)
	setAttackerDefender(tromo, 1)

	if got := sanitizeDeclaredBlockers(gs, 1, tromo, []*Permanent{a}); len(got) != 0 {
		t.Errorf("Tromokratis was blocked by %d of the defender's 2 creatures; a block needs all of them", len(got))
	}
	if got := sanitizeDeclaredBlockers(gs, 1, tromo, []*Permanent{a, b}); len(got) != 2 {
		t.Errorf("a block by all of the defender's creatures kept %d blockers, want 2", len(got))
	}

	// The engine's own blocking policy (no Hat) never commits every
	// creature, so Tromokratis goes unblocked.
	blocks := DeclareBlockers(gs, []*Permanent{tromo}, 1)
	if n := len(blocks[tromo]); n != 0 && n != 2 {
		t.Errorf("default blocker policy blocked Tromokratis with %d of 2 creatures", n)
	}
}
