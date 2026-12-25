package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Lord Windgrace's handler implemented other text, numbered abilities by
// position among activated abilities (the dispatcher passes the AST index,
// so −3 ran the −11 and wiped the board), and moved loyalty twice. Row is
// the verbatim prod ast_dataset.jsonl entry.
const lordWindgraceRow = `
{"name": "Lord Windgrace", "oracle_text": "+2: Discard a card, then draw a card. If a land card is discarded this way, draw an additional card.\n−3: Return up to two target land cards from your graveyard to the battlefield.\n−11: Destroy up to six target nonland permanents, then create six 2/2 green Cat Warrior creature tokens with forestwalk.\nLord Windgrace can be your commander.", "type_line": "Legendary Planeswalker — Windgrace", "mana_cost": "{2}{B}{R}{G}", "cmc": 5.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Lord Windgrace", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+2"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, {"__ast_type__": "Draw", "kind": "draw", "count": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "+2: discard a card, then draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a land card is discarded this way", "draw an additional card"], "layer": null}, "raw": "if a land card is discarded this way, draw an additional card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}, "timing_restriction": null, "raw": "−3: return up to two target land cards from your graveyard to the battlefield"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−11"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["destroy up to six target nonland permanents, then create six 2/2 green cat warrior creature tokens with forestwalk"], "layer": null}, "timing_restriction": null, "raw": "−11: destroy up to six target nonland permanents, then create six 2/2 green cat warrior creature tokens with forestwalk"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "static_rule_mod", "args": ["can_be_commander"], "layer": null}, "raw": "~ can be your commander"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func lordWindgraceGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lordWindgraceRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Lord Windgrace")
	if !ok {
		t.Fatal("no Lord Windgrace row")
	}
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Island", Owner: s, Types: []string{"basic", "land", "island"}})
		}
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: 1, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	wg := &gameengine.Permanent{Card: &gameengine.Card{Name: "Lord Windgrace", AST: ast, Owner: 0, Types: []string{"legendary", "planeswalker", "windgrace"}},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"loyalty": 5}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, wg)
	return gs, wg
}

func lordWindgraceActivateIdx(t *testing.T, gs *gameengine.GameState, wg *gameengine.Permanent, idx int) {
	t.Helper()
	if err := gameengine.ActivateAbility(gs, 0, wg, idx, nil); err != nil {
		t.Fatalf("activate #%d: %v", idx, err)
	}
	gameengine.DrainStack(gs)
}

// −3 (AST ability 2) returns up to two lands and leaves the board alone.
func TestLordWindgrace_MinusThreeReturnsLands(t *testing.T) {
	gs, wg := lordWindgraceGame(t)
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
		&gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}},
		&gameengine.Card{Name: "Swamp", Owner: 0, Types: []string{"basic", "land", "swamp"}})
	lordWindgraceActivateIdx(t, gs, wg, 2)
	if got := wg.Counters["loyalty"]; got != 2 {
		t.Errorf("loyalty %d after −3 from 5, want 2", got)
	}
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Errorf("−3 destroyed the opponent's creature")
	}
	lands := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsLand() {
			lands++
		}
	}
	if lands != 2 {
		t.Errorf("%d lands returned, want 2", lands)
	}
}

// +2 (AST ability 0): discard a card, draw a card, and draw another when
// the discarded card is a land; loyalty goes up by exactly 2.
func TestLordWindgrace_PlusTwoLootsAndDrawsExtraForLand(t *testing.T) {
	gs, wg := lordWindgraceGame(t)
	gs.Seats[0].Hand = []*gameengine.Card{{Name: "Mountain", Owner: 0, Types: []string{"basic", "land", "mountain"}}}
	lordWindgraceActivateIdx(t, gs, wg, 0)
	if got := wg.Counters["loyalty"]; got != 7 {
		t.Errorf("loyalty %d after +2 from 5, want 7", got)
	}
	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Errorf("hand %d after discarding a land and drawing, want 2", got)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.DisplayName() == "Mountain" {
			t.Error("+2 put the discarded land onto the battlefield (text not on the card)")
		}
	}
}
