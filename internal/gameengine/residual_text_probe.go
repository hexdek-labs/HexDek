package gameengine

import (
	"math/rand"
)

// residual_text_probe.go — offline coverage probe for the corpus census
// (cmd/hexdek-census). The parser leaves clauses it could not type as
// parsed_effect_residual / untyped_effect / parsed_tail text, and
// resolveResidualByText claims some of them at resolution time by text
// match. Counting every residual node as "unresolved" would overstate the
// gap, so the census asks the same matcher the engine uses.
//
// ProbeResidualText runs resolveResidualByText once against a throwaway
// 4-seat game (each seat has a creature, a land and an artifact, plus a
// hand, a library and a graveyard) and reports whether the matcher
// claimed the text. It is never called during a game: nothing here is
// loaded or checked per game. A matcher that panics on the synthetic
// board counts as not claimed.
func ProbeResidualText(raw string) (claimed bool) {
	defer func() {
		if r := recover(); r != nil {
			claimed = false
		}
	}()
	gs := NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Phase, gs.Step = "precombat_main", "main"
	var src *Permanent
	for seat := 0; seat < 4; seat++ {
		s := gs.Seats[seat]
		s.Life = 40
		for i := 0; i < 5; i++ {
			s.Library = append(s.Library, probeCard(seat, "creature"))
			s.Hand = append(s.Hand, probeCard(seat, "creature"))
			s.Graveyard = append(s.Graveyard, probeCard(seat, "creature"))
		}
		for _, typ := range []string{"creature", "land", "artifact"} {
			p := &Permanent{
				Card:       probeCard(seat, typ),
				Controller: seat,
				Owner:      seat,
				Timestamp:  gs.NextTimestamp(),
				Counters:   map[string]int{},
				Flags:      map[string]int{},
			}
			s.Battlefield = append(s.Battlefield, p)
			if seat == 0 && src == nil {
				src = p
			}
		}
	}
	return resolveResidualByText(gs, src, raw)
}

func probeCard(seat int, typ string) *Card {
	return &Card{Name: "Probe " + typ, Owner: seat, Types: []string{typ}, BasePower: 2, BaseToughness: 2}
}
