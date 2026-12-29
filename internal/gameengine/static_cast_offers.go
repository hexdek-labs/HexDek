package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// static_cast_offers.go — static "you may cast ... from your graveyard / the top
// of your library" permissions. The parser recognises them but nothing turned
// them into something the turn driver can offer. RefreshStaticCastOffers
// recomputes them each time the driver lists its options, so a permission
// never outlives the condition it depends on.

const staticOfferPrefix = "static_offer:"

// PermanentCardTypes are the types Muldrotha hands out one use a turn for.
var PermanentCardTypes = []string{"creature", "artifact", "enchantment", "planeswalker", "battle"}

// RefreshStaticCastOffers drops seatIdx's previous static offers and registers
// the ones that hold now.
func RefreshStaticCastOffers(gs *GameState, seatIdx int) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return
	}
	for c, g := range gs.ZoneCastGrants {
		if g != nil && g.RequireController == seatIdx && strings.HasPrefix(g.Keyword, staticOfferPrefix) {
			delete(gs.ZoneCastGrants, c)
		}
	}
	if gs.Active != seatIdx {
		return
	}
	seat := gs.Seats[seatIdx]
	offer := func(c *Card, src *Permanent, kind, zone string, add []*AdditionalCost) *ZoneCastPermission {
		if GetZoneCastGrant(gs, c) != nil {
			return nil
		}
		g := &ZoneCastPermission{
			Zone: zone, Keyword: staticOfferPrefix + kind, ManaCost: -1, AdditionalCosts: add,
			RequireController: seatIdx, Duration: "until_end_of_turn", GrantTurn: gs.Turn,
		}
		if src != nil {
			g.SourceName, g.SourceTimestamp, g.Duration = src.Card.DisplayName(), src.Timestamp, "while_source_on_bf"
		}
		RegisterZoneCastGrant(gs, c, g)
		return g
	}
	for _, p := range append([]*Permanent(nil), seat.Battlefield...) {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || gs.HasLostAllAbilities(p) {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil {
				continue
			}
			raw := strings.ToLower(st.Raw)
			switch kind := st.Modification.ModKind; {
			case kind == "muldrotha":
				for _, c := range seat.Graveyard {
					for _, t := range PermanentCardTypes {
						if cardHasType(c, t) && !slotUsed(gs, p, t) {
							if g := offer(c, p, kind, ZoneGraveyard, nil); g != nil {
								g.OncePerTurnPerSource, g.UseSlot = true, t
							}
							break
						}
					}
				}
			case kind == "once_per_turn_may" && strings.Contains(raw, "cast a creature spell from your graveyard by exiling three other cards"):
				if len(seat.Graveyard) < 4 {
					continue
				}
				for _, c := range seat.Graveyard {
					if cardHasType(c, "creature") {
						if g := offer(c, p, "kotis", ZoneGraveyard, []*AdditionalCost{exileWorstFromGraveyard(3)}); g != nil {
							g.OncePerTurnPerSource = true
						}
					}
				}
			case kind == "parsed_tail" && strings.Contains(raw, "from among cards in your graveyard that were put there from anywhere other than the battlefield this turn"):
				for _, c := range seat.Graveyard {
					if cardHasType(c, "creature") && c.graveyardNotFromPlayTurn == gs.Turn+1 {
						if g := offer(c, p, "banon", ZoneGraveyard, nil); g != nil {
							g.OncePerTurnPerSource = true
						}
					}
				}
			case kind == "custom" && len(st.Modification.Args) > 0 && st.Modification.Args[0] == "realmwalker_cast_chosen_type_from_top":
				if len(seat.Library) > 0 && cardHasType(seat.Library[0], "creature") &&
					cardIsCreatureType(seat.Library[0]) && cardSharesType(seat.Library[0], realmwalkerType(gs, p)) {
					offer(seat.Library[0], p, "top_of_library", ZoneLibrary, nil)
				}
			}
		}
	}
	for _, c := range seat.Graveyard {
		if c == nil || c.AST == nil {
			continue
		}
		for _, ab := range c.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if ok && st.Modification != nil && st.Modification.ModKind == "cast_from_gy" &&
				strings.Contains(strings.ToLower(modArgString(st.Modification.Args, 0)), "as long as you control a zombie") &&
				controlsType(gs, seatIdx, "zombie") {
				offer(c, nil, "self", ZoneGraveyard, nil)
			}
		}
	}
}

func slotUsed(gs *GameState, p *Permanent, slot string) bool {
	return p.Flags != nil && p.Flags[permanentOncePerTurnCastFlag+slot] == gs.Turn && gs.Turn != 0
}

