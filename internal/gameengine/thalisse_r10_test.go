package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g902: Thalisse, Reverent Medium ("At the beginning of each end
// step, create X 1/1 white Spirit creature tokens with flying, where X is
// the number of tokens you created this turn") made a Spirit when its
// controller had created no tokens: the count phrase was unrecognised and
// fell to the 1-token default. Row is the verbatim prod ast_dataset.jsonl
// entry.
const thalisseRow = `
{"name": "Thalisse, Reverent Medium", "oracle_text": "At the beginning of each end step, create X 1/1 white Spirit creature tokens with flying, where X is the number of tokens you created this turn.", "type_line": "Legendary Creature — Human Cleric", "mana_cost": "{3}{W}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Thalisse, Reverent Medium", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each end step, create x 1/1 white spirit creature tokens with flying, where x is the number of tokens you created this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func thalisseSpirits(t *testing.T, createdBefore int) int {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(thalisseRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Thalisse, Reverent Medium")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	th := addBattlefield(gs, 2, "Thalisse, Reverent Medium", 2, 3, "legendary", "creature", "spirit")
	th.Card.AST = ast
	for i := 0; i < createdBefore; i++ {
		CreateCreatureToken(gs, 2, "Soldier", []string{"creature", "soldier"}, 1, 1)
	}
	// Another seat's tokens don't count.
	CreateCreatureToken(gs, 0, "Goblin", []string{"creature", "goblin"}, 1, 1)
	before := 0
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsToken() {
			before++
		}
	}
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	n := 0
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n - before
}

func TestThalisse_NoTokensCreatedMakesNoSpirit(t *testing.T) {
	if n := thalisseSpirits(t, 0); n != 0 {
		t.Fatalf("made %d Spirits with X=0, want 0", n)
	}
}

func TestThalisse_MakesOneSpiritPerTokenCreated(t *testing.T) {
	if n := thalisseSpirits(t, 2); n != 2 {
		t.Fatalf("made %d Spirits after creating 2 tokens, want 2", n)
	}
}
