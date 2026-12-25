package gameengine

import (
	"regexp"
	"strings"
)

// residual_defender_count_damage.go — "Whenever this creature attacks, it
// deals damage to defending player equal to the number of artifacts they
// control." (Generous Plunderer; tape r7 g602 #955, #1133, #1491, #1879:
// parsed_effect_residual, no damage, with the defender controlling 5+
// artifacts.)
//
// Counts permanents of the named card type the defending player controls
// and deals that much damage to them from the attacking source.

var reResDefenderCountDamage = regexp.MustCompile(`^(?:it|~|this creature) deals damage to defending player equal to the number of (artifacts|creatures|lands|enchantments|planeswalkers|permanents) (?:they|that player) controls?\.?$`)

func resolveDefenderCountDamageResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResDefenderCountDamage.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil || gs == nil || src == nil {
		return false
	}
	def, ok := AttackerDefender(src)
	if !ok || def < 0 || def >= len(gs.Seats) || gs.Seats[def] == nil || gs.Seats[def].Lost {
		return true // understood; not attacking a player
	}
	typ := strings.TrimSuffix(m[1], "s")
	n := 0
	for _, p := range gs.Seats[def].Battlefield {
		if p == nil || p.PhasedOut {
			continue
		}
		if typ == "permanent" || gs.HasTypeOf(p, typ) {
			n++
		}
	}
	if n > 0 {
		DealDamage(gs, def, n, sourceName(src))
	}
	gs.LogEvent(Event{
		Kind:    "damage",
		Seat:    controllerSeat(src),
		Target:  def,
		Source:  sourceName(src),
		Amount:  n,
		Details: map[string]interface{}{"basis": "defender_" + typ + "_count"},
	})
	return true
}
