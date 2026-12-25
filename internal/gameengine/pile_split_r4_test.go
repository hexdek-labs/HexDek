package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 g304 #669-676: Fact or Fiction resolved as two parser_gaps and
// moved no card. Rows are verbatim prod ast_dataset.jsonl entries.
const pileSplitRows = `
{"name": "Steam Augury", "oracle_text": "Reveal the top five cards of your library and separate them into two piles. An opponent chooses one of those piles. Put that pile into your hand and the other into your graveyard.", "type_line": "Instant", "mana_cost": "{2}{U}{R}", "cmc": 4.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Steam Augury", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 5, "actor": "controller"}], "layer": null}, "raw": "reveal the top five cards of your library and separate them into two piles"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "opp_choose", "args": ["pile"], "layer": null}], "layer": null}, "raw": "an opponent chooses one of those piles"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "pile_split_distribution", "args": ["hand_vs_graveyard"], "layer": null}], "layer": null}, "raw": "put that pile into your hand and the other into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fact or Fiction", "oracle_text": "Reveal the top five cards of your library. An opponent separates those cards into two piles. Put one pile into your hand and the other into your graveyard.", "type_line": "Instant", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Fact or Fiction", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 5, "actor": "controller"}], "layer": null}, "raw": "reveal the top five cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "opp_separates_piles", "args": [], "layer": null}], "layer": null}, "raw": "an opponent separates those cards into two piles"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "pile_split_distribution", "args": ["hand_vs_graveyard"], "layer": null}], "layer": null}, "raw": "put one pile into your hand and the other into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func castPileSpell(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(pileSplitRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(4)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	lib := []*Card{
		{Name: "Counterspell", Owner: 0, Types: []string{"instant"}, CMC: 2},
		{Name: "Island", Owner: 0, Types: []string{"land"}},
		{Name: "Brainstorm", Owner: 0, Types: []string{"instant"}, CMC: 1},
		{Name: "Island", Owner: 0, Types: []string{"land"}},
		{Name: "Opt", Owner: 0, Types: []string{"instant"}, CMC: 1},
		{Name: "Deep Card", Owner: 0, Types: []string{"sorcery"}, CMC: 3},
	}
	gs.Seats[0].Library = lib
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}}
	eff := collectSpellEffect(card)
	if eff == nil {
		t.Fatalf("%s has no spell body", name)
	}
	src := &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}}
	ResolveEffect(gs, src, eff)
	return gs, src
}

func checkPileSplit(t *testing.T, gs *GameState, src *Permanent) {
	t.Helper()
	s := gs.Seats[0]
	if len(s.Library) != 1 || s.Library[0].Name != "Deep Card" {
		t.Fatalf("library holds %d cards after the split, want only the 6th card", len(s.Library))
	}
	if len(s.Hand)+len(s.Graveyard) != 5 {
		t.Fatalf("hand %d + graveyard %d, want the 5 revealed cards", len(s.Hand), len(s.Graveyard))
	}
	if len(s.Hand) == 0 || len(s.Graveyard) == 0 {
		t.Fatalf("hand %d / graveyard %d: both piles of a 3-spell 2-land reveal should be non-empty", len(s.Hand), len(s.Graveyard))
	}
	if src.Flags["parser_gap"] != 0 {
		t.Fatalf("parser_gap=%d", src.Flags["parser_gap"])
	}
}

func TestPileSplit_FactOrFiction(t *testing.T) {
	gs, src := castPileSpell(t, "Fact or Fiction")
	checkPileSplit(t, gs, src)
}

func TestPileSplit_SteamAugury(t *testing.T) {
	gs, src := castPileSpell(t, "Steam Augury")
	checkPileSplit(t, gs, src)
}
