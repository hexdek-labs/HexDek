package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attached_granted_damage_trigger.go — "Enchanted creature gets +1/+1 and
// has lifelink and 'Whenever this creature deals combat damage to a
// player, draw a card.'" (Staggering Insight; tape r7 g602 #149: Sram hit
// for 3, lifelink applied, no card drawn).
//
// The attachment-buff handler grants the evergreen keywords and drops the
// quoted ability (scaffold_attachment_buff_r63.go). Granting an AST
// ability onto another permanent has no general mechanism, so the quoted
// combat-damage-to-a-player trigger is dispatched here instead: when a
// creature deals combat damage to a player, each Aura or Equipment
// attached to it whose grant clause carries that quoted trigger puts it on
// the stack, with the creature as its source ("this creature") and the
// effect text resolved by the residual grammar.

var attachmentGrantKinds = map[string]bool{
	"aura_buff_grant": true, "equip_buff_grant": true, "aura_grant": true, "equip_grant": true,
}

const grantedCombatDamagePrefix = `"whenever this creature deals combat damage to a player, `

// grantedCombatDamageEffects returns the quoted combat-damage-to-a-player
// effect texts that p's attachments grant it.
func grantedCombatDamageEffects(gs *GameState, p *Permanent) []string {
	if gs == nil || p == nil {
		return nil
	}
	var out []string
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, a := range s.Battlefield {
			if a == nil || a.AttachedTo != p || a.Card == nil || a.Card.AST == nil || a.PhasedOut {
				continue
			}
			for _, ab := range a.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st.Modification == nil || !attachmentGrantKinds[st.Modification.ModKind] {
					continue
				}
				clause := strings.ToLower(firstStringArg(st.Modification.Args))
				i := strings.Index(clause, grantedCombatDamagePrefix)
				if i < 0 {
					continue
				}
				rest := clause[i+len(grantedCombatDamagePrefix):]
				if j := strings.Index(rest, `"`); j >= 0 {
					rest = rest[:j]
				}
				rest = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "."))
				if rest != "" {
					out = append(out, rest)
				}
			}
		}
	}
	return out
}

// fireGrantedCombatDamageTriggers pushes the attachment-granted
// "whenever this creature deals combat damage to a player" triggers.
func fireGrantedCombatDamageTriggers(gs *GameState, src *Permanent, amount, targetSeat int) {
	for _, eff := range grantedCombatDamageEffects(gs, src) {
		trig := &gameast.Triggered{
			Trigger: gameast.Trigger{Event: "deals_combat_damage"},
			Effect:  &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{eff}},
			Raw:     "whenever this creature deals combat damage to a player, " + eff,
		}
		gs.LogEvent(Event{
			Kind: "trigger_fires", Seat: src.Controller,
			Source: src.Card.DisplayName(), Amount: amount, Target: targetSeat,
			Details: map[string]interface{}{
				"event": "deals_combat_damage", "granted": true, "rule": "510.2",
			},
		})
		withTriggerEventCtx(gs, targetSeat, amount, func() {
			PushTriggeredAbilityNode(gs, src, trig)
		})
	}
}
