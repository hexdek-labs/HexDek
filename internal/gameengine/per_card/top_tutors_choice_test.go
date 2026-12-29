package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// pickLastTutorHat answers a tutor with the LAST legal candidate, so a
// path that takes the first match instead of asking is visible.
type pickLastTutorHat struct{ testHat }

func (pickLastTutorHat) ChooseTutorTargets(_ *gameengine.GameState, _ int, cands []*gameengine.Card, count int, _ gameast.Filter, _ string) []*gameengine.Card {
	if len(cands) == 0 || count <= 0 {
		return nil
	}
	return cands[len(cands)-1:]
}

// Enlightened Tutor and Worldly Tutor (and Vampiric Tutor) put the card the
// PLAYER chose on top, through the shared tutor path; their per_card
// handlers took the first matching card. Real rows, CastSpell with the
// registered handlers, four seats; Worldly also checks the other card
// stays in the library.
func TestTopTutors_PutThePlayersChoiceOnTop(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(topTutorRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		tutor, cost, colour string
		lib                 []*gameengine.Card
		want                string
	}{
		{"Enlightened Tutor", "{W}", "W", []*gameengine.Card{
			{Name: "Mind Stone", Owner: 0, Types: []string{"artifact"}},
			{Name: "Island", Owner: 0, Types: []string{"basic", "land", "island"}},
			{Name: "Rhystic Study", Owner: 0, Types: []string{"enchantment"}},
		}, "Rhystic Study"},
		{"Worldly Tutor", "{G}", "G", []*gameengine.Card{
			{Name: "Llanowar Elves", Owner: 0, Types: []string{"creature", "elf", "druid"}},
			{Name: "Island", Owner: 0, Types: []string{"basic", "land", "island"}},
			{Name: "Craterhoof Behemoth", Owner: 0, Types: []string{"creature", "beast"}},
		}, "Craterhoof Behemoth"},
	} {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(101)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		gs.Seats[0].Hat = &pickLastTutorHat{}
		gs.Seats[0].Library = tc.lib
		ast, _ := corpus.Get(tc.tutor)
		c := &gameengine.Card{Name: tc.tutor, AST: ast, Owner: 0, Types: []string{"instant"}, ManaCostString: tc.cost, CMC: 1}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		gameengine.AddMana(gs, gs.Seats[0], tc.colour, 1, "probe")
		if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
			t.Fatalf("%s: %v", tc.tutor, err)
		}
		gameengine.DrainStack(gs)
		if lib := gs.Seats[0].Library; len(lib) != 3 || lib[0].DisplayName() != tc.want {
			names := []string{}
			for _, x := range lib {
				names = append(names, x.DisplayName())
			}
			t.Errorf("%s: library %v, want %s on top (the player's choice) and 3 cards", tc.tutor, names, tc.want)
		}
	}
}

const topTutorRows = `{"name": "Enlightened Tutor", "oracle_text": "Search your library for an artifact or enchantment card, reveal it, then shuffle and put that card on top.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Enlightened Tutor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["an artifact or enchantment card"]}, "destination": "top_of_library", "count": 1, "optional": false, "shuffle_after": true, "reveal": true, "rest": null}], "layer": null}, "raw": "search your library for an artifact or enchantment card, reveal it, then shuffle and put that card on top"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Worldly Tutor", "oracle_text": "Search your library for a creature card, reveal it, then shuffle and put the card on top.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Worldly Tutor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["a creature card"]}, "destination": "top_of_library", "count": 1, "optional": false, "shuffle_after": true, "reveal": true, "rest": null}], "layer": null}, "raw": "search your library for a creature card, reveal it, then shuffle and put the card on top"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
