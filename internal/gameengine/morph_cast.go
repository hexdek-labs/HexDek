package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// morph_cast.go — CR 702.37 Morph and Megamorph.
//
//	"You may cast this card as a 2/2 face-down creature with no text, no
//	name, no subtypes, and no mana cost by paying {3} rather than paying
//	its mana cost." (702.37a, cast per 702.37c) "Any time you have
//	priority, you may turn a face-down permanent you control with a
//	morph ability face up" by paying its morph cost, a special action
//	(702.37e, 116.2b). Megamorph: it gets a +1/+1 counter as it is
//	turned face up (702.37b).
//
// The engine had the face-down overlay (facedown_template.go), the
// disguise cast and the turned-face-up triggers, but no way to cast a
// morph card face down or to turn one up for its morph cost, so morph
// cards could only be cast face up.

// MorphFaceDownCost is the alternative cost of a face-down morph spell.
const MorphFaceDownCost = 3

// morphKeyword returns the card's morph or megamorph keyword.
func morphKeyword(card *Card) (kw *gameast.Keyword, mega bool) {
	if card == nil || card.AST == nil {
		return nil, false
	}
	for _, ab := range card.AST.Abilities {
		k, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k.Name)) {
		case "morph":
			return k, false
		case "megamorph":
			return k, true
		}
	}
	return nil, false
}

// HasMorph reports whether the card has morph or megamorph.
func HasMorph(card *Card) bool {
	kw, _ := morphKeyword(card)
	return kw != nil
}

// MorphCostString is the printed morph / megamorph cost ("{2}{W}{W}"), or
// "" when the keyword carries no mana cost.
func MorphCostString(card *Card) string {
	kw, _ := morphKeyword(card)
	if kw == nil || len(kw.Args) == 0 {
		return ""
	}
	s, _ := kw.Args[0].(string)
	if !strings.HasPrefix(strings.TrimSpace(s), "{") {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(s))
}

// CastMorphFaceDown casts card from seatIdx's hand face down for {3}
// (CR 702.37a, 702.37c). A face-down spell is a 2/2 creature spell with no
// abilities, so it is cast at sorcery speed. Like the disguise cast it
// resolves at once into the face-down permanent.
func CastMorphFaceDown(gs *GameState, seatIdx int, card *Card) (*Permanent, error) {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return nil, &CastError{Reason: "invalid"}
	}
	if !HasMorph(card) {
		return nil, &CastError{Reason: "no_morph_keyword"}
	}
	if !sorceryTimingNow(gs, seatIdx) {
		return nil, &CastError{Reason: "sorcery_speed_timing"}
	}
	seat := gs.Seats[seatIdx]
	handIdx := -1
	for i, c := range seat.Hand {
		if c == card {
			handIdx = i
			break
		}
	}
	if handIdx < 0 {
		return nil, &CastError{Reason: "not_in_hand"}
	}
	if EnsureTypedPool(seat).Total() < MorphFaceDownCost {
		return nil, &CastError{Reason: "insufficient_mana"}
	}
	if !PayGenericCost(gs, seat, MorphFaceDownCost, "morph", "cast_face_down", card.DisplayName()) {
		seat.ManaPool -= MorphFaceDownCost
		SyncManaAfterSpend(seat)
	}
	seat.Hand = append(seat.Hand[:handIdx], seat.Hand[handIdx+1:]...)
	IncrementCastCount(gs, seatIdx)
	card.FaceDown = true
	perm := &Permanent{
		Card:          card,
		Controller:    seatIdx,
		Owner:         card.Owner,
		SummoningSick: true,
		Timestamp:     gs.NextTimestamp(),
		Counters:      map[string]int{},
	}
	makeFaceDown(gs, perm, "morph", faceDownOpts{Markers: []string{"face_down", "morph_creature"}})
	seat.Battlefield = append(seat.Battlefield, perm)
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind: "cast_face_down", Seat: seatIdx, Source: "face-down morph creature", Amount: MorphFaceDownCost,
		Details: map[string]interface{}{"alt_cost": "morph", "rule": "702.37c"},
	})
	RegisterReplacementsForPermanent(gs, perm)
	FirePermanentETBTriggers(gs, perm)
	return perm, nil
}

// TurnFaceUpMorph turns a face-down morph permanent face up by paying its
// morph cost (a special action, CR 702.37e). Megamorph puts a +1/+1
// counter on it (702.37b). False when it is not a face-down morph
// permanent or the cost cannot be paid.
func TurnFaceUpMorph(gs *GameState, perm *Permanent) bool {
	if gs == nil || perm == nil || perm.Card == nil || !IsFaceDown(perm) || !HasMorph(perm.Card) {
		return false
	}
	if perm.Controller < 0 || perm.Controller >= len(gs.Seats) || gs.Seats[perm.Controller] == nil {
		return false
	}
	seat := gs.Seats[perm.Controller]
	if cost := MorphCostString(perm.Card); cost != "" {
		if !FundAndPayManaCost(gs, seat, cost, "turn_face_up", perm.Card.DisplayName()) {
			return false
		}
	}
	_, mega := morphKeyword(perm.Card)
	delete(perm.Flags, "face_down")
	delete(perm.Flags, "morph_creature")
	if !TurnFaceUp(gs, perm, "morph") {
		return false
	}
	if mega {
		PutCountersTriggered(gs, perm, "+1/+1", 1, perm)
	}
	return true
}
