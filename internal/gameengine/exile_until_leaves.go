package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// exile_until_leaves.go — exile linked to its source (CR 610.3, 607.2a).
//
// Two printed shapes exile a card for as long as their source stays on the
// battlefield:
//
//   - "exile target ... until this enchantment leaves the battlefield"
//     (Banishing Light, Cast Out, Banisher Priest, Silkwrap): a one-shot
//     effect with a duration; the card returns as soon as the source leaves
//     (CR 610.3, 610.3c), and if the source has already left before the exile
//     happens, the card isn't exiled at all (610.3a, 610.3b).
//   - "When this enters, exile target creature" + "When this leaves the
//     battlefield, return the exiled card to the battlefield under its
//     owner's control" (Journey to Nowhere, Fiend Hunter): two linked
//     abilities (607.2a); "the exiled card" is the one the first exiled.
//
// The AST path exiled the card and forgot the source, so neither shape
// ever brought the card back (only a few per-card handlers did). Both now
// record the link (the same LinkedExile / ExiledByTimestamp bookkeeping
// ExileLinked uses) and the zone-change chokepoint returns the linked
// cards when the source leaves the battlefield.

// exileLinksToSource reports whether an Exile resolved by src links what
// it exiles to src.
func exileLinksToSource(src *Permanent, e *gameast.Exile) bool {
	if src == nil || src.Card == nil || e == nil {
		return false
	}
	if e.Until == "leaves_battlefield" {
		return true
	}
	return cardReturnsTheExiledCard(src.Card)
}

// cardReturnsTheExiledCard reports whether the card has a leaves-the-
// battlefield trigger returning "the exiled card" (the linked second
// ability of the Journey to Nowhere shape).
func cardReturnsTheExiledCard(c *Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		raw := strings.ToLower(t.Raw)
		if strings.Contains(raw, "leaves the battlefield") && strings.Contains(raw, "return the exiled card") {
			return true
		}
	}
	return false
}

// linkExiledToSource records that card (now in exile) is held by src.
func linkExiledToSource(gs *GameState, src *Permanent, card *Card) {
	if gs == nil || src == nil || card == nil {
		return
	}
	card.ExiledByTimestamp = src.Timestamp
	src.LinkedExile = append(src.LinkedExile, card)
	if card.InstanceID != "" {
		src.ExiledByMe = append(src.ExiledByMe, card.InstanceID)
	}
	if src.LinkageKind == LinkageNone {
		src.LinkageKind = LTBReturn
	}
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	src.Flags[flagLinkedExileReturnOnLeave] = 1
	gs.LogEvent(Event{
		Kind:   "exile_linked_created",
		Seat:   card.Owner,
		Source: src.Card.DisplayName(),
		Details: map[string]interface{}{
			"card":             card.DisplayName(),
			"source_timestamp": src.Timestamp,
			"rule":             "610.3",
		},
	})
}

// flagLinkedExileReturnOnLeave marks a source whose linked exiles the
// zone-change chokepoint returns when it leaves the battlefield.
const flagLinkedExileReturnOnLeave = "linked_exile_return_on_leave"

// cardInExileOf reports whether c is in its owner's exile.
func cardInExileOf(gs *GameState, c *Card) bool {
	if c == nil || c.Owner < 0 || c.Owner >= len(gs.Seats) || gs.Seats[c.Owner] == nil {
		return false
	}
	for _, x := range gs.Seats[c.Owner].Exile {
		if x == c {
			return true
		}
	}
	return false
}
