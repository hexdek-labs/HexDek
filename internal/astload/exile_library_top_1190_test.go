package astload

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Exile the top N cards of your library" exported as an Exile of base
// "card" with no count (read as "exile target card from a graveyard").

func exileTopRow(name, raw, base string) string {
	return `{"name":"` + name + `","ast":{"__ast_type__":"CardAST","name":"` + name + `","abilities":[` +
		`{"__ast_type__":"Static","condition":null,"modification":{"__ast_type__":"Modification","kind":"typed_spell_effect","args":[` +
		`{"__ast_type__":"Exile","kind":"exile","target":{"__ast_type__":"Filter","base":"` + base + `","quantifier":"one","count":null,"targeted":false,"you_control":false,"opponent_controls":false,"nontoken":false,"creature_types":[],"color_filter":[],"color_exclude":[],"mana_value_op":null,"mana_value":null,"extra":[]},"until":null,"face_down":false}` +
		`],"layer":null},"raw":"` + raw + `"}],"parse_errors":[],"fully_parsed":true,"faces":[]}}`
}

func exileTarget(t *testing.T, c *Corpus, name string) gameast.Filter {
	t.Helper()
	card, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	st := card.Abilities[0].(*gameast.Static)
	return st.Modification.Args[0].(*gameast.Exile).Target
}

func TestExileLibraryTop_CountFromSentence(t *testing.T) {
	c := r140Load(t,
		exileTopRow("Two Probe", "exile the top two cards of your library", "card"),
		exileTopRow("One Probe", "exile the top card of your library", "card"),
		exileTopRow("Seven Probe", "exile the top seven cards of your library", "library_top"),
		exileTopRow("Opp Probe", "exile the top two cards of target player's library", "card"),
		exileTopRow("Grave Probe", "exile target card from a graveyard", "card"),
	)
	for name, want := range map[string]int{"Two Probe": 2, "One Probe": 1, "Seven Probe": 7} {
		f := exileTarget(t, c, name)
		if f.Base != "library_top" || f.Count == nil {
			t.Errorf("%s: target %+v, want library_top count %d", name, f, want)
			continue
		}
		if n, _ := f.Count.IntVal(); n != want {
			t.Errorf("%s: count %d, want %d", name, n, want)
		}
	}
	for _, name := range []string{"Opp Probe", "Grave Probe"} {
		if f := exileTarget(t, c, name); f.Base != "card" || f.Count != nil {
			t.Errorf("%s: rewritten to %+v; only your library is", name, f)
		}
	}
}
