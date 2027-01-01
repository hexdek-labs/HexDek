package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// becomes_target_self.go — "When this creature becomes the target of a
// spell or ability, sacrifice it." (the Illusions: Phantasmal Bear,
// Phantasmal Dragon; and the ability Phantasmal Image's copy gains).
//
// The "targeted" event reached only per_card handlers, and by card name,
// so the printed AST trigger of the targeted permanent never fired, and a
// Phantasmal Image (which carries the copied creature's name) could never
// be found. When a spell is cast or an ability is put on the stack with
// targets, each targeted permanent's own "becomes the target of a spell or
// ability" triggers go on the stack.
// FlagSacrificeWhenTargeted marks a permanent that has gained that
// ability (Phantasmal Image's copy, CR 707.9b exception).

// FlagSacrificeWhenTargeted: the permanent has "When this creature becomes
// the target of a spell or ability, sacrifice it."
const FlagSacrificeWhenTargeted = "sacrifice_when_targeted"

func fireSelfBecomesTargetTriggers(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || !permanentOnBattlefield(gs, p) || p.PhasedOut || gs.HasLostAllAbilities(p) {
		return
	}
	if p.Flags != nil && p.Flags[FlagSacrificeWhenTargeted] > 0 {
		PushTriggeredAbility(gs, p, &gameast.Sacrifice{Query: gameast.Filter{Base: "self", Quantifier: "one"}})
	}
	if p.Card.AST == nil {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		tr, ok := ab.(*gameast.Triggered)
		if !ok || tr.Effect == nil {
			continue
		}
		raw := strings.ToLower(tr.Raw)
		if !strings.Contains(raw, "becomes the target of a spell or ability") ||
			!(strings.HasPrefix(raw, "when this") || strings.HasPrefix(raw, "whenever this") || strings.HasPrefix(raw, "when ~") || strings.HasPrefix(raw, "whenever ~")) {
			continue
		}
		PushTriggeredAbility(gs, p, tr.Effect)
	}
}

// fireSelfBecomesTargetForAll fires for each distinct targeted permanent.
func fireSelfBecomesTargetForAll(gs *GameState, targets []Target) {
	seen := map[*Permanent]bool{}
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && !seen[t.Permanent] {
			seen[t.Permanent] = true
			fireSelfBecomesTargetTriggers(gs, t.Permanent)
		}
	}
}
