package gameengine

// identity_mana_artifacts.go — #1280: Arcane Signet and Commander's Sphere
// ("{T}: Add one mana of any color in your commander's color identity").
//
// They added one mana of ANY colour, so a mono-black deck's Signet paid
// for white spells. #1319 limited the identity lands (Command Tower, Path
// of Ancestry) using the commander identity stamped on each card at setup;
// the artifact path is limited the same way here. The pool has no
// "one of these colours" bucket, so the colour is chosen at tap time, the
// way TapLandForMana chooses a dual land's colour: the identity colour
// with the most uncovered pips among the spells in hand and the command
// zone. A colourless identity makes no mana (there is no colour to
// choose); with no identity on record (not a commander game) it stays
// "any", as the identity lands do.

// identityManaColor is the colour an identity-limited "any colour" source
// adds now, "any" when unrestricted, or "" when it can add nothing.
func identityManaColor(seat *Seat, card *Card) string {
	if card == nil || !card.commanderIdentityKnown {
		return "any"
	}
	ident := card.commanderIdentity & allColorBits
	if ident == allColorBits {
		return "any"
	}
	if ident == 0 {
		return ""
	}
	pool := EnsureTypedPool(seat)
	floating := [5]int{pool.W, pool.U, pool.B, pool.R, pool.G}
	var want [5]int
	candidates := append(append([]*Card(nil), seat.Hand...), seat.CommandZone...)
	for _, c := range candidates {
		if c == nil {
			continue
		}
		req := ParseCostRequirements(c.ManaCostString)
		for slot := 0; slot < 5; slot++ {
			want[slot] = max(want[slot], req.Pure[slot])
		}
	}
	selected, best := "", -1
	for slot, color := range []string{"W", "U", "B", "R", "G"} {
		if ident&(1<<slot) == 0 {
			continue
		}
		if score := max(0, want[slot]-floating[slot]); score > best {
			selected, best = color, score
		}
	}
	return selected
}
