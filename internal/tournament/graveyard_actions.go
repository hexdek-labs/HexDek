package tournament

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// graveyard_actions.go: main-phase actions from the graveyard that the engine
// supports but the turn driver never offered: playing a land, "return this
// card from your graveyard" and encore.

func keywordManaArg(c *gameengine.Card, name string) string {
	if c.AST == nil {
		return ""
	}
	for _, ab := range c.AST.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, name) && len(k.Args) > 0 {
			if s, ok := k.Args[0].(string); ok && strings.HasPrefix(strings.TrimSpace(s), "{") {
				return strings.ToUpper(strings.TrimSpace(s))
			}
		}
	}
	return ""
}

// tryPlayGraveyardLand plays a land from the graveyard when the hand has none
// and a permanent allows it (Conduit of Worlds, Muldrotha).
func tryPlayGraveyardLand(gs *gameengine.GameState, seatIdx int) bool {
	seat := gs.Seats[seatIdx]
	src, once := gameengine.GraveyardLandPermit(gs, seatIdx)
	if src == nil || seat.Hat == nil {
		return false
	}
	var lands []*gameengine.Card
	for _, c := range seat.Graveyard {
		if c != nil && containsType(c.Types, "land") && !containsType(c.Types, "//") {
			lands = append(lands, c)
		}
	}
	if len(lands) == 0 {
		return false
	}
	chosen := seat.Hat.ChooseLandToPlay(gs, seatIdx, lands)
	if chosen == nil || !removeCard(&seat.Graveyard, chosen) {
		return false
	}
	seat.Hand = append(seat.Hand, chosen)
	if !putLandOntoBattlefield(gs, seatIdx, chosen) {
		removeCard(&seat.Hand, chosen)
		seat.Graveyard = append(seat.Graveyard, chosen)
		return false
	}
	gameengine.UseGraveyardLandPermit(gs, seatIdx, src, once, chosen)
	return true
}

// runGraveyardAbilities uses leftover mana on "return this card from your
// graveyard" abilities and on encore.
func runGraveyardAbilities(gs *gameengine.GameState, seatIdx int, precombat bool) {
	seat := gs.Seats[seatIdx]
	for _, c := range append([]*gameengine.Card(nil), seat.Graveyard...) {
		if c == nil || c.AST == nil || c.Owner != seatIdx {
			continue
		}
		if cost := keywordManaArg(c, "encore"); cost != "" && precombat && payManaString(gs, seat, cost, c, true) {
			gameengine.ActivateEncore(gs, seatIdx, c, gameengine.ManaStringCMC(cost))
			gameengine.StateBasedActions(gs)
			continue
		}
		for _, ab := range c.AST.Abilities {
			act, ok := ab.(*gameast.Activated)
			if !ok {
				continue
			}
			dest := selfReturnDestination(act.Effect)
			if dest == "" {
				continue
			}
			cost := ""
			if act.Cost.Mana != nil {
				cost = manaSymbolsString(act.Cost.Mana)
			}
			if !payManaString(gs, seat, cost, c, true) || !payLandCost(gs, seat, act, false) {
				continue
			}
			payManaString(gs, seat, cost, c, false)
			payLandCost(gs, seat, act, true)
			gs.LogEvent(gameengine.Event{Kind: "graveyard_ability", Seat: seatIdx, Source: c.DisplayName(),
				Details: map[string]interface{}{"to": dest, "rule": "602.2"}})
			if dest == "hand" {
				gameengine.MoveCard(gs, c, seatIdx, "graveyard", "hand", "graveyard_ability")
			} else {
				gameengine.ReanimateCardUnderControl(gs, c, seatIdx, seatIdx, dest == "battlefield_tapped", c.DisplayName())
			}
			gameengine.DrainStack(gs)
			gameengine.StateBasedActions(gs)
			if gs.CheckEnd() || !seatCanAct(seat) {
				return
			}
			break
		}
	}
}

func selfReturnDestination(e gameast.Effect) string {
	switch x := e.(type) {
	case *gameast.Reanimate:
		if x.Query.Base == "self" && x.FromZone == "your_graveyard" {
			return x.Destination
		}
	case *gameast.Recurse:
		if x.Query.Base == "self" && x.FromZone == "your_graveyard" {
			return "hand"
		}
	}
	return ""
}

func manaSymbolsString(m *gameast.ManaCost) string {
	var b strings.Builder
	for _, s := range m.Symbols {
		if s.Generic > 0 {
			fmt.Fprintf(&b, "{%d}", s.Generic)
		}
		for _, c := range s.Color {
			b.WriteString("{" + strings.ToUpper(c) + "}")
		}
	}
	return b.String()
}

func payManaString(gs *gameengine.GameState, seat *gameengine.Seat, cost string, c *gameengine.Card, dry bool) bool {
	n := 0
	if cost != "" {
		n = gameengine.ManaStringCMC(cost)
	}
	gameengine.EnsureTypedPool(seat)
	if seat.Mana.Total() < n || !gameengine.CanSupplyColoredPipsForCost(seat.Mana, cost) {
		return false
	}
	return dry || gameengine.PayGenericCost(gs, seat, n, "", "graveyard_ability", c.DisplayName())
}

// payLandCost handles the two land costs these abilities print: return two
// lands to hand (Multani) and sacrifice a Swamp and a Forest (Jarad). The seat
// keeps at least five lands. With pay false it only checks.
func payLandCost(gs *gameengine.GameState, seat *gameengine.Seat, act *gameast.Activated, pay bool) bool {
	raw := strings.ToLower(act.Raw)
	var lands []*gameengine.Permanent
	for _, p := range seat.Battlefield {
		if p != nil && p.IsLand() && !p.IsCreature() {
			lands = append(lands, p)
		}
	}
	sort.SliceStable(lands, func(i, j int) bool { return lands[i].Tapped && !lands[j].Tapped })
	switch {
	case strings.Contains(raw, "return two lands you control to their owner's hand"):
		if len(lands) < 7 {
			return false
		}
		if pay {
			gameengine.BouncePermanent(gs, lands[0], nil, "hand")
			gameengine.BouncePermanent(gs, lands[1], nil, "hand")
		}
		return true
	case strings.Contains(raw, "sacrifice a swamp and a forest"):
		var s, f *gameengine.Permanent
		for _, l := range lands {
			if s == nil && gs.HasTypeOf(l, "swamp") {
				s = l
			} else if f == nil && gs.HasTypeOf(l, "forest") {
				f = l
			}
		}
		if s == nil || f == nil || len(lands) < 7 {
			return false
		}
		if pay {
			gameengine.SacrificePermanent(gs, s, "cost")
			gameengine.SacrificePermanent(gs, f, "cost")
		}
		return true
	}
	return act.Cost.Sacrifice == nil && len(act.Cost.Extra) == 0
}
