package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTheAncientOne wires The Ancient One.
//
// Oracle text:
//
//	{U}{B}
//	Legendary Creature — Spirit God
//	Descend 8 — The Ancient One can't attack or block unless there are
//	  eight or more permanent cards in your graveyard.
//	{2}{U}{B}: Draw a card, then discard a card. When you discard a card
//	  this way, target player mills cards equal to its mana value.
//
// Implementation (R49 stub port — batch A):
//   - Descend 8 attack/block restriction: enforced live by the engine
//     from the printed static (self_combat_restriction.go). The ETB,
//     upkeep, combat_begin and end_step hooks only record the gate state.
//   - Activated ability: {2}{U}{B} loot, then trigger a targeted mill
//     for the discarded card's mana value.
func registerTheAncientOne(r *Registry) {
	r.OnETB("The Ancient One", theAncientOneETB)
	r.OnStateHook("The Ancient One", "upkeep_controller", theAncientOneRefreshRestriction)
	r.OnStateHook("The Ancient One", "combat_begin", theAncientOneRefreshRestriction)
	r.OnStateHook("The Ancient One", "end_step", theAncientOneRefreshRestriction)
	r.OnActivated("The Ancient One", theAncientOneActivated)
	// The handler is the whole {2}{U}{B} ability (loot + the mill trigger);
	// without this the parsed draw-then-discard ran too and one activation
	// looted twice (tape r3 g204 #526-#534).
	r.OwnsActivatedEffect("The Ancient One")
}

func theAncientOneETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	theAncientOneApplyDescendGate(gs, perm)
	emit(gs, "the_ancient_one_etb", perm.Card.DisplayName(), map[string]interface{}{
		"seat":            perm.Controller,
		"yard_perm_cards": theAncientOnePermanentCardsInYard(gs, perm.Controller),
	})
}

func theAncientOneRefreshRestriction(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	theAncientOneApplyDescendGate(gs, perm)
}

// theAncientOneApplyDescendGate records whether Descend 8 currently
// restricts it. The restriction itself is enforced live by the engine from
// the printed static (self_combat_restriction.go); the old cant_attack /
// cant_block flags went stale between refreshes, and cant_attack was never
// read, so it attacked with three permanent cards in the graveyard (#1399).
func theAncientOneApplyDescendGate(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	if theAncientOnePermanentCardsInYard(gs, perm.Controller) >= 8 {
		perm.Flags["descend_8_attack_block_restriction"] = 0
		return
	}
	perm.Flags["descend_8_attack_block_restriction"] = 1
}

func theAncientOnePermanentCardsInYard(gs *gameengine.GameState, seat int) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) {
		return 0
	}
	s := gs.Seats[seat]
	if s == nil {
		return 0
	}
	n := 0
	for _, c := range s.Graveyard {
		if c == nil {
			continue
		}
		if cardHasType(c, "creature") || cardHasType(c, "artifact") ||
			cardHasType(c, "enchantment") || cardHasType(c, "land") ||
			cardHasType(c, "planeswalker") || cardHasType(c, "battle") {
			n++
		}
	}
	return n
}

func theAncientOneActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "the_ancient_one_loot_mill"
	if gs == nil || src == nil {
		return
	}
	seat := gs.Seats[src.Controller]
	if seat == nil {
		return
	}
	defer gameengine.EndTriggerBatch(gs, gameengine.BeginTriggerBatch(gs))

	drew := drawOne(gs, src.Controller, src.Card.DisplayName())
	details := map[string]interface{}{
		"seat": src.Controller,
		"drew": theAncientOneCardName(drew),
	}
	if len(seat.Hand) > 0 && seat.Hand[0] != nil {
		discarded := seat.Hand[0]
		manaValue := discarded.EffectiveCMC()
		gameengine.DiscardCard(gs, discarded, src.Controller)
		details["discarded"] = discarded.DisplayName()
		details["discarded_mv"] = manaValue
		gameengine.PushTriggeredAbility(gs, src, &gameast.Mill{
			Count:  *gameast.NumInt(manaValue),
			Target: gameast.Filter{Base: "player", Targeted: true},
		})
	}
	emit(gs, slug, src.Card.DisplayName(), details)
}

func theAncientOneCardName(c *gameengine.Card) string {
	if c == nil {
		return ""
	}
	return c.DisplayName()
}
