package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

type mapCorpus map[string]*gameast.CardAST

func (m mapCorpus) Names() []string {
	var out []string
	for n := range m {
		out = append(out, n)
	}
	return out
}

func (m mapCorpus) Get(n string) (*gameast.CardAST, bool) { a, ok := m[n]; return a, ok }

// The data-change guard (cmd/hexdek-astdiff) reports what the engine read
// in the old dataset and cannot read in the new one: the re-export's mana
// grant that became raw parsed_tail text (#1996) is a lost mana_grant; a
// grant the loader restores, an unchanged card, and raw text on both sides
// are not reported.
func TestEngineReadDiff_ReportsLostShapes(t *testing.T) {
	grant := func() *gameast.CardAST {
		return &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Activated{
			Cost:   gameast.Cost{Extra: []string{`lands you control have "{t}`}},
			Effect: &gameast.AddMana{AnyColorCount: 1},
		}}}
	}
	rawTail := func() *gameast.CardAST {
		return &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "parsed_tail", Args: []interface{}{`lands you control have "{t}: add one mana of any color."`}},
		}}}
	}
	kw := func(name string) *gameast.CardAST {
		return &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: name}}}
	}
	oldC := mapCorpus{"Lantern": grant(), "Same": kw("flying"), "Escalator": kw("escalate"), "Raw": rawTail()}
	newC := mapCorpus{"Lantern": rawTail(), "Same": kw("flying"), "Escalator": kw("flying"), "Raw": rawTail()}
	d := DiffEngineReadFeatures(oldC, newC)
	if d.Compared != 4 {
		t.Fatalf("compared %d cards, want 4", d.Compared)
	}
	lost := map[string]bool{}
	for _, c := range d.LostCards {
		lost[c] = true
	}
	if !lost["Lantern"] || !lost["Escalator"] || lost["Same"] || lost["Raw"] || len(d.LostCards) != 2 {
		t.Errorf("lost cards %v, want exactly Lantern and Escalator", d.LostCards)
	}
	if got := d.LostByFeature["mana_grant"]; len(got) != 1 || got[0] != "Lantern" {
		t.Errorf("lost mana_grant %v, want [Lantern]", got)
	}
	if got := d.LostByFeature["keyword:escalate"]; len(got) != 1 {
		t.Errorf("lost keyword:escalate %v, want [Escalator]", got)
	}
}
