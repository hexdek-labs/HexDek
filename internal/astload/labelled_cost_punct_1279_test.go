package astload

import "testing"

// #1279 — flavour-word labels with punctuation or digits must have their
// mana lifted too. Rows are the 2026-12 prod export shape.

func punctRow(name, extra, raw string) string {
	return `{"name":"` + name + `","ast":{"__ast_type__":"CardAST","name":"` + name + `","abilities":[` +
		`{"__ast_type__":"Activated","cost":{"__ast_type__":"Cost","mana":null,"tap":false,"untap":false,"sacrifice":null,"discard":null,"pay_life":null,"exile_self":false,"return_self_to_hand":false,"remove_counters":null,"extra":["` + extra + `"]},` +
		`"effect":null,"timing_restriction":null,"raw":"` + raw + `"}],` +
		`"parse_errors":[],"fully_parsed":true,"faces":[]}}`
}

func TestLabelledCost_PunctuatedLabels(t *testing.T) {
	cases := []struct {
		name, extra string
		mv          int
		tap         bool
	}{
		{"The Unbeatable Squirrel Girl", "i love squirrels! - {1}{g}{g}{g}", 4, false},
		{"Ignis Scientia", "i've come up with a new recipe! - {1}{g}{u}", 3, false},
		{"Uchbenbak, the Great Mistake", "descend 8 - {4}{u}{b}", 6, false},
		{"Flatman", "origami-fu - {2}{g}", 3, false},
		{"Noctis, Heir Apparent", "warp-strike - {3}", 3, false},
		{"Captain America, First Avenger", "throw ... - {3}", 3, false},
		{"Blitzball", "gooooaaaalll! - {t}", 0, true},
	}
	var rows []string
	for _, c := range cases {
		rows = append(rows, punctRow(c.name, c.extra, c.extra+": draw a card"))
	}
	corp := r140Load(t, rows...)
	for _, c := range cases {
		a := firstActivated(t, corp, c.name)
		if a.Cost.Tap != c.tap {
			t.Errorf("%s (%q): Tap=%v, want %v", c.name, c.extra, a.Cost.Tap, c.tap)
		}
		if c.mv == 0 {
			if a.Cost.Mana != nil {
				t.Errorf("%s: unexpected mana %+v", c.name, a.Cost.Mana)
			}
			continue
		}
		if a.Cost.Mana == nil || a.Cost.Mana.CMC() != c.mv {
			t.Errorf("%s (%q): Cost.Mana = %+v, want mana value %d (free activation)", c.name, c.extra, a.Cost.Mana, c.mv)
		}
	}
}

// A cost piece that is not label-shaped stays untouched.
func TestLabelledCost_NonLabelUntouched(t *testing.T) {
	corp := r140Load(t, punctRow("Plain Probe", "sacrifice a creature", "sacrifice a creature: draw a card"))
	a := firstActivated(t, corp, "Plain Probe")
	if a.Cost.Mana != nil || a.Cost.Tap {
		t.Fatalf("non-label extra lifted: Mana=%+v Tap=%v", a.Cost.Mana, a.Cost.Tap)
	}
}
