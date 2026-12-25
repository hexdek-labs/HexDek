package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Riveteers Charm — {B}{R}{G} Instant.
//
//	Choose one —
//	• Target opponent sacrifices a creature or planeswalker they control
//	  with the greatest mana value among creatures and planeswalkers they
//	  control.
//	• Exile the top three cards of your library. Until your next end step,
//	  you may play those cards.
//	• Exile target player's graveyard.
//
// The AST is a bare <long-tail:riveteers_charm> placeholder and no handler
// was registered, so none of the three modes ever happened (#1473, tape r4
// g304). Mode policy: take the biggest opposing creature/planeswalker when
// it's worth mana value 3 or more, else exile a stocked opposing graveyard
// (5+ cards), else the card-advantage mode.
func init() {
	registerRiveteersCharm(Global())
	AddResetHook(registerRiveteersCharm)
}

func registerRiveteersCharm(r *Registry) {
	r.OnResolve("Riveteers Charm", riveteersCharmResolve)
}

// riveteersEdictVictims: the creature(s) / planeswalker(s) tied for the
// greatest mana value that seat controls.
func riveteersEdictVictims(gs *gameengine.GameState, seat int) ([]*gameengine.Permanent, int) {
	var out []*gameengine.Permanent
	best := -1
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || (!gs.HasTypeOf(p, "creature") && !gs.HasTypeOf(p, "planeswalker")) {
			continue
		}
		mv := gameengine.ManaCostOf(p.Card)
		switch {
		case mv > best:
			best, out = mv, []*gameengine.Permanent{p}
		case mv == best:
			out = append(out, p)
		}
	}
	return out, best
}

func riveteersCharmResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "riveteers_charm"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller

	// Mode 1: edict the opponent with the most expensive creature/PW.
	edictOpp, edictMV := -1, -1
	for _, opp := range gs.Opponents(seat) {
		if s := gs.Seats[opp]; s == nil || s.Lost {
			continue
		}
		if _, mv := riveteersEdictVictims(gs, opp); mv > edictMV {
			edictOpp, edictMV = opp, mv
		}
	}
	if edictOpp >= 0 && edictMV >= 3 {
		victims, _ := riveteersEdictVictims(gs, edictOpp)
		if v := gameengine.ChooseForcedSacrifice(gs, edictOpp, victims, slug); v != nil {
			name := v.Card.DisplayName()
			gameengine.SacrificePermanent(gs, v, slug)
			emit(gs, slug, "Riveteers Charm", map[string]interface{}{
				"seat": seat, "mode": "edict", "target": edictOpp, "sacrificed": name,
			})
			_ = gs.CheckEnd()
			return
		}
	}

	// Mode 3: exile a stocked opposing graveyard.
	gyOpp := -1
	for _, opp := range gs.Opponents(seat) {
		s := gs.Seats[opp]
		if s == nil || s.Lost || len(s.Graveyard) < 5 {
			continue
		}
		if gyOpp < 0 || len(s.Graveyard) > len(gs.Seats[gyOpp].Graveyard) {
			gyOpp = opp
		}
	}
	if gyOpp >= 0 {
		snapshot := append([]*gameengine.Card(nil), gs.Seats[gyOpp].Graveyard...)
		exiled := 0
		gameengine.RunExileInstruction(gs, func(instruction *gameengine.ExileInstruction) {
			for _, c := range snapshot {
				if c != nil && instruction.ExileCard(c, gyOpp, "graveyard", "Riveteers Charm").FinalZone == "exile" {
					exiled++
				}
			}
		})
		emit(gs, slug, "Riveteers Charm", map[string]interface{}{
			"seat": seat, "mode": "exile_graveyard", "target": gyOpp, "exiled": exiled,
		})
		return
	}

	// Mode 2: exile the top three; play them until your next end step.
	s := gs.Seats[seat]
	duration := "until_end_of_next_turn"
	if gs.Active == seat {
		duration = "until_end_of_turn"
	}
	var names []string
	for i := 0; i < 3 && len(s.Library) > 0; i++ {
		top := s.Library[0]
		gameengine.MoveCard(gs, top, seat, "library", "exile", slug)
		gameengine.RegisterZoneCastGrant(gs, top, &gameengine.ZoneCastPermission{
			Zone:              gameengine.ZoneExile,
			Keyword:           "impulse_play",
			ManaCost:          -1,
			RequireController: seat,
			SourceName:        "Riveteers Charm",
			Duration:          duration,
			GrantTurn:         gs.Turn,
		})
		names = append(names, top.DisplayName())
	}
	emit(gs, slug, "Riveteers Charm", map[string]interface{}{
		"seat": seat, "mode": "impulse_three", "exiled": names,
	})
}
