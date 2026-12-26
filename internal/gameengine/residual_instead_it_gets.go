package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_instead_it_gets.go — "Target creature gets +2/+2 until end of
// turn. If it's a Human, instead it gets +3/+3 and gains indestructible
// until end of turn." (Flare of Faith; tape r12 g1102 #590: Lyse Hext, a
// Human, got +2/+2 and no indestructible).
//
// The rider is an if_intervening_tail with a card_type_check condition,
// which spell bodies did not promote. It now runs (decided against the
// spell's target), and "instead it gets +A/+B ... until end of turn"
// replaces the buff the previous sentence gave that target.

var reInsteadItGets = regexp.MustCompile(`^instead it gets \+(\d+)/\+(\d+)(?: and gains ([a-z ,]+?))? until end of turn$`)

func resolveInsteadItGetsResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reInsteadItGets.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || gs == nil {
		return false
	}
	target := announcedPermanentTarget(gs)
	if target == nil {
		target = chainReferentPermanent(gs)
	}
	if target == nil {
		return false
	}
	p, _ := strconv.Atoi(m[1])
	t, _ := strconv.Atoi(m[2])
	replaced := false
	for i := len(target.Modifications) - 1; i >= 0; i-- {
		if target.Modifications[i].Duration == "until_end_of_turn" {
			target.Modifications[i].Power = p
			target.Modifications[i].Toughness = t
			replaced = true
			break
		}
	}
	if !replaced {
		target.Modifications = append(target.Modifications, Modification{
			Power: p, Toughness: t, Duration: "until_end_of_turn", Timestamp: gs.NextTimestamp(),
		})
	}
	var kws []string
	if m[3] != "" {
		kws = parseGrantableKeywords(m[3])
		for _, kw := range kws {
			target.GrantedAbilities = append(target.GrantedAbilities, kw)
		}
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "buff",
		Source: sourceName(src),
		Amount: p,
		Details: map[string]interface{}{
			"target_card": target.Card.DisplayName(),
			"power":       p,
			"toughness":   t,
			"instead":     true,
			"keywords":    kws,
		},
	})
	return true
}
