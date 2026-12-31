package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGoblinWelder wires Goblin Welder.
//
// Oracle text:
//
//	{T}: Choose target artifact a player controls and target artifact card
//	in that player's graveyard. If both targets are still legal as this
//	ability resolves, that player simultaneously sacrifices the artifact
//	and returns the artifact card to the battlefield.
//
// The ability exported as a parsed_effect_residual plus an
// if_intervening_tail continuation, and resolved doing nothing every time
// it was activated (tape r11 g1002 #165, g1004 #85). The handler picks
// the pair at resolution: on its controller's side, the cheapest artifact
// (a token counts as mana value 0) for the most expensive artifact card in
// the graveyard; failing that, on an opponent's side, their most expensive
// artifact for the cheapest artifact card in their graveyard. A swap that
// gains nothing is not made. When the activation declared its targets,
// those are used instead (goblinWelderDeclared).
func registerGoblinWelder(r *Registry) {
	r.OnActivated("Goblin Welder", goblinWelderActivated)
	r.OwnsActivatedEffect("Goblin Welder")
}

func goblinWelderActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "goblin_welder_swap"
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	me := src.Controller
	if me < 0 || me >= len(gs.Seats) || gs.Seats[me] == nil {
		return
	}
	var art *gameengine.Permanent
	var card *gameengine.Card
	seat := 0
	if ts, _ := ctx["targets"].([]gameengine.Target); len(ts) > 0 {
		// The targets were chosen on activation. "If both targets are
		// still legal as this ability resolves" (CR 608.2b): the
		// artifact is still on the battlefield and the card is still in
		// that player's graveyard; otherwise nothing happens.
		art, card, seat = goblinWelderDeclared(gs, ts)
	} else {
		art, card, seat = goblinWelderPick(gs, me)
	}
	if art == nil || card == nil {
		emit(gs, slug, "Goblin Welder", map[string]interface{}{"seat": me, "swapped": false})
		return
	}
	gameengine.SacrificePermanent(gs, art, "goblin_welder")
	gameengine.ReturnGraveyardCardsUnderControl(gs, seat, []*gameengine.Card{card}, "goblin_welder")
	emit(gs, slug, "Goblin Welder", map[string]interface{}{
		"seat":       me,
		"player":     seat,
		"sacrificed": art.Card.DisplayName(),
		"returned":   card.DisplayName(),
	})
}

func goblinWelderMV(p *gameengine.Permanent) int {
	if p.IsToken() {
		return 0
	}
	return gameengine.ManaCostOf(p.Card)
}

// goblinWelderPick returns the artifact to sacrifice, the artifact card to
// return, and the player whose they are.
func goblinWelderPick(gs *gameengine.GameState, me int) (*gameengine.Permanent, *gameengine.Card, int) {
	sidePick := func(seat int, own bool) (*gameengine.Permanent, *gameengine.Card, int) {
		s := gs.Seats[seat]
		if s == nil || s.Lost {
			return nil, nil, 0
		}
		var art *gameengine.Permanent
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || !p.IsArtifact() {
				continue
			}
			if !gameengine.CanBeTargetedBy(gs, p, me) {
				continue
			}
			if art == nil || (own && goblinWelderMV(p) < goblinWelderMV(art)) || (!own && goblinWelderMV(p) > goblinWelderMV(art)) {
				art = p
			}
		}
		var card *gameengine.Card
		for _, c := range s.Graveyard {
			if c == nil || !cardHasType(c, "artifact") || !gameengine.CardCanEnterBattlefield(c) {
				continue
			}
			mv := gameengine.ManaCostOf(c)
			if card == nil || (own && mv > gameengine.ManaCostOf(card)) || (!own && mv < gameengine.ManaCostOf(card)) {
				card = c
			}
		}
		if art == nil || card == nil {
			return nil, nil, 0
		}
		if own {
			return art, card, gameengine.ManaCostOf(card) - goblinWelderMV(art)
		}
		return art, card, goblinWelderMV(art) - gameengine.ManaCostOf(card)
	}
	if art, card, gain := sidePick(me, true); gain > 0 {
		return art, card, me
	}
	var bestArt *gameengine.Permanent
	var bestCard *gameengine.Card
	bestSeat, bestHarm := -1, 0
	for i := range gs.Seats {
		if i == me {
			continue
		}
		if art, card, harm := sidePick(i, false); harm > bestHarm {
			bestArt, bestCard, bestSeat, bestHarm = art, card, i, harm
		}
	}
	if bestSeat < 0 {
		return nil, nil, 0
	}
	return bestArt, bestCard, bestSeat
}

// goblinWelderDeclared reads the declared pair: the artifact permanent and
// the artifact card in its controller's graveyard. Nil when either target
// is gone or the card is not in that player's graveyard.
func goblinWelderDeclared(gs *gameengine.GameState, ts []gameengine.Target) (*gameengine.Permanent, *gameengine.Card, int) {
	var art *gameengine.Permanent
	var card *gameengine.Card
	for _, t := range ts {
		if t.Permanent != nil && art == nil {
			art = t.Permanent
		} else if t.Card != nil && card == nil {
			card = t.Card
		}
	}
	if art == nil || card == nil || art.Card == nil || !art.IsArtifact() || !cardHasType(card, "artifact") {
		return nil, nil, 0
	}
	seat := art.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil, nil, 0
	}
	onBF, inGY := false, false
	for _, p := range gs.Seats[seat].Battlefield {
		if p == art {
			onBF = true
		}
	}
	for _, c := range gs.Seats[seat].Graveyard {
		if c == card {
			inGY = true
		}
	}
	if !onBF || !inGY {
		return nil, nil, 0
	}
	return art, card, seat
}
