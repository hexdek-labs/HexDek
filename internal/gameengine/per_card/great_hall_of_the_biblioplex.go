package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGreatHallOfTheBiblioplex wires Great Hall of the Biblioplex.
//
// Oracle text (Scryfall, verified 2026-05-16 via hexdek.dev oracle):
//
//	{T}: Add {C}.
//	{T}, Pay 1 life: Add one mana of any color. Spend this mana only to
//	cast an instant or sorcery spell.
//	{5}: If this land isn't a creature, it becomes a 2/4 Wizard creature
//	with "Whenever you cast an instant or sorcery spell, this creature
//	gets +1/+0 until end of turn." It's still a land.
//
// Implementation (Muninn gap #8, 111K hits). Ability indices are the
// AST's: 0 = {T}: Add {C}; 1 = {T}, Pay 1 life: any colour; 2 is the
// "spend this mana only ..." Static; 3 = the {5} animation.
//   - 0: handled by the generic land tap-for-mana pipeline; no-op.
//   - 1: tap, lose 1 life, add 1 mana. The instant/sorcery spend
//     restriction is not modelled (emitPartial).
//   - 3: the {5} is paid by ActivateAbility. If the land isn't a
//     creature, it becomes a 2/4 Wizard creature that is still a land,
//     with no duration (until it leaves the battlefield), and gains the
//     quoted cast trigger. The handler owns this ability's effect, so
//     the AST conditional_effect (which the generic path can't resolve)
//     doesn't also run.
//
// This handler used to key the animation on index 2 (the Static), so a
// real activation (index 3) hit the default arm, the AST half flagged a
// parser gap, and the land never animated.
func registerGreatHallOfTheBiblioplex(r *Registry) {
	r.OnActivated("Great Hall of the Biblioplex", greatHallOfTheBiblioplexActivated)
	r.OwnsActivatedEffect("Great Hall of the Biblioplex", greatHallAnimateIdx)
	r.OnTrigger("Great Hall of the Biblioplex", "instant_or_sorcery_cast", greatHallCastPump)
}

const (
	greatHallAnimateIdx = 3
	greatHallAnimFlag   = "biblioplex_animated"
)

// greatHallCastPump is the granted "Whenever you cast an instant or
// sorcery spell, this creature gets +1/+0 until end of turn."
func greatHallCastPump(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || perm.Card == nil || ctx == nil {
		return
	}
	if perm.Flags == nil || perm.Flags[greatHallAnimFlag] == 0 || !gs.HasTypeOf(perm, "creature") {
		return
	}
	if casterSeat, _ := ctx["caster_seat"].(int); casterSeat != perm.Controller {
		return
	}
	pumpUntilEOT(gs, perm, 1, 0)
	emit(gs, "biblioplex_cast_pump", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller,
	})
}

func greatHallOfTheBiblioplexActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	if s == nil || s.Lost {
		return
	}

	switch abilityIdx {
	case 0:
		// {T}: Add {C} — let the generic land tap-for-mana pipeline handle it.
		return

	case 1:
		const slug = "biblioplex_pay_life_any_color"
		if src.Tapped {
			emitFail(gs, slug, src.Card.DisplayName(), "already_tapped", nil)
			return
		}
		src.Tapped = true
		gameengine.LoseLife(gs, seat, 1, src.Card.DisplayName())
		s.ManaPool++
		gameengine.SyncManaAfterSpend(s)
		emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
			"seat":       seat,
			"life_paid":  1,
			"mana_added": 1,
		})
		emitPartial(gs, slug, src.Card.DisplayName(),
			"spend_only_on_instant_or_sorcery_typed_mana_restriction_unmodeled")

	case greatHallAnimateIdx:
		const slug = "biblioplex_animate_wizard"
		if gs.HasTypeOf(src, "creature") {
			emitFail(gs, slug, src.Card.DisplayName(), "already_a_creature", nil)
			return
		}
		// Layer 4 adds creature + Wizard (still a land); layer 7b sets
		// base P/T 2/4. No printed duration: it lasts until the land
		// leaves the battlefield.
		gameengine.RegisterAddTypes(gs, src, []string{"creature", "wizard"},
			gameengine.DurationUntilSourceLeaves, src.Card.DisplayName(), "biblioplex_animate")
		gameengine.RegisterSetPT(gs, src, 2, 4,
			gameengine.DurationUntilSourceLeaves, src.Card.DisplayName(), "biblioplex_animate")
		if src.Flags == nil {
			src.Flags = map[string]int{}
		}
		src.Flags[greatHallAnimFlag] = 1
		gs.InvalidateCharacteristicsCache()
		emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
			"seat":     seat,
			"animated": "2/4 Wizard creature (still a land)",
		})

	default:
		emitFail(gs, "biblioplex_unknown_ability", src.Card.DisplayName(), "unknown_ability_idx", map[string]interface{}{
			"ability_idx": abilityIdx,
		})
	}
}
