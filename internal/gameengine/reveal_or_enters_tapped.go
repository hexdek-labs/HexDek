package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reveal_or_enters_tapped.go — "As this land enters, you may reveal an
// Island or Swamp card from your hand. If you don't, this land enters
// tapped." (the Shadows over Innistrad reveal lands, the Lorwyn tribal
// lands: Gilt-Leaf Palace, Murmuring Bosk, Primal Beyond; 19 cards).
//
// The land play read "this land enters tapped" as unconditional, and the
// "as enters" ability exported as a trigger whose condition nobody read,
// so the land always entered tapped. It is a replacement effect applied as
// the land enters (CR 614.1c): with a matching card in hand the
// controller reveals it (free information they'd always give up for the
// mana) and the land enters untapped.

var reRevealOrEntersTapped = regexp.MustCompile(`^as (?:this land|~) enters, you may reveal an? ([a-z]+(?: or [a-z]+)?) card from your hand\. if you don't, (?:this land|~|it) enters tapped$`)

// revealOrEntersTappedKinds is the card kinds the land asks to see, or nil.
func revealOrEntersTappedKinds(c *Card) []string {
	if c == nil || c.AST == nil {
		return nil
	}
	for _, ab := range c.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		if m := reRevealOrEntersTapped.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(t.Raw)), ".")); m != nil {
			return strings.Split(m[1], " or ")
		}
	}
	return nil
}

// HasRevealOrEntersTapped reports whether c is a reveal land; the land
// play leaves its tapped state to ApplyRevealOrEntersTapped.
func HasRevealOrEntersTapped(c *Card) bool { return revealOrEntersTappedKinds(c) != nil }

// ApplyRevealOrEntersTapped taps a reveal land entering without a
// matching card in its controller's hand.
func ApplyRevealOrEntersTapped(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || perm.Controller < 0 || perm.Controller >= len(gs.Seats) {
		return
	}
	kinds := revealOrEntersTappedKinds(perm.Card)
	if kinds == nil {
		return
	}
	var shown *Card
	for _, c := range gs.Seats[perm.Controller].Hand {
		if c == nil || c == perm.Card {
			continue
		}
		for _, k := range kinds {
			if cardHasType(c, k) || (!isLandSubtypeWord(k) && cardHasKeywordByName(c, "changeling")) {
				shown = c
				break
			}
		}
		if shown != nil {
			break
		}
	}
	if shown != nil {
		perm.Tapped = false
		gs.LogEvent(Event{
			Kind:   "reveal",
			Seat:   perm.Controller,
			Source: perm.Card.DisplayName(),
			Details: map[string]interface{}{
				"revealed": shown.DisplayName(),
				"reason":   "enters_untapped",
				"rule":     "614.1c",
			},
		})
		return
	}
	perm.Tapped = true
	gs.LogEvent(Event{
		Kind:   "enters_tapped",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{"reason": "nothing_revealed", "rule": "614.1c"},
	})
}

func isLandSubtypeWord(w string) bool {
	switch w {
	case "plains", "island", "swamp", "mountain", "forest":
		return true
	}
	return false
}
