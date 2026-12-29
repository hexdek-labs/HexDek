package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerMyriadLandscape wires Myriad Landscape:
//
//	This land enters tapped.
//	{T}: Add {C}.
//	{2}, {T}, Sacrifice this land: Search your library for up to two basic
//	land cards that share a land type, put them onto the battlefield tapped,
//	then shuffle.
//
// Not shared: the only card that fetches two basics sharing a type.
func registerMyriadLandscape(r *Registry) {
	onActivation(r, "Myriad Landscape", 2, nil, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		myriadLandscape(gs, p.Controller)
	})
}

func myriadLandscape(gs *gameengine.GameState, seat int) {
	types := []string{"plains", "island", "swamp", "mountain", "forest"}
	count := func(cards []*gameengine.Card, t string) (out []*gameengine.Card) {
		for _, c := range cards {
			if cardIsBasic(c) && cardHasType(c, "land") && cardHasType(c, t) {
				out = append(out, c)
			}
		}
		return
	}
	// The type with two basics left that the seat has fewest of in play.
	var pick []*gameengine.Card
	fewest := 1 << 30
	for _, t := range types {
		found := count(gs.Seats[seat].Library, t)
		if len(found) > 2 {
			found = found[:2]
		}
		have := 0
		for _, q := range gs.Seats[seat].Battlefield {
			if q != nil && q.IsLand() && gs.HasTypeOf(q, t) {
				have++
			}
		}
		if len(found) > len(pick) || len(found) == len(pick) && len(found) > 0 && have < fewest {
			pick, fewest = found, have
		}
	}
	for _, c := range pick {
		enterBattlefieldWithETB(gs, seat, c, true)
	}
	shuffleLibraryPerCard(gs, seat)
}
