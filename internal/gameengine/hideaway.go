package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// hideaway.go — #1276. CR 702.75: "Hideaway N" means "When this permanent
// enters, look at the top N cards of your library. Exile one of them face
// down and put the rest on the bottom of your library in a random order."
//
// ApplyHideaway existed but nothing called it, so Mosswort Bridge,
// Shelldock Isle, Windbrisk Heights, Spinerock Knoll, Howltooth Hollow and
// the newer hideaway cards never hid a card, and their "{X}, {T}: You may
// play the exiled card without paying its mana cost if …" ability, an
// impulse_play node, exiled a random card off the top of the library
// instead.
//
// Now:
//   - both battlefield-entry paths (the cast path and
//     FirePermanentETBTriggers) run ApplyHideawayETB, which hides a card
//     and links it to the permanent (Permanent.HideawayCard);
//   - the play ability grants a free cast of exactly that card for the
//     turn, only while it is still in exile and only when the ability's
//     condition holds. The five land conditions are evaluated; an
//     unrecognised condition grants nothing;
//   - the AI is not offered the play ability while it would do nothing.

// hideawayN returns N for a card with "Hideaway N" (0 when none).
func hideawayN(c *Card) int {
	if c == nil || c.AST == nil {
		return 0
	}
	for _, ab := range c.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok || !strings.EqualFold(strings.TrimSpace(kw.Name), "hideaway") {
			continue
		}
		if len(kw.Args) > 0 {
			if n, ok := asInt(kw.Args[0]); ok && n > 0 {
				return n
			}
		}
		return 4 // CR 702.75b: older printings mean Hideaway 4
	}
	return 0
}

// ApplyHideawayETB runs the hideaway trigger for an entering permanent.
func ApplyHideawayETB(gs *GameState, perm *Permanent) {
	if perm == nil || perm.HideawayCard != nil {
		return
	}
	if n := hideawayN(perm.Card); n > 0 {
		ApplyHideaway(gs, perm, n)
	}
}

// hideawayPick: the card worth hiding — the most expensive nonland card
// (it is played for free), else the first card.
func hideawayPick(cards []*Card) *Card {
	var best *Card
	for _, c := range cards {
		if c == nil || cardHasType(c, "land") {
			continue
		}
		if best == nil || c.CMC > best.CMC {
			best = c
		}
	}
	if best == nil && len(cards) > 0 {
		best = cards[0]
	}
	return best
}

// isHideawayPlay: the activated ability is a hideaway card's "play the
// exiled card" ability.
func isHideawayPlay(perm *Permanent, act *gameast.Activated) (string, bool) {
	if perm == nil || act == nil || hideawayN(perm.Card) == 0 {
		return "", false
	}
	m, ok := act.Effect.(*gameast.ModificationEffect)
	if !ok || m.ModKind != "impulse_play" {
		return "", false
	}
	text := strings.ToLower(modArgString(m.Args, 0))
	if !strings.Contains(text, "the exiled card") {
		return "", false
	}
	return text, true
}

// hideawayCardInExile: the linked card is still in its owner's exile.
func hideawayCardInExile(gs *GameState, perm *Permanent) bool {
	c := perm.HideawayCard
	if gs == nil || c == nil || c.Owner < 0 || c.Owner >= len(gs.Seats) || gs.Seats[c.Owner] == nil {
		return false
	}
	for _, e := range gs.Seats[c.Owner].Exile {
		if e == c {
			return true
		}
	}
	return false
}

