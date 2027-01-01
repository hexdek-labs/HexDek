package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// protection_from_scope.go — "target creature you control gains protection
// from the color of your choice until end of turn" (Stave Off, Redeem the
// Lost, Faith's Shield, Apostle's Blessing's "artifacts or ... the color of
// your choice", Angelic Intervention's "colorless or ...", Eldritch
// Immunity's "each color"). The exporter types the sentence as
// protection_from_scope [subject, quality]; a spell with only that sentence
// had no body and nothing read the kind. The quality is granted for the
// turn the way Mother of Runes' grant is (GrantedAbilities, cleared at
// end of turn; CR 702.16).

const protectionFromScopeKind = "protection_from_scope"

func resolveProtectionFromScope(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || e == nil || len(e.Args) < 2 {
		return false
	}
	subj, _ := e.Args[0].(string)
	qual, _ := e.Args[1].(string)
	subj, qual = strings.ToLower(strings.TrimSpace(subj)), strings.ToLower(strings.TrimSpace(qual))
	var target *Permanent
	switch {
	case subj == "this creature" || subj == "~" || subj == "this permanent":
		target = src
	case strings.HasPrefix(subj, "target "):
		for _, t := range gs.announcedTargets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
				target = t.Permanent
				break
			}
		}
	}
	if target == nil || !permanentOnBattlefield(gs, target) {
		return false
	}
	// "artifacts or from the color of your choice" / "colorless or from
	// the color of your choice": one of the listed qualities is chosen; the
	// color is the useful one against a colored threat.
	if strings.HasSuffix(qual, "the color of your choice") {
		var card *Card
		if src != nil {
			card = src.Card
		}
		color := chooseProtectionColor(gs, controllerSeat(src), card, target)
		word := colorWordOf[color]
		if word == "" {
			return false
		}
		qual = word
	}
	switch {
	case qual == "each color" || qual == "all colors" || qual == "everything" || colorWords[qual] != "":
	default:
		if _, ok := protectionTypeKey(qual); !ok {
			return false
		}
	}
	target.GrantedAbilities = append(target.GrantedAbilities, "protection from "+qual)
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{Kind: "grant_ability", Seat: controllerSeat(src), Source: sourceName(src),
		Details: map[string]interface{}{"target_card": target.Card.DisplayName(), "ability": "protection from " + qual, "rule": "702.16"}})
	return true
}
