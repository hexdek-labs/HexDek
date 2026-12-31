package gameengine

// planeswalker_attack.go — attacking a planeswalker (CR 506.2, 508.1b) and
// damage to planeswalkers (CR 120.3c).
//
// The engine's attack declaration named a defending player only, and
// damage dealt to a planeswalker was marked on it like creature damage, so
// it never lost loyalty: a Lightning Bolt at Elspeth did nothing. Now:
//
//   - A hat that implements AttackPermanentChooser may point an attacker at
//     a planeswalker the defending player controls. The attacker records it
//     on the battle-attack flag the damage step already reads, and its
//     combat damage goes to that planeswalker (blocked: to the blockers,
//     trample excess to the planeswalker), through the creature-damage path
//     (prevention, lifelink, combat-damage triggers).
//   - Damage marked on a planeswalker removes that many loyalty counters
//     (state-based check before CR 704.5i). A planeswalker that is also a
//     creature keeps the marked damage too (CR 120.3c, 120.3e).

// AttackPermanentChooser is the optional hat extension for attacking a
// planeswalker: after the defending player is chosen, it may name one of
// that player's planeswalkers for attacker to attack (nil: the player).
type AttackPermanentChooser interface {
	ChooseAttackPermanent(gs *GameState, seatIdx int, attacker *Permanent, defenderSeat int) *Permanent
}

// setAttackedPlaneswalker records that attacker attacks pw (controlled by
// the defending player, who stays the defending player for blocks).
func setAttackedPlaneswalker(gs *GameState, attacker, pw *Permanent) bool {
	if attacker == nil || pw == nil || !gs.HasTypeOf(pw, "planeswalker") || !permanentOnBattlefield(gs, pw) {
		return false
	}
	if def, ok := AttackerDefender(attacker); !ok || def != pw.Controller {
		return false
	}
	if attacker.Flags == nil {
		attacker.Flags = map[string]int{}
	}
	attacker.Flags[flagDefenderBattleTS] = pw.Timestamp + 1
	gs.LogEvent(Event{
		Kind: "attack_planeswalker", Seat: attacker.Controller, Target: pw.Controller,
		Source: attacker.Card.DisplayName(),
		Details: map[string]interface{}{"planeswalker": pw.Card.DisplayName(), "rule": "508.1b"},
	})
	return true
}

// applyCombatDamageToAttacked deals an attacker's combat damage to the
// battle or planeswalker it attacks.
func applyCombatDamageToAttacked(gs *GameState, atk *Permanent, amount int, target *Permanent) {
	if IsBattle(target) {
		ApplyCombatDamageToBattle(gs, atk, amount, target)
		return
	}
	applyCombatDamageToCreature(gs, atk, amount, target)
}

// sbaPlaneswalkerDamage turns damage marked on planeswalkers into loyalty
// loss (CR 120.3c). Reports whether any loyalty was removed.
func sbaPlaneswalkerDamage(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.PhasedOut || !gs.HasTypeOf(p, "planeswalker") {
				continue
			}
			if p.Flags == nil {
				p.Flags = map[string]int{}
			}
			taken := p.Flags[flagPlaneswalkerDamageTaken]
			if p.MarkedDamage < taken {
				taken = p.MarkedDamage // damage was removed (cleanup)
			}
			delta := p.MarkedDamage - taken
			if delta <= 0 {
				p.Flags[flagPlaneswalkerDamageTaken] = taken
				continue
			}
			if p.Counters == nil {
				p.Counters = map[string]int{}
			}
			p.Counters["loyalty"] -= delta
			if p.Counters["loyalty"] < 0 {
				p.Counters["loyalty"] = 0
			}
			if gs.IsCreatureOf(p) {
				p.Flags[flagPlaneswalkerDamageTaken] = p.MarkedDamage
			} else {
				p.MarkedDamage = 0
				p.Flags[flagPlaneswalkerDamageTaken] = 0
			}
			gs.InvalidateCharacteristicsCache()
			gs.LogEvent(Event{
				Kind: "loyalty_damage", Seat: p.Controller, Source: p.Card.DisplayName(), Amount: delta,
				Details: map[string]interface{}{"loyalty_after": p.Counters["loyalty"], "rule": "120.3c"},
			})
			changed = true
		}
	}
	return changed
}

const flagPlaneswalkerDamageTaken = "planeswalker_damage_taken"