// hideawayConditionMet evaluates the "if …" tail of a hideaway play
// ability. known=false for a condition this does not recognise.
func hideawayConditionMet(gs *GameState, seat int, text string) (met, known bool) {
	i := strings.LastIndex(text, " if ")
	if i < 0 {
		return true, true // no condition printed
	}
	cond := strings.TrimSuffix(strings.TrimSpace(text[i+4:]), ".")
	s := gs.Seats[seat]
	switch {
	case strings.HasPrefix(cond, "creatures you control have total power 10 or greater"):
		total := 0
		for _, p := range s.Battlefield {
			if p != nil && p.IsCreature() {
				total += p.Power()
			}
		}
		return total >= 10, true
	case strings.HasPrefix(cond, "a library has twenty or fewer cards in it"):
		for _, o := range gs.Seats {
			if o != nil && !o.Lost && len(o.Library) <= 20 {
				return true, true
			}
		}
		return false, true
	case strings.HasPrefix(cond, "each player has no cards in hand"):
		for _, o := range gs.Seats {
			if o != nil && !o.Lost && len(o.Hand) > 0 {
				return false, true
			}
		}
		return true, true
	case strings.HasPrefix(cond, "an opponent was dealt 7 or more damage this turn"):
		for _, o := range gs.Opponents(seat) {
			if gs.Seats[o] != nil && gs.Seats[o].Turn.DamageReceived >= 7 {
				return true, true
			}
		}
		return false, true
	case strings.HasPrefix(cond, "you attacked with three or more creatures this turn"):
		return s.Flags != nil && s.Flags[flagAttackersThisTurn] >= 3, true
	}
	return false, false
}

const flagAttackersThisTurn = "attackers_declared_this_turn"

// HideawayPlayUseful is false for a hideaway play ability that would do
// nothing right now (no hidden card left, or its condition fails), so the
// AI is not offered it.
func HideawayPlayUseful(gs *GameState, perm *Permanent, idx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil || idx < 0 || idx >= len(perm.Card.AST.Abilities) {
		return true
	}
	act, ok := perm.Card.AST.Abilities[idx].(*gameast.Activated)
	if !ok {
		return true
	}
	text, ok := isHideawayPlay(perm, act)
	if !ok {
		return true
	}
	if !hideawayCardInExile(gs, perm) {
		return false
	}
	met, known := hideawayConditionMet(gs, perm.Controller, text)
	return known && met
}

// resolveHideawayPlay handles the impulse_play arm for a hideaway source.
// Returns false when src is not a hideaway permanent (the caller falls
// through to the generic impulse arm).
func resolveHideawayPlay(gs *GameState, src *Permanent, text string) bool {
	if src == nil || hideawayN(src.Card) == 0 || !strings.Contains(text, "the exiled card") {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || !hideawayCardInExile(gs, src) {
		return true
	}
	if met, known := hideawayConditionMet(gs, seat, text); !known || !met {
		gs.LogEvent(Event{
			Kind: "hideaway_play_condition_failed", Seat: seat, Source: sourceName(src),
			Details: map[string]interface{}{"condition_known": known},
		})
		return true
	}
	c := src.HideawayCard
	c.FaceDown = false
	perm := &ZoneCastPermission{
		Zone:              ZoneExile,
		Keyword:           "hideaway",
		ManaCost:          0,
		RequireController: seat,
		SourceName:        sourceName(src),
		Duration:          "until_end_of_turn",
		GrantTurn:         gs.Turn,
		SourceTimestamp:   src.Timestamp,
	}
	RegisterZoneCastGrant(gs, c, perm)
	// The card is played as the ability resolves (CR 608.2g): a nonland
	// card is cast now, for free. (A land keeps the permission, since
	// playing it uses a land drop.)
	if !cardHasType(c, "land") {
		defer func() {
			if _, err := CastFromZone(gs, seat, c, ZoneExile, perm, nil); err == nil {
				src.HideawayCard = nil
			}
		}()
	}
	gs.LogEvent(Event{
		Kind: "permission_granted", Seat: seat, Source: sourceName(src), Amount: 1,
		Details: map[string]interface{}{"permission": "play_hideaway_card", "card": c.DisplayName(), "free": true, "rule": "702.75"},
	})
	return true
}

// HideawayPlayCard returns the hidden card a hideaway play ability would
// grant right now, or nil (not a hideaway play, or it would do nothing).
func HideawayPlayCard(gs *GameState, perm *Permanent, idx int) *Card {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil || idx < 0 || idx >= len(perm.Card.AST.Abilities) {
		return nil
	}
	act, ok := perm.Card.AST.Abilities[idx].(*gameast.Activated)
	if !ok {
		return nil
	}
	if _, ok := isHideawayPlay(perm, act); !ok || !HideawayPlayUseful(gs, perm, idx) {
		return nil
	}
	return perm.HideawayCard
}
