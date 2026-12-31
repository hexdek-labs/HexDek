package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Whenever an opponent plays a land, ..." (event opp_landfall) had no
// dispatcher. Rows are verbatim; four seats; the real land play.
const landPlayedRows = `{"name": "Burgeoning", "oracle_text": "Whenever an opponent plays a land, you may put a land card from your hand onto the battlefield.", "type_line": "Enchantment", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Burgeoning", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_landfall", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent plays a land, you may put a land card from your hand onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dirtcowl Wurm", "oracle_text": "Whenever an opponent plays a land, put a +1/+1 counter on this creature.", "type_line": "Creature — Wurm", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Dirtcowl Wurm", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_landfall", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "raw": "whenever an opponent plays a land, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func landPlayedGame(t *testing.T, watcher string) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(landPlayedRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(watcher)
	if !ok {
		t.Fatalf("fixture missing %q", watcher)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(3051)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	w := &gameengine.Permanent{Card: &gameengine.Card{Name: watcher, Owner: 0, AST: a, Types: []string{"enchantment"}, BasePower: 4, BaseToughness: 4},
		Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, w)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
	return gs, w
}

func playPlains(t *testing.T, gs *gameengine.GameState, seat int) {
	t.Helper()
	gs.Active = seat
	l := &gameengine.Card{Name: "Plains", Owner: seat, Types: []string{"basic", "land", "plains"}}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, l)
	if !PlayLandFromHand(gs, seat, l) {
		t.Fatal("land play refused")
	}
	gameengine.DrainStack(gs)
}

func TestLandPlayed_BurgeoningOnOpponentsPlay(t *testing.T) {
	gs, _ := landPlayedGame(t, "Burgeoning")
	playPlains(t, gs, 1)
	if len(gs.Seats[0].Hand) != 0 || len(gs.Seats[0].Battlefield) != 2 {
		t.Fatalf("an opponent played a land: Burgeoning puts the Forest onto the battlefield, hand=%d bf=%d",
			len(gs.Seats[0].Hand), len(gs.Seats[0].Battlefield))
	}
}

// Sibling (not on the benchmark): Dirtcowl Wurm grows on an opponent's land
// play, not on its controller's.
func TestLandPlayed_DirtcowlWurm(t *testing.T) {
	gs, w := landPlayedGame(t, "Dirtcowl Wurm")
	w.Card.Types = []string{"creature", "wurm"}
	playPlains(t, gs, 2)
	if w.Counters["+1/+1"] != 1 {
		t.Fatalf("an opponent played a land: one +1/+1 counter, got %d", w.Counters["+1/+1"])
	}
	playPlains(t, gs, 0)
	if w.Counters["+1/+1"] != 1 {
		t.Fatalf("its controller's own land play doesn't count, got %d", w.Counters["+1/+1"])
	}
}
