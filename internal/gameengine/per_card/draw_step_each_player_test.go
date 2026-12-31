package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Howling Mine's per-card handler drew at every upkeep and ignored "if
// this artifact is untapped". With it deleted, the card's own trigger
// (each player's draw step, intervening if) resolves. This runs with the
// per-card registry loaded, so it fails while the handler exists. Rows are
// verbatim export entries.
const drawStepRows = `{"name": "Howling Mine", "oracle_text": "At the beginning of each player's draw step, if this artifact is untapped, that player draws an additional card.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Howling Mine", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s draw step, if this artifact is untapped, that player draws an additional card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's draw step, if this artifact is untapped, that player draws an additional card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kami of the Crescent Moon", "oracle_text": "At the beginning of each player's draw step, that player draws an additional card.", "type_line": "Legendary Creature — Spirit", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Kami of the Crescent Moon", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "raw": "at the beginning of each player's draw step, that player draws an additional card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func drawStepGame(t *testing.T, name string, tapped bool) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(drawStepRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(504)), nil)
	for s := range gs.Seats {
		for i := 0; i < 6; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Wastes", Owner: s, Types: []string{"land"}})
		}
	}
	src := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: 0, Types: []string{"artifact"}, AST: ast},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}, Tapped: tapped}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	gs.Active = 2 // another player's turn
	for _, step := range []string{"upkeep", "draw"} {
		gs.Phase, gs.Step = "beginning", step
		gameengine.FirePhaseTriggers(gs, "beginning", step)
		gameengine.DrainStack(gs)
	}
	return gs
}

func TestDrawStep_HowlingMineUntappedDrawsTappedDoesNot(t *testing.T) {
	if n := len(drawStepGame(t, "Howling Mine", false).Seats[2].Hand); n != 1 {
		t.Fatalf("an untapped Howling Mine gives the active player one card; hand=%d", n)
	}
	if n := len(drawStepGame(t, "Howling Mine", true).Seats[2].Hand); n != 0 {
		t.Fatalf("a tapped Howling Mine gives nothing; hand=%d", n)
	}
}

// Sibling (not on the benchmark): Kami of the Crescent Moon has no
// untapped condition.
func TestDrawStep_KamiOfTheCrescentMoon(t *testing.T) {
	if n := len(drawStepGame(t, "Kami of the Crescent Moon", true).Seats[2].Hand); n != 1 {
		t.Fatalf("Kami of the Crescent Moon gives the active player a card; hand=%d", n)
	}
}
