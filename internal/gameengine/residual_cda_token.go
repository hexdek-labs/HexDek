package gameengine

import (
	"regexp"
)

// residual_cda_token.go — 'create a <colour> <subtype> creature token with
// "This token's power and toughness are each equal to the number of <noun>
// you control."' The quoted characteristic-defining ability made the whole
// sentence a parsed_effect_residual the token grammar refused, so nothing
// was created (tape r11: Hallowed Haunting made no Spirit Cleric). The
// token is minted through the ordinary token grammar and given the CDA as
// a layer-7a effect (CR 613.4a) through the self_calculated_pt machinery.

var reResidualCDAToken = regexp.MustCompile(
	`^(create .+? tokens?) with "this token's (power and toughness are each equal to the number of [a-z ]+ you control)\.?"$`)

func resolveResidualCDAToken(gs *GameState, src *Permanent, seat int, s string) bool {
	m := reResidualCDAToken.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	phrase := m[2]
	if _, ok := parseSelfCalcSpec(phrase); !ok {
		return false
	}
	spec, ok := parseResidualTokenSpec(m[1])
	if !ok || spec.predefined != "" || spec.pt != [2]int{0, 0} || spec.ptX {
		return false
	}
	before := map[*Permanent]bool{}
	for _, p := range gs.Seats[seat].Battlefield {
		before[p] = true
	}
	if !mintResidualTokenSpec(gs, src, seat, spec) {
		return false
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || before[p] || !p.IsToken() {
			continue
		}
		registerSelfCalcPTStatic(gs, p, []interface{}{"~'s " + phrase})
	}
	gs.InvalidateCharacteristicsCache()
	return true
}

