package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Varchild, Betrayer of Kjeldor (#1513, tape r8 g702: no Survivor tokens
// were ever created; the card exports as a <long-tail> placeholder).
//
//	Whenever Varchild deals combat damage to a player, that player creates
//	that many 1/1 red Survivor creature tokens.
//	Survivors your opponents control can't block, and they can't attack you
//	or planeswalkers you control.
//	When Varchild leaves the battlefield, gain control of all Survivors.
//
// The Survivors are minted through the token pipeline (doublers,
// token_created). "Can't block" is stamped on each Survivor made under an
// opponent's control (the engine's blocker gate reads Flags["cant_block"])
// and lifted when Varchild leaves and its controller takes them; "can't
// attack you" the same way (gameengine.CantAttackSeatFlag).

func init() {
	registerVarchildBetrayerOfKjeldor(Global())
	AddResetHook(registerVarchildBetrayerOfKjeldor)
}

const varchildName = "Varchild, Betrayer of Kjeldor"

func registerVarchildBetrayerOfKjeldor(r *Registry) {
	// Only Varchild's own combat damage and its own leaving trigger these
	// (tape r17 g1605 #330-#340: they went on the stack for another
	// creature's damage and another creature dying).
	r.OnTriggerIf(varchildName, "combat_damage_player", varchildCombatDamage, varchildDealtDamage)
	r.OnTriggerIf(varchildName, "permanent_ltb", varchildLTB, varchildLeaves)
}

func varchildDealtDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	src, _ := ctx["source_perm"].(*gameengine.Permanent)
	return perm != nil && src == perm
}

func varchildLeaves(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	leaving, _ := ctx["perm"].(*gameengine.Permanent)
	return perm != nil && leaving == perm
}

func varchildCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "varchild_survivors"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	if src, _ := ctx["source_perm"].(*gameengine.Permanent); src != perm {
		return
	}
	def, ok := ctx["defender_seat"].(int)
	amount, _ := ctx["amount"].(int)
	if !ok || def < 0 || def >= len(gs.Seats) || gs.Seats[def] == nil || amount <= 0 {
		return
	}
	toks := mintTokens(gs, def, amount, perm, false, func() *gameengine.Card {
		return &gameengine.Card{
			Name:          "Survivor Token",
			Owner:         def,
			Types:         []string{"token", "creature", "survivor"},
			Colors:        []string{"R"},
			BasePower:     1,
			BaseToughness: 1,
		}
	})
	if def != perm.Controller {
		for _, t := range toks {
			if t.Flags == nil {
				t.Flags = map[string]int{}
			}
			t.Flags["cant_block"] = 1
			// "... and they can't attack you" (tape r20 g1905).
			t.Flags[gameengine.CantAttackSeatFlag(perm.Controller)] = 1
		}
	}
	emit(gs, slug, varchildName, map[string]interface{}{
		"seat": perm.Controller, "player": def, "survivors": len(toks),
	})
}

func varchildLTB(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	if leaving, _ := ctx["perm"].(*gameengine.Permanent); leaving != perm {
		return
	}
	me := perm.Controller
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range append([]*gameengine.Permanent(nil), s.Battlefield...) {
			if p == nil || p.Card == nil || !cardIsSurvivor(p.Card) {
				continue
			}
			if p.Controller != me {
				gameengine.ApplyControlChange(gs, p, me)
			}
			if p.Flags != nil {
				delete(p.Flags, "cant_block")
				delete(p.Flags, gameengine.CantAttackSeatFlag(me))
			}
		}
	}
}

func cardIsSurvivor(c *gameengine.Card) bool {
	for _, t := range c.Types {
		if strings.EqualFold(t, "survivor") {
			return true
		}
	}
	return false
}
