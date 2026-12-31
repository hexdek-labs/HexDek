package gameengine

import (
	"regexp"
	"strings"
)

// residual_others_copy_token.go — Fractured Identity: "Exile target
// nonland permanent. Each player other than its controller creates a token
// that's a copy of it." The second sentence was unresolved text. "It" is
// the permanent the spell exiled, as it last existed (CR 608.2h); every
// other player still in the game gets a token copy (CR 707.2).

var reResOthersCopyToken = regexp.MustCompile(`^each (?:player|opponent) other than its controller creates a token that's a copy of it$`)

func resolveOthersCopyTokenText(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if gs == nil || !reResOthersCopyToken.MatchString(low) || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	var subject *Permanent
	if it != nil {
		for _, t := range it.Targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent.Card != nil {
				subject = t.Permanent
				break
			}
		}
	}
	if subject == nil {
		return false
	}
	card := subject.Card
	if subject.OriginalCard != nil && subject.Card == nil {
		card = subject.OriginalCard
	}
	made := 0
	for seat := range gs.Seats {
		if seat == subject.Controller || SeatHasLeftGame(gs, seat) {
			continue
		}
		if mintTokenCopyOfCard(gs, src, card, seat, false) != nil {
			made++
		}
	}
	reportEffectOutcome(gs, made > 0)
	return true
}
