package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// curse_attacker.go — the Curses that reward whoever attacks the enchanted
// player (#1473, tape r4 g306: Curse of Predation, attacked nine times,
// never triggered):
//
//	Curse of Predation       Whenever a creature attacks enchanted player,
//	                         put a +1/+1 counter on it.
//	Curse of the Forsaken    Whenever a creature attacks enchanted player,
//	                         its controller gains 1 life.
//	Curse of Shallow Graves  Whenever a player attacks enchanted player with
//	                         one or more creatures, that attacking player may
//	                         create a tapped 2/2 black Zombie creature token.
//	Curse of Chaos           ... that attacking player may discard a card.
//	                         If the player does, they draw a card.
//	Curse of Inertia         ... that attacking player may tap or untap
//	                         target permanent of their choice.
//
// The exporter cut each effect at "attacks" (untyped_effect "enchanted
// player, put a +1/+1 counter on it") and the classified attack dispatch
// has no "attacks enchanted player" class, so none of them ever fired.
// The effect is read from the trigger's raw text here. "It" / "its
// controller" is the attacking creature; "that attacking player" is the
// player who attacked, who also controls the triggered ability's choices.

const (
	curseCreatureAttacksPrefix = "whenever a creature attacks enchanted player, "
	cursePlayerAttacksPrefix   = "whenever a player attacks enchanted player with one or more creatures, "
)

// fireCurseAttackerTriggers handles the two shapes above; it returns true
// when ab is one of them (whether or not it fired this combat).
func fireCurseAttackerTriggers(gs *GameState, perm *Permanent, ab *gameast.Triggered, declared []*Permanent) bool {
	if ab == nil {
		return false
	}
	raw := strings.ToLower(strings.TrimSpace(ab.Raw))
	var tail string
	perPlayer := false
	switch {
	case strings.HasPrefix(raw, curseCreatureAttacksPrefix):
		tail = strings.TrimPrefix(raw, curseCreatureAttacksPrefix)
	case strings.HasPrefix(raw, cursePlayerAttacksPrefix):
		tail = strings.TrimPrefix(raw, cursePlayerAttacksPrefix)
		perPlayer = true
	default:
		return false
	}
	effect := curseAttackerEffect(tail, perPlayer)
	if effect == nil {
		return false // unknown wording: leave it to the generic path
	}
	seat, ok := EnchantedPlayer(gs, perm)
	if !ok {
		return true
	}
	fire := func(controller int, atk *Permanent) {
		src := perm
		if controller != perm.Controller {
			// "That attacking player may ...": the attacking player makes
			// the choices; the Curse's controller does not.
			proxy := *perm
			proxy.Controller = controller
			proxy.Flags = map[string]int{}
			src = &proxy
		}
		gs.LogEvent(Event{
			Kind: "trigger_fires", Seat: controller,
			Source: perm.Card.DisplayName(),
			Details: map[string]interface{}{
				"event":            "creature_attacks_enchanted_player",
				"enchanted_player": seat,
				"rule":             "603.2",
			},
		})
		PushPerCardTrigger(gs, src, func(gs *GameState, src *Permanent, ctx map[string]interface{}) {
			effect(gs, src, seat, atk)
		}, map[string]interface{}{"attacker_perm": atk, "enchanted_player": seat})
	}
	if !perPlayer {
		for _, atk := range declared {
			if atk == nil {
				continue
			}
			if def, ok := AttackerDefender(atk); ok && def == seat {
				fire(perm.Controller, atk)
			}
		}
		return true
	}
	attacking := map[int]bool{}
	for _, atk := range declared {
		if atk == nil {
			continue
		}
		if def, ok := AttackerDefender(atk); ok && def == seat {
			attacking[atk.Controller] = true
		}
	}
	for _, s := range apnapOrder(gs) {
		if attacking[s] && gs.Seats[s] != nil && !gs.Seats[s].Lost {
			fire(s, nil)
		}
	}
	return true
}

type curseAttackerFn func(gs *GameState, src *Permanent, enchanted int, atk *Permanent)

// curseAttackerEffect maps the printed effect to an action; nil when the
// wording is not one of the known Curse effects.
func curseAttackerEffect(tail string, perPlayer bool) curseAttackerFn {
	tail = strings.TrimSuffix(strings.TrimSpace(tail), ".")
	if !perPlayer {
		switch tail {
		case "put a +1/+1 counter on it":
			return func(gs *GameState, src *Permanent, _ int, atk *Permanent) {
				if atk != nil && permanentOnBattlefield(gs, atk) {
					PutCountersTriggered(gs, atk, "+1/+1", 1, src)
				}
			}
		case "its controller gains 1 life":
			return func(gs *GameState, src *Permanent, _ int, atk *Permanent) {
				if atk != nil {
					GainLife(gs, atk.Controller, 1, sourceName(src))
				}
			}
		}
		return nil
	}
	switch {
	case tail == "that attacking player may create a tapped 2/2 black zombie creature token":
		return func(gs *GameState, src *Permanent, _ int, _ *Permanent) {
			seat := src.Controller
			CreateDoubledTokens(gs, seat, 1, src, func() *Permanent {
				tok := CreateCreatureToken(gs, seat, "Zombie Token", []string{"creature", "zombie", "pip:B"}, 2, 2)
				if tok != nil {
					tok.Tapped = true
					if tok.Card != nil {
						tok.Card.Colors = []string{"B"}
					}
				}
				return tok
			})
		}
	case strings.HasPrefix(tail, "that attacking player may discard a card"):
		// "If the player does, they draw a card" rides in a separate
		// static the exporter split off; it is part of this ability.
		return func(gs *GameState, src *Permanent, _ int, _ *Permanent) {
			seat := src.Controller
			s := gs.Seats[seat]
			if s == nil || len(s.Hand) == 0 {
				return
			}
			card := s.Hand[0]
			if s.Hat != nil {
				if picks := s.Hat.ChooseDiscard(gs, seat, s.Hand, 1); len(picks) > 0 && picks[0] != nil {
					card = picks[0]
				}
			}
			DiscardCard(gs, card, seat)
			DrawN(gs, seat, 1, src)
		}
	case tail == "that attacking player may tap or untap target permanent of their choice":
		// The attacking player taps the enchanted player's best untapped
		// creature (a potential blocker) when they can target one.
		return func(gs *GameState, src *Permanent, enchanted int, _ *Permanent) {
			if enchanted < 0 || enchanted >= len(gs.Seats) || gs.Seats[enchanted] == nil {
				return
			}
			var best *Permanent
			for _, p := range gs.Seats[enchanted].Battlefield {
				if p == nil || p.Tapped || p.PhasedOut || !p.IsCreature() || !CanBeTargetedBy(gs, p, src.Controller) {
					continue
				}
				if best == nil || p.Power() > best.Power() {
					best = p
				}
			}
			if best != nil {
				tapPermanentR179(gs, best, src)
			}
		}
	}
	return nil
}
