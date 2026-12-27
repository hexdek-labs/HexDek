package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// placeholder_flicker.go — "Exile target creature. Return that card to the
// battlefield under its owner's control at the beginning of the next end
// step." (Turn to Mist, Voidwalk, Eerie Interlude, Ghostway, Teferi's Time
// Twist, Hide on the Ceiling). The exporter wrote these instants/sorceries as a single
// "<per-card:…>" / "<long-tail:…>" placeholder with no handler behind it,
// so the spell resolved, did nothing and logged nothing (lane 28 corpus
// probe, issue #1847). The engine already has the delayed-return flicker
// part (resolveExile + exileDelayedFlickerSpec + RegisterDelayedFlickerReturn,
// flicker_r63.go); this rebuilds the spell as an Exile node whose raw text
// carries the return clause, so that part runs.

var placeholderFlickerRE = regexp.MustCompile(`^exile (target|any number of target|up to (?:one|two|three) target|x target|each) (.+?)\. ` +
	`return (?:that card|it|those cards|them|the exiled cards) to the battlefield under (?:its|their) owner(?:'s|s') control at the beginning of the next end step\.` +
	`( if it enters as a creature, it enters with an additional \+1/\+1 counter on it\.)?$`)

var placeholderFlickerUpTo = map[string]int{"one": 1, "two": 2, "three": 3}

func isPlaceholderAbility(ab gameast.Ability) bool {
	st, ok := ab.(*gameast.Static)
	return ok && st.Modification != nil && st.Modification.ModKind == "custom" &&
		(strings.HasPrefix(st.Raw, "<per-card:") || strings.HasPrefix(st.Raw, "<long-tail:"))
}

// placeholderFlickerNoun singularises a plural noun phrase ("creatures you
// control", "artifacts and/or creatures") for libraryTuckFilter.
func placeholderFlickerNoun(noun string) string {
	noun = strings.ReplaceAll(noun, "and/or", "or")
	words := strings.Fields(noun)
	for i, w := range words {
		if strings.HasSuffix(w, "s") && libraryTuckTypes[strings.TrimSuffix(w, "s")] {
			words[i] = strings.TrimSuffix(w, "s")
		}
	}
	return strings.Join(words, " ")
}

func postProcessPlaceholderFlicker(card *gameast.CardAST, oracle, typeLine string) {
	if card == nil || len(card.Abilities) != 1 || !isPlaceholderAbility(card.Abilities[0]) {
		return
	}
	tl := strings.ToLower(typeLine)
	if !strings.Contains(tl, "instant") && !strings.Contains(tl, "sorcery") {
		return
	}
	first := strings.ToLower(strings.TrimSpace(strings.SplitN(oracle, "\n", 2)[0]))
	first = strings.ReplaceAll(first, "’", "'")
	m := placeholderFlickerRE.FindStringSubmatch(first)
	if m == nil {
		return
	}
	f, ok := libraryTuckFilter(placeholderFlickerNoun(m[2]))
	if !ok {
		return
	}
	switch q := m[1]; {
	case q == "each":
		f.Quantifier, f.Targeted = "each", false
	case q == "any number of target":
		f.Quantifier, f.Count = "up_to_n", gameast.NumInt(100)
	case q == "x target":
		// The picker reads the spell's locked X for a count of "x".
		f.Quantifier, f.Count = "n", gameast.NumStr("x")
	case strings.HasPrefix(q, "up to "):
		f.Quantifier, f.Count = "up_to_n", gameast.NumInt(placeholderFlickerUpTo[strings.Fields(q)[2]])
	}
	card.Abilities[0] = &gameast.Static{
		Modification: &gameast.Modification{
			ModKind: "typed_spell_effect",
			Args:    []interface{}{&gameast.Exile{Target: f}},
		},
		// exileDelayedFlickerSpec reads the return clause from this raw.
		Raw: strings.TrimSuffix(first, "."),
	}
}
