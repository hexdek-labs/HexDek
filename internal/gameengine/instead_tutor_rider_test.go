package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A raw-text "instead" rider that is the body's tutor with another query
// (Traverse the Ulvenwald's delirium: "instead search your library for a
// creature or land card ...") now replaces the tutor when the condition
// holds. Rows are verbatim export entries.
const insteadTutorRows = `{"name": "Traverse the Ulvenwald", "oracle_text": "Search your library for a basic land card, reveal it, put it into your hand, then shuffle.\nDelirium — If there are four or more card types among cards in your graveyard, instead search your library for a creature or land card, reveal it, put it into your hand, then shuffle.", "type_line": "Sorcery", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Traverse the Ulvenwald", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": true, "rest": null}], "layer": null}, "raw": "search your library for a basic land card, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "delirium", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["delirium", "condition_only", "if there are four or more card types among cards in your graveyard, instead search your library for a creature or land card, reveal it, put it into your hand, then shuffle"], "layer": null}, "raw": "delirium - if there are four or more card types among cards in your graveyard, instead search your library for a creature or land card, reveal it, put it into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Demonic Counsel", "oracle_text": "Search your library for a Demon card, reveal it, put it into your hand, then shuffle.\nDelirium — If there are four or more card types among cards in your graveyard, instead search your library for any card, put it into your hand, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Demonic Counsel", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "demon", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": true, "rest": null}], "layer": null}, "raw": "search your library for a demon card, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "delirium", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["delirium", "condition_only", "if there are four or more card types among cards in your graveyard, instead search your library for any card, put it into your hand, then shuffle"], "layer": null}, "raw": "delirium - if there are four or more card types among cards in your graveyard, instead search your library for any card, put it into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func insteadTutorCast(t *testing.T, name string, delirium bool) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(insteadTutorRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(615)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	gs.Seats[2].Library = []*Card{
		{Name: "Craterhoof Behemoth", Owner: 2, Types: []string{"creature", "beast"}, TypeLine: "Creature — Beast"},
		{Name: "Forest", Owner: 2, Types: []string{"basic", "land", "forest"}, TypeLine: "Basic Land — Forest"},
		{Name: "Ponder", Owner: 2, Types: []string{"sorcery"}, TypeLine: "Sorcery"},
	}
	if delirium {
		gs.Seats[2].Graveyard = []*Card{
			{Name: "Sol Ring", Owner: 2, Types: []string{"artifact"}},
			{Name: "Bears", Owner: 2, Types: []string{"creature"}},
			{Name: "Island", Owner: 2, Types: []string{"land"}},
			{Name: "Opt", Owner: 2, Types: []string{"instant"}},
		}
	}
	spell := &Card{Name: name, Owner: 2, Types: []string{"sorcery"}, AST: ast}
	PushStackItem(gs, &StackItem{Card: spell, Controller: 2, Kind: "spell", Effect: collectSpellEffect(spell)})
	ResolveStackTop(gs)
	return gs
}

func TestInsteadTutor_TraverseDelirium(t *testing.T) {
	gs := insteadTutorCast(t, "Traverse the Ulvenwald", true)
	if !handHasCardNamed(gs, 2, "Craterhoof Behemoth") {
		t.Fatalf("with delirium, Traverse may find a creature: hand=%v", gs.Seats[2].Hand)
	}
}

// Sibling (not on the benchmark): Demonic Counsel's delirium finds any
// card; without delirium it finds only a Demon (none here).
func TestInsteadTutor_DemonicCounselDelirium(t *testing.T) {
	gs := insteadTutorCast(t, "Demonic Counsel", true)
	if len(gs.Seats[2].Hand) != 1 {
		t.Fatalf("with delirium, Demonic Counsel finds any card: hand=%d", len(gs.Seats[2].Hand))
	}
	gs = insteadTutorCast(t, "Demonic Counsel", false)
	if len(gs.Seats[2].Hand) != 0 {
		t.Fatalf("without delirium there is no Demon to find: hand=%d", len(gs.Seats[2].Hand))
	}
}

func handHasCardNamed(gs *GameState, seat int, name string) bool {
	for _, c := range gs.Seats[seat].Hand {
		if c.Name == name {
			return true
		}
	}
	return false
}
