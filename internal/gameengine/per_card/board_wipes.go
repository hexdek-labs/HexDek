package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// ============================================================================
// Board wipes — mass creature/permanent removal.
//
// These are essential Commander cards that clear the board. Several bypass
// indestructible (Toxic Deluge via -X/-X, Farewell via exile).
// ============================================================================

// --- Wrath of God ---
//
// Oracle text:
//
//	Destroy all creatures. They can't be regenerated.
//
// 2WW sorcery. The canonical board wipe.
func registerWrathOfGod(r *Registry) {
	r.OnResolve("Wrath of God", wrathOfGodResolve)
}

func wrathOfGodResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "wrath_of_god"
	if gs == nil || item == nil {
		return
	}
	destroyed := destroyAllCreaturesNoRegen(gs)
	emit(gs, slug, "Wrath of God", map[string]interface{}{
		"seat":      item.Controller,
		"destroyed": destroyed,
	})
}

// --- Damnation ---
//
// Oracle text:
//
//	Destroy all creatures. They can't be regenerated.
//
// 2BB sorcery. Black Wrath of God.
func registerDamnation(r *Registry) {
	r.OnResolve("Damnation", damnationResolve)
}

func damnationResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "damnation"
	if gs == nil || item == nil {
		return
	}
	destroyed := destroyAllCreaturesNoRegen(gs)
	emit(gs, slug, "Damnation", map[string]interface{}{
		"seat":      item.Controller,
		"destroyed": destroyed,
	})
}

// Toxic Deluge has no handler: its "pay X life" additional cost is announced
// and paid while casting (mandatory_additional_cost.go) and "all creatures get
// -X/-X until end of turn" resolves from the card text with that X
// (residual_ptkeyword_r179.go).

// Blasphemous Act has no handler: "deals 13 damage to each creature" is the
// card's typed Damage effect, which goes through damage prevention
// (protection), lifelink and damage triggers; the cost reduction is the
// shared this_spell_colored_cost_reduce static.

// --- Vanquish the Horde ---
//
// Oracle text:
//
//	This spell costs {2} less to cast for each creature on the
//	battlefield.
//	Destroy all creatures.
//
// 6WW sorcery.
func registerVanquishTheHorde(r *Registry) {
	r.OnResolve("Vanquish the Horde", vanquishTheHordeResolve)
}

func vanquishTheHordeResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "vanquish_the_horde"
	if gs == nil || item == nil {
		return
	}
	destroyed := destroyAllCreatures(gs)
	emit(gs, slug, "Vanquish the Horde", map[string]interface{}{
		"seat":      item.Controller,
		"destroyed": destroyed,
	})
}

// --- Farewell ---
//
// Oracle text:
//
//	Choose one or more —
//	• Exile all artifacts.
//	• Exile all creatures.
//	• Exile all enchantments.
//	• Exile all graveyards.
//
// 4WW sorcery. Modal exile-based wipe. Bypasses indestructible.
// MVP: choose all four modes (most common line in Commander).
func registerFarewell(r *Registry) {
	r.OnResolve("Farewell", farewellResolve)
}

func farewellResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "farewell"
	if gs == nil || item == nil {
		return
	}

	// MVP: all four modes. Exile artifacts, creatures, enchantments,
	// and all graveyards.
	exiledPerms := 0
	exiledGY := 0

	// The printed modes resolve in order and each is a separate instruction.
	for _, matches := range []func(*gameengine.Permanent) bool{
		(*gameengine.Permanent).IsArtifact,
		(*gameengine.Permanent).IsCreature,
		(*gameengine.Permanent).IsEnchantment,
	} {
		var victims []*gameengine.Permanent
		for _, seat := range gs.Seats {
			if seat == nil {
				continue
			}
			for _, perm := range seat.Battlefield {
				if perm != nil && matches(perm) {
					victims = append(victims, perm)
				}
			}
		}
		gameengine.RunExileInstruction(gs, func(instruction *gameengine.ExileInstruction) {
			for _, perm := range victims {
				if instruction.ExilePermanent(perm, nil) {
					exiledPerms++
				}
			}
		})
	}

	// Phase 2: Exile all graveyards.
	gameengine.RunExileInstruction(gs, func(instruction *gameengine.ExileInstruction) {
		for seatIdx, s := range gs.Seats {
			if s == nil {
				continue
			}
			gyCards := append([]*gameengine.Card(nil), s.Graveyard...)
			for _, c := range gyCards {
				if instruction.ExileCard(c, seatIdx, "graveyard", "exile-from-graveyard").FinalZone == "exile" {
					exiledGY++
				}
			}
		}
	})

	emit(gs, slug, "Farewell", map[string]interface{}{
		"seat":            item.Controller,
		"exiled_perms":    exiledPerms,
		"exiled_gy_cards": exiledGY,
	})
}

// --- Austere Command ---
//
// Oracle text:
//
//	Choose two —
//	• Destroy all artifacts.
//	• Destroy all enchantments.
//	• Destroy all creatures with mana value 3 or less.
//	• Destroy all creatures with mana value 4 or greater.
//
// 4WW sorcery. Modal destroy.
// MVP: choose "destroy all creatures with MV 3 or less" + "destroy all
// creatures with MV 4 or greater" (= destroy all creatures). This is
// the most common Commander line.
func registerAustereCommand(r *Registry) {
	r.OnResolve("Austere Command", austereCommandResolve)
}

func austereCommandResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "austere_command"
	if gs == nil || item == nil {
		return
	}

	// MVP: destroy all creatures (both CMC modes).
	// A more sophisticated version would let the Hat choose modes.
	destroyed := destroyAllCreatures(gs)

	emit(gs, slug, "Austere Command", map[string]interface{}{
		"seat":      item.Controller,
		"modes":     "creatures_leq3_and_geq4",
		"destroyed": destroyed,
	})
}

// ============================================================================
// Shared board-wipe helpers
// ============================================================================

// destroyAllCreatures destroys every creature on the battlefield using
// the proper DestroyPermanent path (respects indestructible, fires
// dies/LTB triggers). Returns the count destroyed.
func destroyAllCreatures(gs *gameengine.GameState) int {
	return destroyCreatureGroup(gs, true)
}

// destroyAllCreaturesNoRegen is the "can't be regenerated" variant used by
// Wrath of God and Damnation.
func destroyAllCreaturesNoRegen(gs *gameengine.GameState) int {
	return destroyCreatureGroup(gs, false)
}

func destroyCreatureGroup(gs *gameengine.GameState, allowRegen bool) int {
	if gs == nil {
		return 0
	}
	var creatures []*gameengine.Permanent
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, perm := range seat.Battlefield {
			if perm != nil && gs.IsCreatureOf(perm) {
				creatures = append(creatures, perm)
			}
		}
	}
	return gameengine.DestroyPermanents(gs, creatures, nil, allowRegen)
}
