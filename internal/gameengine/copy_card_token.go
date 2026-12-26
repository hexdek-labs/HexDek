package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// copy_card_token.go — "create a token that's a copy of that card / the
// exiled card" when the copied object is a CARD in exile or a graveyard,
// not a permanent (Tamiyo, Compleated Sage's -X; Soul Foundry, Prototype
// Portal and other imprint copiers; Mardu Siegebreaker's linked exile).
//
// copyPermanentSource only finds permanents, so these copied nothing. A
// token copy of a card uses the card's copiable values (CR 707.2): its
// printed characteristics, which MintTokenAsCopyOf takes from the Card.

// copyCardSource returns the card a back-referencing token copy names:
// the card an earlier part of this resolution moved to exile or a
// graveyard ("exile target ... card from your graveyard. Create a token
// that's a copy of that card"), else the card the source has exiled and
// linked to itself (imprint, "exile ... until ~ leaves the battlefield").
func copyCardSource(gs *GameState, src *Permanent, e *gameast.CopyPermanent) *Card {
	if gs == nil || e == nil {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(e.Target.Base)) {
	case "that", "the", "it", "that card", "the exiled card":
	default:
		return nil
	}
	if ch := currentChain(gs); ch != nil {
		for i := len(ch.objects) - 1; i >= 0; i-- {
			c := ch.objects[i].card
			if c == nil || ch.objects[i].perm != nil {
				continue
			}
			if cardInExileOrGraveyard(gs, c) {
				return c
			}
			break
		}
	}
	if src != nil {
		for i := len(src.LinkedExile) - 1; i >= 0; i-- {
			if c := src.LinkedExile[i]; c != nil && cardInExileOrGraveyard(gs, c) {
				return c
			}
		}
	}
	return nil
}

func cardInExileOrGraveyard(gs *GameState, c *Card) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, x := range s.Exile {
			if x == c {
				return true
			}
		}
		for _, x := range s.Graveyard {
			if x == c {
				return true
			}
		}
	}
	return false
}

// mintTokenCopyOfCard puts a token that is a copy of card onto the
// battlefield under controller's control and returns it.
func mintTokenCopyOfCard(gs *GameState, src *Permanent, card *Card, controller int, tapped bool) *Permanent {
	if gs == nil || card == nil || controller < 0 || controller >= len(gs.Seats) || gs.Seats[controller] == nil {
		return nil
	}
	if SeatHasLeftGame(gs, controller) {
		return nil
	}
	tok := MintTokenAsCopyOf(gs, card, controller, currentMintEnablerID(gs))
	if tok == nil {
		tok = card.DeepCopy()
		tok.Owner = controller
	}
	hasToken := false
	for _, t := range tok.Types {
		if t == "token" {
			hasToken = true
			break
		}
	}
	if !hasToken {
		tok.Types = append([]string{"token"}, tok.Types...)
	}
	p := &Permanent{
		Card:          tok,
		Controller:    controller,
		Owner:         controller,
		Tapped:        tapped,
		SummoningSick: true,
		Timestamp:     gs.NextTimestamp(),
		Counters:      map[string]int{},
		Flags:         map[string]int{},
	}
	gs.Seats[controller].Battlefield = append(gs.Seats[controller].Battlefield, p)
	RegisterReplacementsForPermanent(gs, p)
	FirePermanentETBTriggers(gs, p)
	gs.LogEvent(Event{
		Kind:   "create_token_copy",
		Seat:   controller,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"copy_of": card.DisplayName(),
			"rule":    "707.2",
		},
	})
	return p
}
