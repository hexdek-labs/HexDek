package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Séance — {2}{W}{W} Enchantment.
//
//	At the beginning of each upkeep, you may exile target creature card
//	from your graveyard. If you do, create a token that's a copy of that
//	card, except it's a Spirit in addition to its other types. Exile it at
//	the beginning of the next end step.
//
// The "you may exile ... If you do" gate is a paid_optional_cost the
// engine can't pay, so the condition was unrecognized, and the trailing
// "exile it" continuation then exiled Séance itself from the battlefield
// (tape r7 g606 #1796-1802).
//
// Policy: take the creature card with the highest mana value that can
// enter the battlefield.
func init() {
	registerSeance(Global())
	AddResetHook(registerSeance)
}

func registerSeance(r *Registry) {
	r.OnTrigger("Séance", "upkeep", seanceUpkeep)
}

func seanceUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "seance_upkeep"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return
	}
	var pick *gameengine.Card
	for _, c := range gs.Seats[seat].Graveyard {
		if c == nil || !cardHasType(c, "creature") || !gameengine.CardCanEnterBattlefield(c) {
			continue
		}
		if pick == nil || cardCMC(c) > cardCMC(pick) {
			pick = c
		}
	}
	if pick == nil {
		return
	}
	tokCard := gameengine.MintTokenAsCopyOf(gs, pick, seat, gameengine.CurrentMintEnablerID(gs))
	if tokCard == nil {
		emitFail(gs, slug, "Séance", "mint_token_returned_nil", nil)
		return
	}
	if !cardHasSubtype(tokCard, "spirit") {
		tokCard.Types = append(tokCard.Types, "spirit")
	}
	moveCardBetweenZones(gs, seat, pick, "graveyard", "exile", slug)
	tok := enterBattlefieldWithETB(gs, seat, tokCard, false)
	if tok != nil {
		captured := tok
		gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
			TriggerAt:      "next_end_step",
			ControllerSeat: seat,
			SourceCardName: "Séance",
			EffectFn: func(gs *gameengine.GameState) {
				for _, p := range gs.Seats[captured.Controller].Battlefield {
					if p == captured {
						gameengine.ExilePermanent(gs, captured, nil)
						return
					}
				}
			},
		})
	}
	emit(gs, slug, "Séance", map[string]interface{}{
		"seat":   seat,
		"exiled": pick.DisplayName(),
	})
}
