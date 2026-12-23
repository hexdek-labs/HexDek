package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerFieldTestedFryingPan wires Field-Tested Frying Pan (LTC).
//
// Oracle text:
//
//	{2}{W} Artifact — Equipment
//	When this Equipment enters, create a Food token, then create a 1/1
//	white Halfling creature token and attach this Equipment to it.
//	Equipped creature has "Whenever you gain life, this creature gets
//	+X/+X until end of turn, where X is the amount of life you gained."
//	Equip {2}
//
// Why a per_card handler: the prod AST parses the ETB to a
// parsed_effect_residual no residual resolver matches (it only logged),
// and the grant to an equip_inline_ability Static that NO engine site
// reads (the kind has zero Go consumers; 4 equip + 37 aura cards share
// it). Before this handler the card did nothing at all: no Food, no
// Halfling, no pump.
//
// The granted trigger is modelled as a life_gained trigger on the
// Equipment that acts on whatever creature it is attached to at the
// moment of the life gain, so moving the Equipment (equip {2}) moves the
// ability and an unattached Pan grants nothing. "You" in the granted
// ability is the equipped creature's controller.
func registerFieldTestedFryingPan(r *Registry) {
	r.OnETB("Field-Tested Frying Pan", fieldTestedFryingPanETB)
	r.OwnsETBTrigger("Field-Tested Frying Pan")
	r.OnTrigger("Field-Tested Frying Pan", "life_gained", fieldTestedFryingPanLifeGained)
}

func fieldTestedFryingPanETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "field_tested_frying_pan_etb"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	// "create a Food token, then ..." — Food first, through the doubler
	// chain like every other token this card makes.
	foods := gameengine.CreateDoubledTokens(gs, seat, 1, perm, func() *gameengine.Permanent {
		bf := gs.Seats[seat].Battlefield
		n := len(bf)
		gameengine.CreateFoodToken(gs, seat)
		bf = gs.Seats[seat].Battlefield
		if len(bf) > n {
			return bf[len(bf)-1]
		}
		return nil
	})
	// "... then create a 1/1 white Halfling creature token and attach this
	// Equipment to it." With a token doubler the Equipment can only be
	// attached to one of the Halflings; it goes on the first.
	var halfling *gameengine.Permanent
	gameengine.CreateDoubledTokens(gs, seat, 1, perm, func() *gameengine.Permanent {
		t := gameengine.CreateCreatureToken(gs, seat, "Halfling Token",
			[]string{"creature", "halfling"}, 1, 1)
		if t != nil && t.Card != nil {
			t.Card.Colors = []string{"W"}
			if halfling == nil {
				halfling = t
			}
		}
		return t
	})
	attached := false
	if halfling != nil && fieldTestedFryingPanOnBattlefield(gs, perm) &&
		fieldTestedFryingPanOnBattlefield(gs, halfling) && halfling.IsCreature() {
		perm.AttachedTo = halfling
		gs.InvalidateCharacteristicsCache()
		attached = true
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     seat,
		"food":     len(foods),
		"halfling": halfling != nil,
		"attached": attached,
	})
}

// fieldTestedFryingPanLifeGained resolves the granted "whenever you gain
// life" trigger. GainLife fires life_gained once per life-gain event with
// the post-replacement amount (0-life gains never reach it, CR 119.9).
func fieldTestedFryingPanLifeGained(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "field_tested_frying_pan_pump"
	if gs == nil || perm == nil || perm.Card == nil || ctx == nil {
		return
	}
	amount, _ := ctx["amount"].(int)
	if amount <= 0 {
		return
	}
	seat, ok := ctx["seat"].(int)
	if !ok {
		return
	}
	eq := perm.AttachedTo
	if eq == nil || !eq.IsCreature() || !fieldTestedFryingPanOnBattlefield(gs, eq) {
		return
	}
	if eq.Controller != seat {
		return
	}
	// A creature stripped of all abilities (Humility, Dress Down …) does
	// not have the granted trigger either — layer-aware query, not a raw
	// AST read.
	if gs.HasLostAllAbilities(eq) {
		return
	}
	pumpUntilEOT(gs, eq, amount, amount)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     seat,
		"creature": eq.Card.DisplayName(),
		"x":        amount,
	})
}

func fieldTestedFryingPanOnBattlefield(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}
