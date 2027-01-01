package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// each_destroy_qualifiers.go — "{X}: Destroy each nonland permanent with
// mana value X whose controller was dealt combat damage by this creature
// this turn." (Steel Hellkite; Hope of Ghirapur's "whose controller was
// dealt combat damage by ~ this turn" kin). The exporter keeps only
// "each nonland permanent", so the ability destroyed every nonland
// permanent on the table, its controller's and itself included. The two
// qualifiers are read from the ability's own text and applied to the set.

const flagCombatDamagedSeatPrefix = "combat_damaged_seat_"

// noteCombatDamageToPlayer records that src dealt combat damage to seat
// this turn (a gs.Turn+1 stamp, so it lapses on its own).
func noteCombatDamageToPlayer(gs *GameState, src *Permanent, seat int) {
	if gs == nil || src == nil {
		return
	}
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	src.Flags[flagCombatDamagedSeatPrefix+strconv.Itoa(seat)] = gs.Turn + 1
}

func dealtCombatDamageThisTurn(gs *GameState, src *Permanent, seat int) bool {
	return src != nil && src.Flags != nil && src.Flags[flagCombatDamagedSeatPrefix+strconv.Itoa(seat)] == gs.Turn+1
}

// abilityRawFor finds the text of src's ability whose effect is e.
func abilityRawFor(src *Permanent, e gameast.Effect) string {
	if src == nil || src.Card == nil || src.Card.AST == nil {
		return ""
	}
	for _, ab := range src.Card.AST.Abilities {
		switch v := ab.(type) {
		case *gameast.Activated:
			if v.Effect == e {
				return strings.ToLower(v.Raw)
			}
		case *gameast.Triggered:
			if v.Effect == e {
				return strings.ToLower(v.Raw)
			}
		}
	}
	return ""
}

// eachDestroyQualifiers narrows a "destroy each ..." set by the qualifiers
// its ability's text carries and the filter dropped.
func eachDestroyQualifiers(gs *GameState, src *Permanent, e *gameast.Destroy, perms []*Permanent) []*Permanent {
	if e == nil || e.Target.Quantifier != "each" {
		return perms
	}
	raw := abilityRawFor(src, e)
	if raw == "" {
		return perms
	}
	damaged := strings.Contains(raw, "whose controller was dealt combat damage by this creature this turn") ||
		strings.Contains(raw, "whose controller was dealt combat damage by ~ this turn")
	mvX := strings.Contains(raw, "with mana value x")
	if !damaged && !mvX {
		return perms
	}
	x := 0
	if gs.Flags != nil {
		x = gs.Flags["x"]
	}
	var out []*Permanent
	for _, p := range perms {
		if p == nil {
			continue
		}
		if damaged && !dealtCombatDamageThisTurn(gs, src, p.Controller) {
			continue
		}
		if mvX && (p.Card == nil || ManaCostOf(p.Card) != x) {
			continue
		}
		out = append(out, p)
	}
	return out
}
