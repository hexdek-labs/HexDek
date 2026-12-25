package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 (g302, g306): Priest of the Blessed Graf ("create X 1/1 Spirit
// tokens, where X is the number of opponents who control more lands than
// you") made a Spirit when no opponent had more lands. X was unrecognised
// (0) and resolveCreateToken floored every count to 1. Row is the verbatim
// prod ast_dataset.jsonl entry.
const priestGrafRows = `
{"name": "Priest of the Blessed Graf", "oracle_text": "At the beginning of your end step, create X 1/1 white Spirit creature tokens with flying, where X is the number of opponents who control more lands than you.", "type_line": "Creature — Human Cleric", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Priest of the Blessed Graf", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, create x 1/1 white spirit creature tokens with flying, where x is the number of opponents who control more lands than you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func priestGrafGame(t *testing.T, lands []int) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(priestGrafRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Priest of the Blessed Graf")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(len(lands), rand.New(rand.NewSource(3)), nil)
	gs.Turn, gs.Active = 10, 0
	gs.Phase, gs.Step = "ending", "end_step"
	for seat, n := range lands {
		for i := 0; i < n; i++ {
			addBattlefield(gs, seat, "Plains", 0, 0, "land")
		}
	}
	priest := addBattlefieldWithAST(gs, 0, "Priest of the Blessed Graf", 1, 2, ast, "creature")
	return gs, priest
}

func priestGrafSpirits(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.IsToken() {
			n++
		}
	}
	return n
}

func TestPriestOfTheBlessedGraf_NoOpponentWithMoreLands_NoToken(t *testing.T) {
	gs, _ := priestGrafGame(t, []int{3, 3, 3, 2})
	FirePhaseTriggers(gs, "ending", "end_step")
	DrainStack(gs)
	if got := priestGrafSpirits(gs); got != 0 {
		t.Errorf("created %d Spirit tokens with no opponent controlling more lands, want 0", got)
	}
}

func TestPriestOfTheBlessedGraf_CountsOpponentsWithMoreLands(t *testing.T) {
	gs, _ := priestGrafGame(t, []int{3, 4, 3, 5})
	FirePhaseTriggers(gs, "ending", "end_step")
	DrainStack(gs)
	if got := priestGrafSpirits(gs); got != 2 {
		t.Errorf("created %d Spirit tokens with two opponents controlling more lands, want 2", got)
	}
}

// "where X is the number of opponents you have" (Rot Hulk, Darksteel
// Splicer, Embereth Skyblazer) counts opponents still in the game.
func TestWhereX_NumberOfOpponentsYouHave(t *testing.T) {
	gs, priest := priestGrafGame(t, []int{0, 0, 0, 0})
	gs.Seats[2].Lost = true
	n, ok := whereXCount(gs, priest, "the number of opponents you have")
	if !ok || n != 2 {
		t.Errorf("whereXCount = (%d, %v), want (2, true)", n, ok)
	}
}
