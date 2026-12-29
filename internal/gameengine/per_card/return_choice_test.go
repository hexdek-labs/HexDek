package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// pickLastCardHat answers a card choice with the candidate named want
// (else the last one).
type pickLastCardHat struct {
	testHat
	want string
}

func (h *pickLastCardHat) ChooseTutorTargets(_ *gameengine.GameState, _ int, cands []*gameengine.Card, count int, _ gameast.Filter, _ string) []*gameengine.Card {
	for _, c := range cands {
		if c.DisplayName() == h.want {
			return []*gameengine.Card{c}
		}
	}
	if len(cands) == 0 || count <= 0 {
		return nil
	}
	return cands[len(cands)-1:]
}

// "Return target card from your graveyard to your hand" returns the card
// the player chose. Eternal Witness's handler took the top card of the
// graveyard and the shared Recurse path took the first match; both now
// ask the player. Real rows, CastSpell with the registered handlers, four
// seats; Gravedigger ("creature card") checks the filter still applies.
func TestReturnFromGraveyard_PlayersChoice(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(returnChoiceRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, cost string
		types      []string
		want       string
	}{
		{"Eternal Witness", "{1}{G}{G}", []string{"creature", "human", "shaman"}, "Lightning Bolt"},
		{"Gravedigger", "{3}{B}", []string{"creature", "zombie"}, "Craw Wurm"},
	} {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(103)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		gs.Seats[0].Hat = &pickLastCardHat{want: tc.want}
		gs.Seats[0].Graveyard = []*gameengine.Card{
			{Name: "Hill Giant", Owner: 0, Types: []string{"creature", "giant"}},
			{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}},
			{Name: "Craw Wurm", Owner: 0, Types: []string{"creature", "wurm"}},
			{Name: "Island", Owner: 0, Types: []string{"basic", "land", "island"}},
		}
		ast, _ := corpus.Get(tc.name)
		c := &gameengine.Card{Name: tc.name, AST: ast, Owner: 0, Types: tc.types, ManaCostString: tc.cost, CMC: 3, BasePower: 2, BaseToughness: 2}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		gameengine.AddMana(gs, gs.Seats[0], "G", 2, "probe")
		gameengine.AddMana(gs, gs.Seats[0], "B", 2, "probe")
		if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		gameengine.DrainStack(gs)
		var got []string
		for _, h := range gs.Seats[0].Hand {
			got = append(got, h.DisplayName())
		}
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s returned %v, want only %s (the player's choice)", tc.name, got, tc.want)
		}
	}
}

const returnChoiceRows = `{"name": "Gravedigger", "oracle_text": "When this creature enters, you may return target creature card from your graveyard to your hand.", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gravedigger", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may return target creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eternal Witness", "oracle_text": "When this creature enters, you may return target card from your graveyard to your hand.", "type_line": "Creature — Human Shaman", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Eternal Witness", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may return target card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
