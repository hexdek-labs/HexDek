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

// The probe follows the engine's routing: a cast_trigger_tail is only
// logged (never claimed, even when its text would match), a
// typed_spell_effect static right after a trigger is a later sentence of
// it and is probed, and an if_intervening_tail is probed on its body.
func TestAnalyzeProbesOnlyWhatTheEngineRoutes(t *testing.T) {
	tse := func(text string) *gameast.Static {
		return &gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
			&gameast.Modification{ModKind: "parsed_effect_residual", Args: []interface{}{text}}}}}
	}
	cards := []*gameast.CardAST{
		{Name: "Tail", Abilities: []gameast.Ability{&gameast.Triggered{Trigger: gameast.Trigger{Event: "cast_any"},
			Effect: &gameast.ModificationEffect{ModKind: "cast_trigger_tail", Args: []interface{}{"draw a card"}}}}},
		{Name: "Continuation", Abilities: []gameast.Ability{
			&gameast.Triggered{Trigger: gameast.Trigger{Event: "etb"}, Effect: &gameast.Draw{}}, tse("draw a card")}},
		{Name: "Lone Static", Abilities: []gameast.Ability{tse("draw a card")}},
		{Name: "If Tail", Abilities: []gameast.Ability{&gameast.Triggered{Trigger: gameast.Trigger{Event: "etb"},
			Effect: &gameast.ModificationEffect{ModKind: "if_intervening_tail", Args: []interface{}{"you control a forest", "draw a card"}}}}},
	}
	rows := map[string]Row{}
	for _, c := range cards {
		rows[c.Name] = Row{Name: c.Name, TypeLine: "Creature"}
	}
	rep := Analyze(Input{Cards: cards, Rows: rows, Probe: func(s string) bool { return s == "draw a card" }})
	want := map[string]string{"Tail": StatusUnresolved, "Continuation": StatusTextMatched, "Lone Static": StatusUnresolved, "If Tail": StatusTextMatched}
	for _, c := range rep.Cards {
		if c.Status != want[c.Name] {
			t.Errorf("%s: %s, want %s", c.Name, c.Status, want[c.Name])
		}
	}
}

// A permanent's parsed_tail static the engine registers as a continuous
// effect (StaticProbe) counts as read; one it doesn't stays unresolved;
// an instant's never asks.
func TestAnalyzeStaticProbe(t *testing.T) {
	tail := func(name, text string) *gameast.CardAST {
		return &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "parsed_tail", Args: []interface{}{text}}, Raw: text}}}
	}
	cards := []*gameast.CardAST{
		tail("Registered", "this creature has flying as long as you control an artifact"),
		tail("Not Registered", "this creature can't be blocked by walls"),
	}
	rows := map[string]Row{}
	for _, c := range cards {
		rows[c.Name] = Row{Name: c.Name, TypeLine: "Creature — Bear"}
	}
	asked := 0
	rep := Analyze(Input{Cards: cards, Rows: rows, Handlers: map[string]bool{}, Normalize: strings.ToLower,
		StaticProbe: func(s string) bool { asked++; return strings.HasPrefix(s, "this creature has flying") }})
	want := map[string]string{"Registered": StatusTextMatched, "Not Registered": StatusUnresolved}
	for _, c := range rep.Cards {
		if want[c.Name] != c.Status {
			t.Errorf("%s: status %q, want %q", c.Name, c.Status, want[c.Name])
		}
	}
	if asked != 2 {
		t.Errorf("StaticProbe asked %d times, want 2", asked)
	}
}

// A card whose exporter left text in no ability (parse_errors) is not
// fully compiled, even when every ability it has is typed (Political
// Triumph's fourth-counter trigger, Kid Loki's hexproof line).
func TestAnalyzeCountsDroppedText(t *testing.T) {
	cards := []*gameast.CardAST{
		{Name: "Typed But Short", Abilities: []gameast.Ability{&gameast.Keyword{Name: "flying"}},
			ParseErrors: []string{"each creature you control that you've put one or more +1/+1 counters on this turn has hexproof"}},
		{Name: "Clean Bear", Abilities: []gameast.Ability{&gameast.Keyword{Name: "trample"}}},
	}
	rows := map[string]Row{}
	for _, c := range cards {
		rows[c.Name] = Row{Name: c.Name, TypeLine: "Creature — Bear"}
	}
	rep := Analyze(Input{Cards: cards, Rows: rows, Normalize: strings.ToLower})
	for _, c := range rep.Cards {
		want := StatusClean
		if c.Name == "Typed But Short" {
			want = StatusUnresolved
		}
		if c.Status != want {
			t.Errorf("%s: status %q, want %q", c.Name, c.Status, want)
		}
	}
	if rep.Headline.DroppedTextCards != 1 || rep.Headline.Unresolved != 1 || rep.Headline.Clean != 1 {
		t.Errorf("headline %+v", rep.Headline)
	}
}

// A typed effect kind the engine has no reader for, and an instant with no
// spell body, are not fully compiled (the census asks the engine through
// EffectKindUnread / SpellWithoutBody).
func TestAnalyzeCountsUnreadKindsAndBodilessSpells(t *testing.T) {
	cards := []*gameast.CardAST{
		{Name: "Unread Trigger", Abilities: []gameast.Ability{&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"}, Effect: &gameast.ModificationEffect{ModKind: "never_read"}}}},
		{Name: "Read Trigger", Abilities: []gameast.Ability{&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"}, Effect: &gameast.ModificationEffect{ModKind: "read_fine"}}}},
		{Name: "Bodiless Instant", Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "protection_from_scope"}}}},
	}
	rows := map[string]Row{
		"Unread Trigger":   {Name: "Unread Trigger", TypeLine: "Creature — Bear"},
		"Read Trigger":     {Name: "Read Trigger", TypeLine: "Creature — Bear"},
		"Bodiless Instant": {Name: "Bodiless Instant", TypeLine: "Instant"},
	}
	rep := Analyze(Input{Cards: cards, Rows: rows, Normalize: strings.ToLower,
		EffectKindUnread: func(_ *gameast.CardAST, kind string, _ []interface{}) bool { return kind == "never_read" },
		SpellWithoutBody: func(c *gameast.CardAST) bool { return c.Name == "Bodiless Instant" },
	})
	want := map[string]string{"Unread Trigger": StatusUnresolved, "Read Trigger": StatusClean, "Bodiless Instant": StatusUnresolved}
	for _, c := range rep.Cards {
		if c.Status != want[c.Name] {
			t.Errorf("%s: status %q, want %q", c.Name, c.Status, want[c.Name])
		}
	}
	if rep.Headline.UnreadKindCards != 1 || rep.Headline.NoSpellBodyCards != 1 {
		t.Errorf("headline %+v", rep.Headline)
	}
}
