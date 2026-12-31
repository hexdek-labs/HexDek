package gameengine

import (
	"regexp"
	"strings"
)

// residual_cant_be_targeted.go — "Target creature can't be the target of
// spells or abilities your opponents control this turn." (Vines of
// Vastwood). That is hexproof for the turn (CR 702.11b), given to the
// announced creature; the sentence was an unresolved residual, so an
// opponent's removal still resolved against the creature.

var reResCantBeTargetedEOT = regexp.MustCompile(`^(target creature(?: you control)?|that creature) can't be the target of spells or abilities your opponents control this turn$`)

func resolveCantBeTargetedEOTText(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if gs == nil || !reResCantBeTargetedEOT.MatchString(low) {
		return false
	}
	var target *Permanent
	if len(gs.resolvingItems) > 0 {
		if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil {
			for _, t := range it.Targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
					target = t.Permanent
					break
				}
			}
		}
	}
	if target == nil {
		return false
	}
	SetKeywordFlags(gs, target, "hexproof")
	target.Flags["kw_eot:hexproof"] = 1
	gs.InvalidateCharacteristicsCache()
	if len(gs.pronounFrames) > 0 {
		gs.pronounFrames[len(gs.pronounFrames)-1] = target // "that creature gets +4/+4"
	}
	chainRecordPerms(gs, []*Permanent{target})
	reportEffectOutcome(gs, true)
	return true
}
