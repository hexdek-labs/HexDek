package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "End the turn." (CR 724.1): the AST end_the_turn kind had no resolve
// case. Time Stop row is verbatim prod ast_dataset.jsonl (2026-10-16).
const timeStopRow = `
{"name": "Time Stop", "oracle_text": "End the turn. (Exile all spells and abilities, including this spell. The player whose turn it is discards down to their maximum hand size. Damage heals and \"this turn\" and \"until end of turn\" effects end.)", "type_line": "Instant", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Time Stop", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "end_the_turn", "args": [], "layer": null}], "layer": null}, "raw": "end the turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestEndTheTurn_TimeStopExilesStackAndRequestsCleanup(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(timeStopRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Time Stop")
	gs := newFixtureGame(t)
	// An opposing spell waiting on the stack under Time Stop.
	victim := &Card{Name: "Opposing Sorcery", Owner: 1, Types: []string{"sorcery"}}
	PushStackItem(gs, &StackItem{Controller: 1, Card: victim})
	gs.DelayedTriggers = append(gs.DelayedTriggers, &DelayedTrigger{TriggerAt: "end_of_turn", SourceCardName: "x"})
	card := &Card{Name: "Time Stop", AST: ast, Types: []string{"instant"}, Owner: 0, CMC: 6}
	gs.Seats[0].Hand = []*Card{card}
	gs.Seats[0].ManaPool = 6
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if gs.Flags["turn_ending_now"] != 1 {
		t.Errorf("Time Stop should request the skip to cleanup (turn_ending_now)")
	}
	inExile := false
	for _, c := range gs.Seats[1].Exile {
		if c == victim {
			inExile = true
		}
	}
	if !inExile {
		t.Errorf("the spell on the stack should be exiled (CR 724.1b)")
	}
	if len(gs.DelayedTriggers) != 0 {
		t.Errorf("end-of-turn delayed triggers should be lost (CR 724.1e), %d remain", len(gs.DelayedTriggers))
	}
}
