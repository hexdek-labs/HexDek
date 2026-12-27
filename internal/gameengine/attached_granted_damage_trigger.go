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

// attachmentInlineGrantKinds carry ONLY the quoted ability, without its
// quotes, in args[0]: "Enchanted creature has 'Whenever this creature deals
// combat damage to a player, draw a card.'" (Combat Research, Sixth Sense,
// Mischievous Catgeist, Mark of Sakiko, Security Bypass; tape r18 g1702 and
// r19 g1802: Combat Research's draw never fired) and "... 'Whenever this
// creature attacks, ...'" (Invocation of Saint Traft, Animal Friend,
// Ghostly Touch, Distracting Geist, Conformer Shuriken, ...).
var attachmentInlineGrantKinds = map[string]bool{
	"aura_inline_ability": true, "equip_inline_ability": true,
}

const grantedCombatDamagePrefix = `"whenever this creature deals combat damage to a player, `

// grantedCombatDamageEffects returns the quoted combat-damage-to-a-player
// effect texts that p's attachments grant it.
func grantedCombatDamageEffects(gs *GameState, p *Permanent) []string {
	return grantedQuotedTriggerEffects(gs, p, grantedCombatDamagePrefix)
}

const grantedAttackPrefix = `"whenever this creature attacks, `

// fireGrantedAttackTriggers pushes the attachment-granted "whenever this
// creature attacks" triggers of atk (Giant Inheritance: "Enchanted
// creature ... has 'Whenever this creature attacks, create a Monster Role
// token attached to up to one target attacking creature'"; tape r9 g803
// #1628-1630, no Role was ever created).
func fireGrantedAttackTriggers(gs *GameState, atk *Permanent) {
	fireRoleAttackTriggers(gs, atk)
	for _, eff := range grantedQuotedTriggerEffects(gs, atk, grantedAttackPrefix) {
		trig := &gameast.Triggered{
			Trigger: gameast.Trigger{Event: "attack"},
			Effect:  &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{eff}},
			Raw:     "whenever this creature attacks, " + eff,
		}
		gs.LogEvent(Event{
			Kind: "trigger_fires", Seat: atk.Controller, Source: atk.Card.DisplayName(),
			Details: map[string]interface{}{"event": "attack", "granted": true, "rule": "603.3a"},
		})
		PushTriggeredAbilityNode(gs, atk, trig)
	}
}

// grantedQuotedTriggerEffects returns the effect texts of the quoted
// "<prefix> <effect>." triggered abilities p's attachments grant it.
func grantedQuotedTriggerEffects(gs *GameState, p *Permanent, prefix string) []string {
	grantedCombatDamagePrefix := prefix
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
				if !ok || st.Modification == nil {
					continue
				}
				var clause string
				switch {
				case attachmentGrantKinds[st.Modification.ModKind]:
					clause = strings.ToLower(firstStringArg(st.Modification.Args))
				case attachmentInlineGrantKinds[st.Modification.ModKind]:
					// The quoted ability alone, quotes stripped.
					clause = `"` + strings.ToLower(strings.TrimSpace(firstStringArg(st.Modification.Args)))
				default:
					continue
				}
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

// soulbondGrantedOpponentDamageEffects returns the effects of "As long as
// ~ is paired with another creature, each of those creatures has
// 'Whenever this creature deals damage to an opponent, <effect>.'"
// (Tandem Lookout; tape r7 g606 #522, #750: the pair hit opponents many
// times and never drew) that apply to p: p is the soulbond creature or the
// creature it is paired with.
func soulbondGrantedOpponentDamageEffects(gs *GameState, p *Permanent) []string {
	const prefix = `each of those creatures has "whenever this creature deals damage to an opponent, `
	if gs == nil || p == nil {
		return nil
	}
	var out []string
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, sb := range s.Battlefield {
			if sb == nil || sb.Card == nil || sb.Card.AST == nil || sb.PhasedOut || !IsPaired(sb) {
				continue
			}
			if sb != p && soulbondPartner(gs, sb) != p {
				continue
			}
			for _, ab := range sb.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st.Modification == nil || st.Modification.ModKind != "conditional_static" {
					continue
				}
				raw := strings.ToLower(st.Raw)
				if !strings.Contains(raw, "is paired with another creature") {
					continue
				}
				i := strings.Index(raw, prefix)
				if i < 0 {
					continue
				}
				rest := raw[i+len(prefix):]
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
	effs := grantedCombatDamageEffects(gs, src)
	// Soulbond grants say "deals damage to an opponent": combat damage to
	// an opponent of the creature's controller counts.
	if targetSeat >= 0 && targetSeat != src.Controller {
		effs = append(effs, soulbondGrantedOpponentDamageEffects(gs, src)...)
	}
	for _, eff := range effs {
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
