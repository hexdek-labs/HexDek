package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 (g302 #186-190, g306 #139-143 / #381-386): Priest of the
// Blessed Graf ("At the beginning of your end step, create X 1/1 white
// Spirit creature tokens with flying, where X is the number of opponents
// who control more lands than you") made a Spirit when every opponent had
// as many lands as its controller. The export writes the count as the
// bare string "x", which resolved as 1. Row is the verbatim prod
// ast_dataset.jsonl entry.
const priestRows = `
{"name": "Priest of the Blessed Graf", "oracle_text": "At the beginning of your end step, create X 1/1 white Spirit creature tokens with flying, where X is the number of opponents who control more lands than you.", "type_line": "Creature — Human Cleric", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Priest of the Blessed Graf", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, create x 1/1 white spirit creature tokens with flying, where x is the number of opponents who control more lands than you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func priestGame(t *testing.T, oppLands []int) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(priestRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Priest of the Blessed Graf")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(1+len(oppLands), rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 6, 0
	priest := addCreature(gs, 0, "Priest of the Blessed Graf", 1, 2)
	priest.Card.AST = ast
	addLands := func(seat, n int) {
		for i := 0; i < n; i++ {
			l := addCreature(gs, seat, "Plains", 0, 0)
			l.Card.Types = []string{"land", "basic", "plains"}
		}
	}
	addLands(0, 3)
	for i, n := range oppLands {
		addLands(i+1, n)
	}
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	return gs
}

func priestSpirits(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestPriestOfTheBlessedGraf_NoOpponentAheadMakesNothing(t *testing.T) {
	gs := priestGame(t, []int{3, 3, 2})
	if got := priestSpirits(gs); got != 0 {
		t.Fatalf("%d Spirits when no opponent controls more lands, want 0", got)
	}
}

func TestPriestOfTheBlessedGraf_CountsOpponentsAhead(t *testing.T) {
	gs := priestGame(t, []int{4, 5, 3})
	if got := priestSpirits(gs); got != 2 {
		t.Fatalf("%d Spirits with two opponents ahead on lands, want 2", got)
	}
}
