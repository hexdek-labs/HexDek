package census

import (
	"regexp"
	"strings"
)

// Phrase normalization folds wording variants of one clause shape onto
// one key, so the phrase table ranks clause FAMILIES rather than single
// cards: reminder text is dropped, numbers and number words become N,
// mana symbols become {M}, the card's own name ("~", "this creature")
// becomes ~, and a few synonymous verbs are folded.
var (
	phReminderRE = regexp.MustCompile(`\([^)]*\)`)
	phManaRE     = regexp.MustCompile(`(\{[^}]+\})+`)
	phNumRE      = regexp.MustCompile(`[+-]?\b\d+\b`)
	phPTRE       = regexp.MustCompile(`[+-]?N/[+-]?N`)
	phSpaceRE    = regexp.MustCompile(`\s+`)
	phWordNumRE  = regexp.MustCompile(`\b(one|two|three|four|five|six|seven|eight|nine|ten|x)\b`)
	phSelfRE     = regexp.MustCompile(`\b(this (creature|artifact|enchantment|land|permanent|planeswalker|card|spell|vehicle|equipment|aura))\b`)
	phSynonyms   = []struct {
		re *regexp.Regexp
		to string
	}{
		{regexp.MustCompile(`is put into (a|your|an opponent's|its owner's) graveyard from the battlefield`), "dies"},
		{regexp.MustCompile(`\benters the battlefield\b`), "enters"},
		{regexp.MustCompile(`\b(creatures|permanents|cards|lands|artifacts|spells|players|opponents|tokens)\b`), "<pl>"},
	}
)

// NormalizePhrase returns the folded key for a clause, or "" if empty.
func NormalizePhrase(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.ReplaceAll(s, "−", "-")
	s = phReminderRE.ReplaceAllString(s, "")
	s = phManaRE.ReplaceAllString(s, "{M}")
	s = phSelfRE.ReplaceAllString(s, "~")
	s = phNumRE.ReplaceAllString(s, "N")
	s = phWordNumRE.ReplaceAllString(s, "N")
	s = phPTRE.ReplaceAllString(s, "±N/±N")
	for _, syn := range phSynonyms {
		s = syn.re.ReplaceAllString(s, syn.to)
	}
	s = phSpaceRE.ReplaceAllString(s, " ")
	s = strings.Trim(s, " .,;\"")
	return s
}

// PrefixKey is a coarser grouping: the first n words of the folded
// phrase. Used for the "phrase head" table in the report.
func PrefixKey(phrase string, n int) string {
	w := strings.Fields(phrase)
	if len(w) > n {
		w = w[:n]
	}
	return strings.Join(w, " ")
}
