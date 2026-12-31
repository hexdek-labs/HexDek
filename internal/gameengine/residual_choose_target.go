package gameengine

import (
	"regexp"
	"strings"
)

// residual_choose_target.go — "{T}: Choose target commander that entered
// this turn. Put a +1/+1 counter on it ..." (Forge of Heroes), "−6:
// Choose target artifact card in a graveyard or artifact on the
// battlefield. Create three tokens that are copies of it." (Daretti),
// "{3}, {T}: Choose target permanent you control. Draw a card, then ..."
//
// The first sentence only picks the target (announced with the ability,
// CR 115.1, 602.2b); the later sentences say "it" / "that permanent". The
// sentence was an unresolved residual and the continuation's "it" fell
// back to the ability's source (Forge of Heroes put the counter on itself).
// Choosing now names the announced permanent for the rest of the ability.

var reResChooseTarget = regexp.MustCompile(`^choose (?:up to one )?target [a-z ,'-]+$`)

func resolveChooseTargetText(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if gs == nil || !reResChooseTarget.MatchString(low) || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return false
	}
	for _, t := range it.Targets {
		if t.Kind != TargetKindPermanent || t.Permanent == nil || !permanentOnBattlefield(gs, t.Permanent) {
			continue
		}
		if len(gs.pronounFrames) > 0 {
			gs.pronounFrames[len(gs.pronounFrames)-1] = t.Permanent
		}
		chainRecordPerms(gs, []*Permanent{t.Permanent})
		reportEffectOutcome(gs, true)
		return true
	}
	return false
}
