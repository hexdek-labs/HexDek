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
// duration is true for the "until this leaves the battlefield" shape (the
// return is part of the effect, not a triggered ability of the source).
func linkExiledToSource(gs *GameState, src *Permanent, card *Card, duration bool) {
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
	if duration {
		src.Flags[flagLinkedExileReturnOnLeave] = linkedExileUntilDuration
	} else if src.Flags[flagLinkedExileReturnOnLeave] == 0 {
		src.Flags[flagLinkedExileReturnOnLeave] = linkedExileLinkedAbility
	}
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

// Values of flagLinkedExileReturnOnLeave.
const (
	linkedExileLinkedAbility = 1 // Journey to Nowhere: the source's own leaves trigger returns it
	linkedExileUntilDuration = 2 // Banishing Light: the exile lasts until the source leaves
)

// untilDurationExiles returns the cards src holds under an "until this
// leaves the battlefield" duration (nil for any other source).
func untilDurationExiles(src *Permanent) []*Card {
	if src == nil || src.Flags == nil || src.Flags[flagLinkedExileReturnOnLeave] != linkedExileUntilDuration {
		return nil
	}
	return append([]*Card(nil), src.LinkedExile...)
}

// returnUntilExilesAfterLeave returns cards whose "until this leaves the
// battlefield" source left with its controller's departure from the game
// (CR 800.4a: the source leaves, so the duration ends; CR 610.3, 610.3c:
// the card returns under its owner's control). A card whose owner has
// also left stays for that owner's own sweep. Runs after the elimination
// sweep, never inside it.
func returnUntilExilesAfterLeave(gs *GameState, cards []*Card, srcName string) {
	for _, c := range cards {
		if c == nil || c.Owner < 0 || c.Owner >= len(gs.Seats) {
			continue
		}
		owner := gs.Seats[c.Owner]
		if owner == nil || owner.LeftGame || owner.Lost || !cardInExileOf(gs, c) {
			continue
		}
		c.ExiledByTimestamp = 0
		MoveCard(gs, c, c.Owner, "exile", "battlefield", srcName+"_until_source_left_game")
		gs.LogEvent(Event{
			Kind:   "exile_linked_returned",
			Seat:   c.Owner,
			Source: srcName,
			Amount: 1,
			Details: map[string]interface{}{
				"card":    c.DisplayName(),
				"to_zone": "battlefield",
				"rule":    "800.4a+610.3",
				"reason":  "source_controller_left_game",
			},
		})
	}
}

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
