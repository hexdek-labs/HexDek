package census

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func residual(text string) *gameast.ModificationEffect {
	return &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{text}}
}

func TestAnalyzeClassifiesCards(t *testing.T) {
	cards := []*gameast.CardAST{
		{Name: "Clean Bear", Abilities: []gameast.Ability{&gameast.Keyword{Name: "trample"}}},
		{Name: "Stub One", Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "custom", Args: []interface{}{"stub_one"}}, Raw: "<long-tail:stub_one>"}}},
		{Name: "Stub Two", Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "custom", Args: []interface{}{"stub_two"}}, Raw: "<long-tail:stub_two>"}}},
		{Name: "Claimed Trigger", Abilities: []gameast.Ability{&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"}, Effect: residual("you gain 3 life")}}},
		{Name: "Unclaimed Trigger", Abilities: []gameast.Ability{&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"}, Effect: &gameast.Sequence{Items: []gameast.Effect{
				&gameast.Draw{}, residual("it gets +2/+0 until end of combat")}}}}},
		// A fallback static on a permanent is never probed.
		{Name: "Static Residual", Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "parsed_effect_residual", Args: []interface{}{"you gain 3 life"}}}}},
	}
	rows := map[string]Row{}
	for _, c := range cards {
		rows[c.Name] = Row{Name: c.Name, TypeLine: "Creature — Bear"}
	}
	in := Input{
		Cards:     cards,
		Rows:      rows,
		Handlers:  map[string]bool{"stub two": true},
		Normalize: strings.ToLower,
		Probe:     func(s string) bool { return s == "you gain 3 life" },
	}
	rep := Analyze(in)
	want := map[string]string{
		"Clean Bear":        StatusClean,
		"Stub One":          StatusPlaceholder,
		"Stub Two":          StatusPlaceholder,
		"Claimed Trigger":   StatusTextMatched,
		"Unclaimed Trigger": StatusUnresolved,
		"Static Residual":   StatusUnresolved,
	}
	for _, c := range rep.Cards {
		if want[c.Name] != c.Status {
			t.Errorf("%s: status %q, want %q", c.Name, c.Status, want[c.Name])
		}
	}
	h := rep.Headline
	if h.Cards != 6 || h.Clean != 1 || h.TextMatched != 1 || h.Unresolved != 2 || h.Placeholder != 2 {
		t.Errorf("headline %+v", h)
	}
	if h.PlaceholderWithHandler != 1 || h.PlaceholderWithoutHandler != 1 || h.HandlerOverUnresolved != 1 {
		t.Errorf("handler split %+v", h)
	}
	if h.CardsNotFullyCompiled != 4 || h.StrictResidualCards != 3 {
		t.Errorf("totals %+v", h)
	}
	var found bool
	for _, p := range rep.Phrases {
		if p.Family == "trig:etb" && p.Phrase == "it gets ±N/±N until end of combat" {
			found = true
		}
	}
	if !found {
		t.Errorf("phrase table missing the unclaimed clause: %+v", rep.Phrases)
	}
	var buf bytes.Buffer
	WriteMarkdown(&buf, rep, 10, 10)
	if !strings.Contains(buf.String(), "placeholder with NO handler") {
		t.Errorf("markdown missing headline rows")
	}
}

func TestSignature(t *testing.T) {
	ab := &gameast.Activated{
		Cost:   gameast.Cost{Tap: true, Extra: []string{"x"}},
		Effect: &gameast.Sequence{Items: []gameast.Effect{&gameast.Draw{}, residual("x")}},
	}
	if got := Signature(ab); got != "act|tap+extra|draw/mod:parsed_effect_residual" {
		t.Errorf("signature %q", got)
	}
}

func TestNormalizePhrase(t *testing.T) {
	cases := map[string]string{
		"This creature gets +2/+0 until end of turn.":                      "~ gets ±N/±N until end of turn",
		"Return two target cards (reminder) to hand":                       "return N target <pl> to hand",
		"When it is put into a graveyard from the battlefield, add {G}{G}": "when it dies, add {M}",
	}
	for in, want := range cases {
		if got := NormalizePhrase(in); got != want {
			t.Errorf("NormalizePhrase(%q) = %q, want %q", in, got, want)
		}
	}
}
