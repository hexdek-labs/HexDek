package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// curse_attacked.go — "Whenever enchanted player is attacked, <effect>.
// Each opponent attacking that player does the same." (Curse of Opulence,
// Curse of Verbosity, Curse of Disturbance, Curse of Vitality).
//
// The trigger names no attacking creature, so the classified attack
// dispatch (attack_trigger_dispatch.go) classified it unknown and these
// Curses never triggered (tape r4 g301: Curse of Verbosity, attacked four
// times, never drew). It triggers once per combat in which one or more
// creatures attack the enchanted player: the Curse's controller gets the
// effect, and so does each opponent of theirs who is attacking that
// player.

// fireEnchantedPlayerAttacked returns true when ab is this trigger shape
// (handled, whether or not it fired this combat).
func fireEnchantedPlayerAttacked(gs *GameState, perm *Permanent, ab *gameast.Triggered, declared []*Permanent) bool {
	if ab == nil || !strings.HasPrefix(strings.ToLower(strings.TrimSpace(ab.Raw)), "whenever enchanted player is attacked") {
		return false
	}
	seat, ok := EnchantedPlayer(gs, perm)
	if !ok || ab.Effect == nil {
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
	if len(attacking) == 0 {
		return true
	}
	gs.LogEvent(Event{
		Kind: "trigger_fires", Seat: perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"event":            "enchanted_player_attacked",
			"enchanted_player": seat,
			"rule":             "603.2",
		},
	})
	PushTriggeredAbilityNode(gs, perm, ab)
	// "Each opponent attacking that player does the same."
	if curseDoesTheSame(perm) {
		for _, s := range apnapOrder(gs) {
			if !attacking[s] || s == perm.Controller || gs.Seats[s] == nil || gs.Seats[s].Lost {
				continue
			}
			proxy := *perm
			proxy.Controller = s
			proxy.Flags = map[string]int{}
			PushTriggeredAbilityNode(gs, &proxy, ab)
		}
	}
	return true
}

// curseDoesTheSame: the Curse also rewards each opponent attacking the
// enchanted player.
func curseDoesTheSame(perm *Permanent) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return false
	}
	for _, a := range perm.Card.AST.Abilities {
		if st, ok := a.(*gameast.Static); ok && strings.Contains(strings.ToLower(st.Raw), "attacking that player does the same") {
			return true
		}
	}
	return false
}
