package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// #1305 — the transform_self referent guard: a transform that names
// another object must not turn the source over now that sources have faces.
func TestDFC_TransformReferentGuard(t *testing.T) {
	cases := map[string]bool{
		"whenever a werewolf you control enters, you may transform it":                                          true,
		"when this creature enters, transform target incubator token you control":                                true,
		"at the beginning of each upkeep, if no spells were cast last turn, transform this creature":             false,
		"{5}, {t}, sacrifice five creatures: transform this land, then untap it":                                  false,
		"whenever a creature card is put into your graveyard from the battlefield, remove an omen counter from this artifact. then if there are no omen counters on it, transform it": false,
	}
	for raw, want := range cases {
		if got := transformNamesAnotherObject(raw); got != want {
			t.Errorf("%q: got %v want %v", raw, got, want)
		}
	}
}

// The split keeps printed order and refuses interleaved faces.
func TestDFC_SplitFaceAbilities(t *testing.T) {
	kw := func(n string) gameast.Ability { return &gameast.Keyword{Name: n, Raw: n} }
	st := func(r string) gameast.Ability { return &gameast.Static{Raw: r} }
	ast := &gameast.CardAST{Name: "A // B", Abilities: []gameast.Ability{
		st("at the beginning of your upkeep, look at the top card of your library"), kw("flying"),
	}}
	front, back, ok := SplitFaceAbilities(ast,
		"At the beginning of your upkeep, look at the top card of your library. You may reveal that card.",
		"Flying", []string{"A // B", "A", "B"})
	if !ok || len(front.Abilities) != 1 || len(back.Abilities) != 1 {
		t.Fatalf("split ok=%v front=%v back=%v", ok, front, back)
	}
	// Back-face text first, then front-face text: interleaved — refuse.
	bad := &gameast.CardAST{Name: "A // B", Abilities: []gameast.Ability{kw("flying"),
		st("at the beginning of your upkeep, look at the top card of your library")}}
	if _, _, ok := SplitFaceAbilities(bad,
		"At the beginning of your upkeep, look at the top card of your library.", "Flying",
		[]string{"A // B", "A", "B"}); ok {
		t.Errorf("interleaved faces were split")
	}
}
