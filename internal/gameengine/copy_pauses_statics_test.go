package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// A permanent that becomes a copy of something else loses its own static
// abilities (CR 707.2). A Benalish Marshal that became a copy of Grizzly
// Bears kept giving the other creatures +1/+1. Verbatim prod rows.
const copyPauseRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Benalish Marshal", "oracle_text": "Other creatures you control get +1/+1.", "type_line": "Creature — Human Knight", "mana_cost": "{W}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Benalish Marshal", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1, "other"], "layer": null}, "raw": "other creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func copyPauseAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(copyPauseRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func copyPauseGame(t *testing.T) (*GameState, *Permanent, *Permanent, *Permanent) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 9, 0
	marshal := addBattlefield(gs, 0, "Benalish Marshal", 3, 3, "creature", "human", "knight")
	marshal.Card.AST = copyPauseAST(t, "Benalish Marshal")
	soldier := addBattlefield(gs, 0, "Soldier", 1, 1, "creature", "soldier")
	bears := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	bears.Card.AST = copyPauseAST(t, "Grizzly Bears")
	RegisterContinuousEffectsForPermanent(gs, marshal)
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(soldier) != 2 {
		t.Fatalf("setup: Soldier power %d with the Marshal's anthem, want 2", gs.PowerOf(soldier))
	}
	return gs, marshal, soldier, bears
}

func TestCopyPausesStatics_MarshalBecomesBears(t *testing.T) {
	gs, marshal, soldier, bears := copyPauseGame(t)
	CopyPermanentLayered(gs, marshal, bears, DurationPermanent)
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(soldier); got != 1 {
		t.Fatalf("Soldier power %d after the Marshal became a copy of Grizzly Bears, want 1 (no anthem)", got)
	}
}

func TestCopyPausesStatics_TemporaryCopyResumes(t *testing.T) {
	gs, marshal, soldier, bears := copyPauseGame(t)
	CopyPermanentLayered(gs, marshal, bears, DurationEndOfTurn)
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(soldier); got != 1 {
		t.Fatalf("Soldier power %d during the temporary copy, want 1", got)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(soldier); got != 2 {
		t.Fatalf("Soldier power %d after the copy ended, want 2 (the anthem resumes)", got)
	}
}
