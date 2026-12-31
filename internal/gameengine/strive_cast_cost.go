package gameengine

import (
	"regexp"
)

// strive_cast_cost.go — "Strive — This spell costs {1}{W} more to cast for
// each target beyond the first." (strive is an ability word, CR 207.2c; the
// surcharge is part of the total cost, CR 601.2f). The strive helpers
// existed (keywords_strive.go) but the cast path never charged the extra
// cost, so a strive spell with three targets cost the same as one.

var reStriveCost = regexp.MustCompile(`strive\s*[—-]\s*this spell costs ((?:\{[^}]+\})+) more to cast for each target beyond the first`)

// strivePerExtraTarget is the strive surcharge per target beyond the first
// (its mana value), or 0.
func strivePerExtraTarget(card *Card) int {
	if card == nil || !HasStrive(card) {
		return 0
	}
	if m := reStriveCost.FindStringSubmatch(OracleTextLower(card)); m != nil {
		return cmcFromManaCostString(m[1])
	}
	return 0
}

// striveSurcharge is the additional cost for casting card with targets.
func striveSurcharge(card *Card, targets []Target) int {
	per := strivePerExtraTarget(card)
	if per <= 0 || len(targets) <= 1 {
		return 0
	}
	return per * (len(targets) - 1)
}
