package gameengine

import "strings"

// goad_indefinite.go — goads without an end turn ("for as long as ...", "that
// creature is also goaded"), and "can't block creatures you control".

// GoadIndefinitely goads p for sourceSeat until EndIndefiniteGoad.
func GoadIndefinitely(gs *GameState, sourceSeat int, p *Permanent) {
	GoadCreature(gs, sourceSeat, p)
	if p == nil || p.Flags == nil || !IsGoaded(p, gs.Turn) {
		return
	}
	const never = 1 << 30
	p.Flags["goaded_until_turn"] = never
	p.Flags["goad_from_"+itoa(sourceSeat)] = never
}

// EndIndefiniteGoad removes the goads GoadIndefinitely put on p.
func EndIndefiniteGoad(gs *GameState, p *Permanent) {
	if p == nil || p.Flags == nil {
		return
	}
	for k := range p.Flags {
		if strings.HasPrefix(k, "goad_from_") || strings.HasPrefix(k, "goaded") {
			delete(p.Flags, k)
		}
	}
	gs.InvalidateCharacteristicsCache()
}

// CantBlockSeatFlag marks a creature that can't block seat's creatures.
func CantBlockSeatFlag(seat int) string { return "cant_block_seat_" + itoa(seat) }
