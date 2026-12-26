package gameengine

import (
	"regexp"
	"strings"
)

// per_card_etb_trigger.go — whether a card's per_card OnETB handler stands
// for a triggered ability ("When ~ enters, ...", "Whenever ~ enters or
// attacks, ..."), which trigger doublers (Yarok, Panharmonicon) repeat, as
// opposed to an "as ~ enters" replacement or static setup, which they do
// not.

var rePerCardSelfETBTrigger = regexp.MustCompile(`\bwhen(?:ever)? (?:this (?:creature|artifact|enchantment|permanent|land|vehicle)|~) (?:enters|or another [a-z ]+ enters)\b`)

func perCardETBIsTrigger(card *Card) bool {
	if card == nil || HasETBHook == nil || !HasETBHook(card.DisplayName()) {
		return false
	}
	text := OracleTextLower(card)
	if text == "" {
		return false
	}
	name := strings.ToLower(card.DisplayName())
	short := name
	if i := strings.Index(name, ","); i > 0 {
		short = name[:i]
	}
	for _, n := range []string{name, short} {
		if n != "" {
			text = strings.ReplaceAll(text, n, "~")
		}
	}
	return rePerCardSelfETBTrigger.MatchString(text)
}
