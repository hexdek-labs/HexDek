package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerEsika wires Esika, God of the Tree // The Prismatic Bridge (DFC).
//
// Front face — Esika, God of the Tree (Legendary Creature — God):
//
//	{T}: Add one mana of any color.
//	Other legendary creatures you control have "{T}: Add one mana of
//	any color."
//
// Back face — The Prismatic Bridge (Legendary Enchantment):
//
//	At the beginning of your upkeep, reveal cards from the top of your
//	library until you reveal a creature or planeswalker card. Put that
//	card onto the battlefield and shuffle the rest into your library.
//
// Implementation:
//   - Front face static abilities (own tap-for-any + grant tap-for-any
//     to other legendary creatures): emitPartial. The mana production
//     is normally surfaced via AST mana grants; granting an activated
//     ability to other permanents requires a continuous-effect
//     registration that the engine doesn't model for arbitrary
//     handlers.
//   - Back face upkeep: when the active player is the controller AND
//     the permanent is transformed (Bridge face), reveal from top of
//     library until creature/planeswalker, ETB it on the controller's
//     battlefield, then shuffle the non-creature/PW reveals back in.
//
// DFC dispatch: register all three name forms (full DFC, front, back)
// since perm.Card.Name swaps to the active face after TransformPermanent
// (CR §712.3) and the registry's " // " split fallback only catches
// pre-transform DisplayNames.
func registerEsika(r *Registry) {
	r.OnETB("Esika, God of the Tree // The Prismatic Bridge", esikaETB)
	r.OnETB("Esika, God of the Tree", esikaETB)
	r.OnETB("The Prismatic Bridge", esikaETB)
	r.OnTrigger("Esika, God of the Tree // The Prismatic Bridge", "upkeep_controller", esikaBridgeUpkeep)
	r.OnTrigger("Esika, God of the Tree", "upkeep_controller", esikaBridgeUpkeep)
	r.OnTrigger("The Prismatic Bridge", "upkeep_controller", esikaBridgeUpkeep)
}

func esikaETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "esika_god_of_the_tree_static"
	if gs == nil || perm == nil {
		return
	}
	emitPartial(gs, slug, perm.Card.DisplayName(),
		"front_face_other_legendaries_tap_for_any_color_grant_unimplemented")
}

func esikaBridgeUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "prismatic_bridge_upkeep_cheat"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	// Back-face only — the front face (god creature) has no upkeep
	// trigger. Esika is a modal DFC, so the back face may be active
	// either via TransformPermanent (Transformed=true) or by being cast
	// as the back face directly. Gating on the active face's type is
	// robust against both paths.
	if perm.IsCreature() || !perm.IsEnchantment() {
		return
	}
	activeSeat, _ := ctx["active_seat"].(int)
	if activeSeat != perm.Controller {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil || seat.Lost {
		return
	}

	// Wave 2 multi-step migration: read top card from live library, keep
	// it there if it's a creature/planeswalker (so enterBattlefieldWithETB
	// → createPermanent can sweep it canonically) or rotate it into the
	// revealed slice (within-zone reorder). Pre-r60 shape manually spliced
	// each card off the front and then "detached" the hit — but the hit
	// then went through enterBattlefieldWithETB anyway, whose createPermanent
	// would re-attempt a sweep from now-empty zones. Cleaner: leave the
	// hit in library, let createPermanent sweep it.
	var revealed []*gameengine.Card
	var hit *gameengine.Card
	for len(seat.Library) > 0 {
		top := seat.Library[0]
		if top == nil {
			seat.Library = seat.Library[1:]
			continue
		}
		if cardHasType(top, "creature") || cardHasType(top, "planeswalker") {
			hit = top
			break
		}
		// Within-zone rotation: pull this non-hit off the top into the
		// revealed batch (will be shuffled back in after the cheat).
		seat.Library = seat.Library[1:]
		revealed = append(revealed, top)
	}

	// "Put that card onto the battlefield and the rest on the bottom of
	// your library in a random order." Bottom the rest BEFORE the hit
	// enters: the entry can run observer triggers that end the game, and
	// the elimination's orphan sweep then ceased the revealed cards it
	// found in no zone (#1716). (This also stops shuffling the whole
	// library, which the card never does.)
	if len(revealed) > 0 {
		if gs.Rng != nil {
			gs.Rng.Shuffle(len(revealed), func(i, j int) { revealed[i], revealed[j] = revealed[j], revealed[i] })
		}
		seat.Library = append(seat.Library, revealed...)
	}

	entered := ""
	if hit != nil {
		// enterBattlefieldWithETB → createPermanent sweeps `hit` from
		// library (RemoveCardFromAllPrivateZones) + fires the full ETB
		// cascade.
		// §108.3 (r63): ownership is write-once — `hit` comes from the
		// controller's own library, so Card.Owner is already correct;
		// the old reassignment was the Owner-mutation anti-pattern.
		ent := enterBattlefieldWithETB(gs, perm.Controller, hit, false)
		if ent != nil {
			entered = hit.DisplayName()
		}
	}

	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":              perm.Controller,
		"revealed":          len(revealed),
		"entered":           entered,
		"library_remaining": len(seat.Library),
	})
}
