package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_untap_trigger.go — "Enchanted creature has 'Whenever this
// creature becomes untapped, put two +1/+1 counters on it, then you gain 2
// life and draw a card. This ability triggers only once each turn.'"
// (Well Rested; tape r12 g1106: the enchanted Reckless Fireweaver untapped
// three times without a trigger).
//
// The Aura's grant exports as aura_inline_ability with the quoted ability
// as plain text, and nothing grants an AST ability onto the enchanted
// permanent. As with the granted attack / combat-damage triggers
// (attached_granted_damage_trigger.go), the untap transition dispatches
// it here: the creature that became untapped is the trigger's source
// ("this creature", "it"), and each ", then" step resolves through the
// residual grammar. "This ability triggers only once each turn" is kept
// per Aura.

const grantedUntapPrefix = "whenever this creature becomes untapped, "

func fireGrantedUntapTriggers(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || perm.Tapped {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, a := range s.Battlefield {
			if a == nil || a.AttachedTo != perm || a.Card == nil || a.Card.AST == nil || a.PhasedOut {
				continue
			}
			for _, ab := range a.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st.Modification == nil || st.Modification.ModKind != "aura_inline_ability" {
					continue
				}
				clause := strings.ToLower(strings.TrimSpace(strings.Trim(firstStringArg(st.Modification.Args), `"`)))
				if !strings.HasPrefix(clause, grantedUntapPrefix) {
					continue
				}
				body := clause[len(grantedUntapPrefix):]
				oncePerTurn := strings.Contains(body, "this ability triggers only once each turn")
				if i := strings.Index(body, ". "); i >= 0 {
					body = body[:i]
				}
				body = strings.TrimSuffix(strings.TrimSpace(body), ".")
				if body == "" {
					continue
				}
				if oncePerTurn {
					if a.Flags == nil {
						a.Flags = map[string]int{}
					}
					if a.Flags["granted_untap_trigger_turn"] == gs.Turn {
						continue
					}
					a.Flags["granted_untap_trigger_turn"] = gs.Turn
				}
				var items []gameast.Effect
				for _, step := range grantedTriggerSteps(body) {
					items = append(items, &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{step}})
				}
				trig := &gameast.Triggered{
					Trigger: gameast.Trigger{Event: "becomes_untapped"},
					Effect:  &gameast.Sequence{Items: items},
					Raw:     grantedUntapPrefix + body,
				}
				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: perm.Controller, Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{"event": "becomes_untapped", "granted_by": a.Card.DisplayName()},
				})
				PushTriggeredAbilityNode(gs, perm, trig)
			}
		}
	}
}

// grantedTriggerSteps splits a granted ability's effect into the sentences
// the residual grammar reads: ", then" steps, "you gain N life and draw a
// card" into its two halves, and "it" (the creature the ability is on)
// spelled as "this creature".
func grantedTriggerSteps(body string) []string {
	var out []string
	for _, step := range strings.Split(body, ", then ") {
		step = strings.TrimSpace(step)
		if s, ok := strings.CutSuffix(step, " on it"); ok {
			step = s + " on this creature"
		}
		if strings.HasPrefix(step, "you gain ") && strings.Contains(step, " life and draw ") {
			i := strings.Index(step, " and draw ")
			out = append(out, step[:i], step[i+len(" and "):])
			continue
		}
		out = append(out, step)
	}
	return out
}
