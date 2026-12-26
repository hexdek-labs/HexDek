package gameengine

import (
	"regexp"
	"strings"
)

// return_effect_kind.go — classify a return_effect residual's text (see the
// return_effect arm in resolve_helpers.go).

// returnSelfToHandRE: the source returns itself to its owner's hand
// ("return this vehicle to its owner's hand", Smuggler's Buggy; "return
// him to his owner's hand", Bob, Reluctant HYDRA Agent).
var returnSelfToHandRE = regexp.MustCompile(`^return (?:this (?:creature|vehicle|artifact|enchantment|permanent|card)|him|her|it|~) to (?:its|his|her|their) owner's hand$`)

// returnIsPermanentToHand reports whether the text returns a permanent on
// the battlefield to a hand: the only shape the generic Bounce resolves.
// A return to the battlefield, or of a card from a graveyard or exile, is
// not a bounce.
func returnIsPermanentToHand(text string) bool {
	if !strings.Contains(text, " hand") || strings.Contains(text, "to the battlefield") {
		return false
	}
	for _, zone := range []string{"graveyard", "exile", " card"} {
		if strings.Contains(text, zone) {
			return false
		}
	}
	return true
}
