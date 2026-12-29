package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// pickNamedTutorHat answers a tutor with the candidate named want.
type pickNamedTutorHat struct {
	testHat
	want string
	seen []string
}

func (h *pickNamedTutorHat) ChooseTutorTargets(_ *gameengine.GameState, _ int, cands []*gameengine.Card, count int, _ gameast.Filter, _ string) []*gameengine.Card {
	h.seen = h.seen[:0]
	for _, c := range cands {
		h.seen = append(h.seen, c.DisplayName())
	}
	for _, c := range cands {
		if c.DisplayName() == h.want {
			return []*gameengine.Card{c}
		}
	}
	return nil
}

// "Search your library for a card, put that card into your graveyard,
// then shuffle" is a tutor to the graveyard through the shared tutor path:
// the player picks the card (Entomb's handler picked the biggest
// creature). Vile Entomber's enters trigger and Unmarked Grave ("a
// nonlegendary card", so the legendary card is never offered) cast for
// real, four seats.
func TestTutorToGraveyard_PlayersChoice(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(tutorToGraveyardRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, cost string
		types      []string
		want       string
	}{
		{"Vile Entomber", "{2}{B}{B}", []string{"creature", "zombie", "warlock"}, "Faithless Looting"},
		{"Unmarked Grave", "{1}{B}", []string{"sorcery"}, "Faithless Looting"},
	} {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(107)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		hat := &pickNamedTutorHat{want: tc.want}
		gs.Seats[0].Hat = hat
		gs.Seats[0].Library = []*gameengine.Card{
			{Name: "Griselbrand", Owner: 0, Types: []string{"legendary", "creature", "demon"}, CMC: 8},
			{Name: "Faithless Looting", Owner: 0, Types: []string{"sorcery"}, CMC: 1},
			{Name: "Swamp", Owner: 0, Types: []string{"basic", "land", "swamp"}},
		}
		ast, _ := corpus.Get(tc.name)
		c := &gameengine.Card{Name: tc.name, AST: ast, Owner: 0, Types: tc.types, ManaCostString: tc.cost, CMC: 4, BasePower: 2, BaseToughness: 2}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		gameengine.AddMana(gs, gs.Seats[0], "B", 4, "probe")
		if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		gameengine.DrainStack(gs)
		inGY := false
		for _, g := range gs.Seats[0].Graveyard {
			if g.DisplayName() == tc.want {
				inGY = true
			}
		}
		if !inGY || len(gs.Seats[0].Library) != 2 {
			t.Errorf("%s: %s in graveyard=%v, library %d cards; want the player's choice binned and 2 left", tc.name, tc.want, inGY, len(gs.Seats[0].Library))
		}
		if tc.name == "Unmarked Grave" {
			for _, n := range hat.seen {
				if n == "Griselbrand" {
					t.Errorf("Unmarked Grave offered the legendary Griselbrand")
				}
			}
		}
	}
}

const tutorToGraveyardRows = `{"name": "Unmarked Grave", "oracle_text": "Search your library for a nonlegendary card, put that card into your graveyard, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Unmarked Grave", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for a nonlegendary card, put that card into your graveyard, then shuffle"], "layer": null}], "layer": null}, "raw": "search your library for a nonlegendary card, put that card into your graveyard, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vile Entomber", "oracle_text": "Deathtouch (Any amount of damage this deals to a creature is enough to destroy it.)\nWhen this creature enters, search your library for a card, put that card into your graveyard, then shuffle.", "type_line": "Creature — Zombie Warlock", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Vile Entomber", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for a card, put that card into your graveyard, then shuffle"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, search your library for a card, put that card into your graveyard, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
