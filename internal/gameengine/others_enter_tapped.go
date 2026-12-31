package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// others_enter_tapped.go — statics that make OTHER permanents enter tapped
// (CR 614.1d replacement effects that modify how a permanent enters):
//
//	Authority of the Consuls, Imposing Sovereign, Urabrask the Hidden,
//	Kinjalli's Sunwing  "Creatures your opponents control enter tapped."
//	Thalia, Heretic Cathar  "Creatures and nonbasic lands your opponents
//	                        control enter tapped."
//	Kismet, Frozen Aether, Loxodon Gatekeeper  "Artifacts, creatures, and
//	                        lands your opponents control enter tapped."
//	Archon of Emeria    "Nonbasic lands your opponents control enter tapped."
//	Orb of Dreams, Root Maze, False Floor, Zhao  (no controller clause)
//
// The export files them as opp_creatures_enter_tapped / opp_enter_tapped /
// global_enter_tapped statics with the sentence as Raw, and nothing read
// them: a hasty creature entered untapped under Authority of the Consuls.
// The kinds of entering permanent are read from the sentence. One-shot
// wordings ("until your next turn, …" — Cone of Cold) and ones naming
// someone else ("creatures enchanted player controls", "they") are left
// alone. The static's own permanent is not affected by itself.

type othersEnterTappedSpec struct {
	oppOnly bool
	types   []string // "artifact", "creature", "land", "nonbasic land", "permanent"
}

var othersEnterTappedKinds = map[string]bool{
	"opp_creatures_enter_tapped": true,
	"opp_enter_tapped":           true,
	"global_enter_tapped":        true,
}

func parseOthersEnterTapped(raw string) (othersEnterTappedSpec, bool) {
	s := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	spec := othersEnterTappedSpec{}
	if !strings.HasSuffix(s, " enter tapped") || strings.Contains(s, "until ") ||
		strings.Contains(s, "enchanted player") || strings.HasPrefix(s, "they ") {
		return spec, false
	}
	s = strings.TrimSuffix(s, " enter tapped")
	for _, who := range []string{" your opponents control", " played by your opponents"} {
		if strings.HasSuffix(s, who) {
			spec.oppOnly = true
			s = strings.TrimSuffix(s, who)
		}
	}
	s = strings.ReplaceAll(s, ", and ", ", ")
	s = strings.ReplaceAll(s, " and ", ", ")
	for _, part := range strings.Split(s, ",") {
		switch strings.TrimSpace(part) {
		case "artifacts":
			spec.types = append(spec.types, "artifact")
		case "creatures":
			spec.types = append(spec.types, "creature")
		case "lands":
			spec.types = append(spec.types, "land")
		case "nonbasic lands":
			spec.types = append(spec.types, "nonbasic land")
		case "permanents":
			spec.types = append(spec.types, "permanent")
		default:
			return othersEnterTappedSpec{}, false
		}
	}
	return spec, len(spec.types) > 0
}

func (spec othersEnterTappedSpec) covers(gs *GameState, p *Permanent) bool {
	for _, t := range spec.types {
		switch t {
		case "permanent":
			return true
		case "creature":
			if gs.IsCreatureOf(p) {
				return true
			}
		case "nonbasic land":
			if gs.HasTypeOf(p, "land") && !gs.HasSupertypeOf(p, "basic") && !cardHasType(p.Card, "basic") {
				return true
			}
		default:
			if gs.HasTypeOf(p, t) {
				return true
			}
		}
	}
	return false
}

// applyOthersEnterTapped taps perm as it enters if a permanent on the
// battlefield says permanents like it enter tapped.
func applyOthersEnterTapped(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || perm.Tapped {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == nil || q == perm || q.Card == nil || q.Card.AST == nil || q.PhasedOut || IsFaceDown(q) {
				continue
			}
			for _, ab := range q.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st.Modification == nil || !othersEnterTappedKinds[st.Modification.ModKind] {
					continue
				}
				spec, ok := parseOthersEnterTapped(st.Raw)
				if !ok || (spec.oppOnly && perm.Controller == q.Controller) || !spec.covers(gs, perm) {
					continue
				}
				if gs.HasLostAllAbilities(q) {
					continue
				}
				perm.Tapped = true
				if perm.Flags == nil {
					perm.Flags = map[string]int{}
				}
				perm.Flags["enters_tapped"] = 1
				gs.LogEvent(Event{
					Kind:   "enters_tapped",
					Seat:   perm.Controller,
					Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{
						"by":   q.Card.DisplayName(),
						"path": "others_enter_tapped",
						"rule": "614.1d",
					},
				})
				return
			}
		}
	}
}