func controlsType(gs *GameState, seat int, t string) bool {
	for _, q := range gs.Seats[seat].Battlefield {
		if q != nil && !q.PhasedOut && gs.HasTypeOf(q, t) {
			return true
		}
	}
	return false
}

func cardSharesType(c *Card, t string) bool {
	return t != "" && (cardHasType(c, t) || cardHasKeywordAST(c, "changeling"))
}

func cardHasKeywordAST(c *Card, name string) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, name) {
			return true
		}
	}
	return false
}

// realmwalkerType is the creature type chosen as Realmwalker entered: the one
// most common among the owner's cards.
func realmwalkerType(gs *GameState, p *Permanent) string {
	if p.ChosenCreatureType == "" {
		p.ChosenCreatureType = ChooseCreatureTypeForSeat(gs, p.Controller)
	}
	return p.ChosenCreatureType
}

// exileWorstFromGraveyard is "by exiling N other cards from your graveyard":
// the spell being cast has already left the graveyard, lands go first, then
// the cheapest cards.
func exileWorstFromGraveyard(n int) *AdditionalCost {
	return &AdditionalCost{
		Kind: AddCostKindExile, Label: "exile other cards from your graveyard",
		CanPayFn: func(gs *GameState, seat int) bool { return len(gs.Seats[seat].Graveyard) >= n },
		PayFn: func(gs *GameState, seat int) bool {
			if len(gs.Seats[seat].Graveyard) < n {
				return false
			}
			ExileWorstGraveyardCards(gs, seat, n)
			return true
		},
	}
}

// ExileWorstGraveyardCards exiles the n least valuable cards of seat's
// graveyard: creatures are kept longest.
func ExileWorstGraveyardCards(gs *GameState, seat, n int) {
	for ; n > 0; n-- {
		worst := worstGraveyardCard(gs.Seats[seat])
		if worst == nil {
			return
		}
		MoveCard(gs, worst, seat, "graveyard", "exile", "cost")
	}
}

// GraveyardLandPermit returns the permanent that lets seat play a land from
// its graveyard now, and whether that use is limited to one a turn.
func GraveyardLandPermit(gs *GameState, seatIdx int) (src *Permanent, once bool) {
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || gs.HasLostAllAbilities(p) {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil {
				continue
			}
			if st.Modification.ModKind == "play_lands_from_zone" && modArgString(st.Modification.Args, 0) == "graveyard" {
				return p, false
			}
			if st.Modification.ModKind == "muldrotha" && !slotUsed(gs, p, "land") {
				src, once = p, true
			}
		}
	}
	return src, once
}

// UseGraveyardLandPermit spends a once-a-turn land permission and reports the
// land leaving the graveyard.
func UseGraveyardLandPermit(gs *GameState, seatIdx int, src *Permanent, once bool, land *Card) {
	if once && src != nil {
		if src.Flags == nil {
			src.Flags = map[string]int{}
		}
		src.Flags[permanentOncePerTurnCastFlag+"land"] = gs.Turn
	}
	noteLeftGraveyard(gs, seatIdx, land, "battlefield", "play_land")
}

// noteLeftGraveyard fires the "leaves your graveyard" triggers for moves that
// don't go through MoveCard (casting, reanimating, undying, playing a land).
func noteLeftGraveyard(gs *GameState, ownerSeat int, card *Card, dest, reason string) {
	FireCardTrigger(gs, "graveyard_leave", map[string]interface{}{
		"card": card, "seat": ownerSeat, "from_zone": "graveyard", "to_zone": dest, "reason": reason,
	})
	fireLeaveGraveyardTriggers(gs, ownerSeat, card)
}

// EnteredFromGraveyard reports whether p was put onto the battlefield from a
// graveyard (cards cast from one carry their cast zone instead).
func EnteredFromGraveyard(p *Permanent) bool {
	return p != nil && p.Flags["entered_from_graveyard"] > 0
}

// worstGraveyardCard is the card seat misses least: lands, then cheap
// noncreatures, creatures last. Ties go to the most recent card.
func worstGraveyardCard(seat *Seat) *Card {
	worth := func(c *Card) int {
		switch {
		case cardHasType(c, "land"):
			return 0
		case cardHasType(c, "creature"):
			return manaCostOf(c) + 20
		}
		return manaCostOf(c)
	}
	var worst *Card
	for _, c := range seat.Graveyard {
		if c != nil && (worst == nil || worth(c) <= worth(worst)) {
			worst = c
		}
	}
	return worst
}
