package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTovolarDireOverlord wires Tovolar, Dire Overlord (DFC front).
//
// Oracle text (front: Tovolar, Dire Overlord):
//
//	{1}{R}{G}
//	Legendary Creature — Human Werewolf
//	Whenever a Wolf or Werewolf you control deals combat damage to a
//	  player, draw a card.
//	At the beginning of your upkeep, if you control three or more Wolves
//	  and/or Werewolves, it becomes night. Then transform any number of
//	  Human Werewolves you control.
//	Daybound
//
// Back (Tovolar, the Midnight Scourge):
//
//	Whenever a Wolf or Werewolf you control deals combat damage to a
//	  player, draw a card.
//	{X}{R}{G}: Target Wolf or Werewolf you control gets +X/+0 and gains
//	  trample until end of turn.
//	Nightbound
//
// Both triggers state their condition up front (OnTriggerIf, CR 603.2 /
// 603.4), so neither goes on the stack for another player's creature or
// upkeep, nor in Tovolar's controller's upkeep with fewer than three
// Wolves/Werewolves (#1507, tape r6 g503). The combat-damage event carries
// the damage source as "source_perm"; the handler read "attacker_perm",
// which that event never sets, so it never drew (#1507).
func registerTovolarDireOverlord(r *Registry) {
	for _, name := range []string{"Tovolar, Dire Overlord", "Tovolar, Dire Overlord // Tovolar, the Midnight Scourge"} {
		r.OnTriggerIf(name, "creature_combat_damage_to_player", tovolarOnCombatDamage, tovolarCombatDamageCondition)
		r.OnTriggerIf(name, "upkeep_controller", tovolarUpkeepNight, tovolarUpkeepCondition)
	}
}

// tovolarDamageSource is the creature that dealt the combat damage.
func tovolarDamageSource(ctx map[string]interface{}) *gameengine.Permanent {
	if p, _ := ctx["source_perm"].(*gameengine.Permanent); p != nil {
		return p
	}
	p, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	return p
}

func tovolarIsWolfOrWerewolf(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	return p != nil && p.Card != nil && (gs.HasTypeOf(p, "wolf") || gs.HasTypeOf(p, "werewolf"))
}

func tovolarCombatDamageCondition(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if gs == nil || perm == nil || ctx == nil {
		return false
	}
	src := tovolarDamageSource(ctx)
	return src != nil && src.Controller == perm.Controller && tovolarIsWolfOrWerewolf(gs, src)
}

func tovolarWolfCount(gs *gameengine.GameState, seat int) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if tovolarIsWolfOrWerewolf(gs, p) {
			n++
		}
	}
	return n
}

func tovolarUpkeepCondition(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if gs == nil || perm == nil || ctx == nil {
		return false
	}
	activeSeat, ok := ctx["active_seat"].(int)
	return ok && activeSeat == perm.Controller && tovolarWolfCount(gs, perm.Controller) >= 3
}

func tovolarOnCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "tovolar_combat_damage_draw"
	if !tovolarCombatDamageCondition(gs, perm, ctx) {
		return
	}
	atk := tovolarDamageSource(ctx)
	drawOne(gs, perm.Controller, perm.Card.DisplayName())
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"attacker": atk.Card.DisplayName(),
	})
}

func tovolarUpkeepNight(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "tovolar_upkeep_night"
	// Intervening if, checked again on resolution (CR 603.4).
	if !tovolarUpkeepCondition(gs, perm, ctx) {
		return
	}
	count := tovolarWolfCount(gs, perm.Controller)
	gameengine.SetDayNight(gs, gameengine.DayNightNight, "tovolar_dire_overlord", "731")
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":  perm.Controller,
		"count": count,
	})
	tovolarTransformHumanWerewolves(gs, perm, ctx)
}
