package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// placeholder_sentences.go — one rebuild part for placeholder spells.
//
// The exporter wrote ~330 instants and sorceries as a lone
// "<per-card:…>" / "<long-tail:…>" placeholder with no handler behind
// it, so the spell resolved and did nothing (lane 28/30 corpus probes,
// #1847). Many of them are built only from sentences the engine already
// runs when the exporter parses them on other cards. This pass reads the
// spell's oracle text one sentence at a time and rebuilds the spell from
// the same nodes the exporter writes for those sentences elsewhere. It
// rebuilds a spell only when EVERY sentence is understood; a spell with
// one sentence it doesn't know is left exactly as exported, so a half
// spell is never produced.
//
// Sentence groups (each rule is one row in placeholderSentenceRules):
//   - temporary reanimation: "Return <target creature card | the top
//     creature card> of/from your graveyard to the battlefield. That
//     creature gains haste. Exile/Sacrifice it at the beginning of the
//     next end step." (Goryo's Vengeance, Shallow Grave, Corpse Dance,
//     Footsteps of the Goryo)
//   - threaten-style steal: "Gain control of target creature [until end
//     of turn]. Untap that creature. It gains haste until end of turn.
//     [Sacrifice it at the beginning of the next end step.]" (Slave of
//     Bolas, Unexpected Request, Harness by Force — one target; its strive
//     cost for more targets is not charged). Unexpected Request's optional
//     "you may attach an Equipment" is declined.
//
// Lines that are not sentences of the spell's effect:
//   - "Buyback {N}" becomes the buyback keyword the engine already reads;
//   - "Splice onto Arcane {…}" is dropped (the engine has no splice; the
//     card loses only an option it never had).

// placeholderMarkerText is the delayed-trigger marker the exporter writes
// after "sacrifice it" / "exile it" (delayed_rider.go binds the two).
const placeholderNextEndStep = "at the beginning of the next end step"

type placeholderSentenceRule struct {
	re    *regexp.Regexp
	build func(m []string) []gameast.Effect
}

var placeholderSentenceRules = []placeholderSentenceRule{
	// "Return target [legendary] creature card from your graveyard to the
	// battlefield." / "Return the top creature card of your graveyard to
	// the battlefield."
	{
		re: regexp.MustCompile(`^return (target (legendary )?creature card from|the top creature card of) your graveyard to the battlefield$`),
		build: func(m []string) []gameast.Effect {
			q := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}
			if m[2] != "" {
				q.Extra = append(q.Extra, "legendary")
			}
			if strings.HasPrefix(m[1], "the top") {
				q.Targeted = false
				q.Extra = append(q.Extra, "top_of_graveyard")
			}
			return []gameast.Effect{&gameast.Reanimate{
				Query: q, FromZone: "your_graveyard", Destination: "battlefield", Controller: "you",
			}}
		},
	},
	// "Gain control of target creature [until end of turn]." (Slave of
	// Bolas, Unexpected Request). "Gain control of any number of target
	// creatures until end of turn" (Harness by Force) takes one target: the
	// strive cost for more is not charged, so more would be free.
	{
		re: regexp.MustCompile(`^gain control of (?:target creature|any number of target creatures)( until end of turn)?$`),
		build: func(m []string) []gameast.Effect {
			dur := "permanent"
			if m[1] != "" {
				dur = "until_end_of_turn"
			}
			return []gameast.Effect{&gameast.GainControl{
				Target:   gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true},
				Duration: dur,
			}}
		},
	},
	// "Untap that creature." / "Untap those creatures."
	{
		re: regexp.MustCompile(`^untap (?:that creature|those creatures|it)$`),
		build: func(m []string) []gameast.Effect {
			return []gameast.Effect{&gameast.UntapEffect{Target: gameast.Filter{Base: "that_creature", Quantifier: "one"}}}
		},
	},
	// Optional riders the spell may decline ("you may"), and a strive
	// reminder that costs nothing with one target: no effect.
	{
		re:    regexp.MustCompile(`^(?:you may attach an equipment you control to that creature|if you do, unattach it at the beginning of the next end step|strive — this spell costs \{[0-9a-z]+\}(?:\{[0-9a-z]+\})* more to cast for each target beyond the first)$`),
		build: func(m []string) []gameast.Effect { return []gameast.Effect{placeholderSkip{}} },
	},
	// "That creature gains haste [until end of turn]." — folded into the
	// Reanimate before it (see placeholderFoldHaste), else granted to the
	// creature the spell acted on.
	{
		re:    regexp.MustCompile(`^(?:that creature|it|those creatures|they) gains? haste(?: until end of turn)?$`),
		build: func(m []string) []gameast.Effect { return []gameast.Effect{placeholderHaste{}} },
	},
	// "Exile it / Sacrifice that creature at the beginning of the next end
	// step." — the action plus the delayed_trigger marker.
	{
		re: regexp.MustCompile(`^(exile|sacrifice) (?:it|that creature) ` + placeholderNextEndStep + `$`),
		build: func(m []string) []gameast.Effect {
			that := gameast.Filter{Base: "that_thing", Quantifier: "one"}
			var act gameast.Effect = &gameast.Exile{Target: that}
			if m[1] == "sacrifice" {
				act = &gameast.Sacrifice{Query: that, Actor: "controller"}
			}
			return []gameast.Effect{act, placeholderMarker{}}
		},
	},
}

