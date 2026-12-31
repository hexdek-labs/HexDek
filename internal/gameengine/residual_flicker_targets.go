package gameengine

import (
	"regexp"
	"strings"
)

// residual_flicker_targets.go — "Exile two target artifacts, creatures,
// and/or lands you control, then return those cards to the battlefield
// under your control." (Ghostly Flicker, Flicker of Fate's kin, Displace,
// Turn to Mist). The sentence exported as residual text that nothing ran,
// so the spell did nothing. The targets announced as the spell was cast
// are the permanents flickered (FlickerPermanent: new objects, enter
// triggers fire).

var reResidualFlickerTargets = regexp.MustCompile(`^exile (?:(one|two|three|up to one|up to two|up to three) )?target ([a-z ,/]+?) you control, then return (?:it|them|that card|those cards) to the battlefield under (your|its owner's|their owners') control$`)

var flickerTargetCounts = map[string]int{"": 1, "one": 1, "two": 2, "three": 3, "up to one": 1, "up to two": 2, "up to three": 3}

func resolveResidualFlickerTargets(gs *GameState, src *Permanent, raw string) bool {
	m := reResidualFlickerTargets.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || gs == nil || src == nil {
		return false
	}
	n := flickerTargetCounts[m[1]]
	var kinds []string
	for _, w := range strings.FieldsFunc(m[2], func(r rune) bool { return r == ',' || r == '/' || r == ' ' }) {
		switch w {
		case "and", "or", "":
			continue
		}
		kinds = append(kinds, strings.TrimSuffix(w, "s"))
	}
	seat := src.Controller
	matches := func(p *Permanent) bool {
		if p == nil || p.Controller != seat || !IsEffectivelyOnBattlefield(gs, p) {
			return false
		}
		for _, k := range kinds {
			if k == "permanent" || gs.HasTypeOf(p, k) {
				return true
			}
		}
		return false
	}
	var picks []*Permanent
	for _, t := range gs.announcedTargets {
		if t.Kind == TargetKindPermanent && matches(t.Permanent) && len(picks) < n {
			picks = append(picks, t.Permanent)
		}
	}
	if len(picks) == 0 {
		return false
	}
	control := seat
	for _, p := range picks {
		if m[3] != "your" {
			control = p.Owner
		}
		FlickerPermanent(gs, p, control)
	}
	return true
}
