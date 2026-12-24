package astload

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counterRow builds a one-ability card whose triggered effect puts a +1/+1
// counter on a Filter{base: "other", quantifier} — the shape the exporter
// writes for "each other Human you control" and friends.
func counterRow(name, raw, quantifier string) string {
	return `{"name":"` + name + `","ast":{"__ast_type__":"CardAST","name":"` + name + `","abilities":[` +
		`{"__ast_type__":"Triggered","trigger":{"__ast_type__":"Trigger","event":"etb","actor":null,"target_filter":null,"phase":null,"controller":null,"condition":null},` +
		`"effect":{"__ast_type__":"CounterMod","kind":"counter_mod","op":"put","count":1,"counter_kind":"+1/+1","target":{"__ast_type__":"Filter","base":"other","quantifier":"` + quantifier + `","count":null,"targeted":false,"you_control":true,"opponent_controls":false,"nontoken":false,"creature_types":[],"color_filter":[],"color_exclude":[],"mana_value_op":null,"mana_value":null,"extra":[]}},` +
		`"intervening_if":null,"timing_restriction":null,"raw":"` + raw + `"}],"parse_errors":[],"fully_parsed":true,"faces":[]}}`
}

func counterTarget(t *testing.T, c *Corpus, name string) gameast.Filter {
	t.Helper()
	card, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	return card.Abilities[0].(*gameast.Triggered).Effect.(*gameast.CounterMod).Target
}

func hasExtra(f gameast.Filter, e string) bool {
	for _, x := range f.Extra {
		if x == e {
			return true
		}
	}
	return false
}

func TestOtherNoun_RecoveredFromText(t *testing.T) {
	c := r140Load(t,
		counterRow("Human Probe", "when this creature enters, put a +1/+1 counter on each other human you control", "each"),
		counterRow("Plural Probe", "whenever this creature attacks, put a +1/+1 counter on other creatures you control", "one"),
		counterRow("Elves Probe", "when this creature enters, put a +1/+1 counter on each other elves you control", "each"),
		counterRow("Attacking Probe", "whenever this creature attacks, put a +1/+1 counter on each other attacking creature", "each"),
		counterRow("Than Probe", "put a +1/+1 counter on each creature other than this creature", "each"),
		counterRow("Mixed Probe", "whenever another creature enters, put a +1/+1 counter on each other land you control", "each"),
	)
	h := counterTarget(t, c, "Human Probe")
	if h.Base != "creature" || len(h.CreatureTypes) != 1 || h.CreatureTypes[0] != "human" || !hasExtra(h, "another") {
		t.Fatalf("Human: %+v", h)
	}
	if p := counterTarget(t, c, "Plural Probe"); p.Base != "creature" || p.Quantifier != "all" || !hasExtra(p, "another") {
		t.Fatalf("Plural: %+v", p)
	}
	if e := counterTarget(t, c, "Elves Probe"); len(e.CreatureTypes) != 1 || e.CreatureTypes[0] != "elf" {
		t.Fatalf("Elves: %+v", e)
	}
	if a := counterTarget(t, c, "Attacking Probe"); a.Base != "creature" || !hasExtra(a, "attacking") {
		t.Fatalf("Attacking: %+v", a)
	}
	// "other than" names no noun, and two different nouns are ambiguous:
	// both stay as exported.
	if th := counterTarget(t, c, "Than Probe"); th.Base != "other" {
		t.Fatalf("Than: rewritten to %+v", th)
	}
	if m := counterTarget(t, c, "Mixed Probe"); m.Base != "other" {
		t.Fatalf("Mixed: rewritten to %+v", m)
	}
}