// placeholderHaste / placeholderMarker are build-time stand-ins: the haste
// rider is folded into the effect before it, the marker becomes the
// delayed_trigger Static the exporter writes.
type placeholderHaste struct{ gameast.UnknownEffect }
type placeholderMarker struct{ gameast.UnknownEffect }
type placeholderSkip struct{ gameast.UnknownEffect }

var placeholderBuybackRE = regexp.MustCompile(`^buyback (\{[0-9a-z]+\})$`)
var placeholderReminderRE = regexp.MustCompile(`\s*\([^)]*\)`)

func postProcessPlaceholderSentences(card *gameast.CardAST, name, oracle, typeLine string) {
	if card == nil || len(card.Abilities) == 0 {
		return
	}
	for _, ab := range card.Abilities {
		if !isPlaceholderAbility(ab) {
			return
		}
	}
	tl := strings.ToLower(typeLine)
	if !strings.Contains(tl, "instant") && !strings.Contains(tl, "sorcery") {
		return
	}
	text := strings.ToLower(strings.ReplaceAll(oracle, "’", "'"))
	if n := strings.ToLower(strings.TrimSpace(name)); n != "" {
		text = strings.ReplaceAll(text, n, "~")
	}
	var out []gameast.Ability
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(placeholderReminderRE.ReplaceAllString(line, ""))
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "splice onto arcane "):
			continue
		}
		if m := placeholderBuybackRE.FindStringSubmatch(line); m != nil {
			out = append(out, &gameast.Keyword{Name: "buyback", Args: []interface{}{m[1]}, Raw: line})
			continue
		}
		abs, ok := placeholderLine(line)
		if !ok {
			return
		}
		out = append(out, abs...)
	}
	if len(out) == 0 {
		return
	}
	card.Abilities = out
}

// placeholderLine rebuilds one oracle line; ok=false when any of its
// sentences is not understood.
func placeholderLine(line string) ([]gameast.Ability, bool) {
	var out []gameast.Ability
	for _, s := range strings.Split(strings.TrimSuffix(line, "."), ". ") {
		s = strings.TrimSpace(s)
		effs, ok := placeholderSentence(s)
		if !ok {
			return nil, false
		}
		for _, e := range effs {
			switch e.(type) {
			case placeholderSkip:
			case placeholderHaste:
				if !placeholderFoldHaste(out) {
					out = append(out, &gameast.Static{
						Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{&gameast.GrantAbility{
							AbilityName: "haste",
							Target:      gameast.Filter{Base: "that_creature", Quantifier: "one"},
							Duration:    "until_end_of_turn",
						}}},
						Raw: s,
					})
				}
			case placeholderMarker:
				out = append(out, &gameast.Static{
					Modification: &gameast.Modification{ModKind: "delayed_trigger", Args: []interface{}{placeholderNextEndStep}},
					Raw:          placeholderNextEndStep,
				})
			default:
				out = append(out, &gameast.Static{
					Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{e}},
					Raw:          s,
				})
			}
		}
	}
	return out, true
}

func placeholderSentence(s string) ([]gameast.Effect, bool) {
	for _, r := range placeholderSentenceRules {
		if m := r.re.FindStringSubmatch(s); m != nil {
			if effs := r.build(m); len(effs) > 0 {
				return effs, true
			}
		}
	}
	return nil, false
}

// placeholderFoldHaste gives the creature the previous sentence returned
// haste (Reanimate's "haste" modification, granted until end of turn —
// the creature leaves at the end step anyway).
func placeholderFoldHaste(out []gameast.Ability) bool {
	if len(out) == 0 {
		return false
	}
	st, ok := out[len(out)-1].(*gameast.Static)
	if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
		return false
	}
	if r, ok := st.Modification.Args[0].(*gameast.Reanimate); ok {
		r.WithModifications = append(r.WithModifications, "haste")
		return true
	}
	return false
}
