package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// targeting_life_tax.go — "Spells your opponents cast that target this
// creature cost an additional 3 life to cast." (Terror of the Peaks). An
// additional cost (CR 601.2f) set by the target (601.2c comes first); the
// card's text is a placeholder no handler read, so targeting Terror was
// free. The caster pays the life once the spell's targets are announced.
//
// Mana taxes of the same shape (Icefall Regent, Sphinx of New Prahv:
// "... cost {2} more to cast") are not handled here: they change how much
// mana is paid, which this engine settles before targets are chosen.

var reTargetingLifeTax = regexp.MustCompile(`spells your opponents cast that target (?:this creature|this permanent|~) cost an additional (\d+) life to cast`)

// targetingLifeTax is the life caster must pay for a spell with targets.
func targetingLifeTax(gs *GameState, caster int, targets []Target) int {
	if gs == nil {
		return 0
	}
	total := 0
	seen := map[*Permanent]bool{}
	for _, t := range targets {
		p := t.Permanent
		if t.Kind != TargetKindPermanent || p == nil || p.Card == nil || seen[p] || p.Controller == caster {
			continue
		}
		seen[p] = true
		if gs.HasLostAllAbilities(p) || IsFaceDown(p) {
			continue
		}
		// A placeholder card keeps its printed text on the AST.
		text := OracleTextLower(p.Card)
		if p.Card.AST != nil && p.Card.AST.OracleText != "" {
			text = strings.ToLower(p.Card.AST.OracleText)
		}
		if m := reTargetingLifeTax.FindStringSubmatch(text); m != nil {
			n, _ := strconv.Atoi(m[1])
			total += n
		}
	}
	return total
}

// payTargetingLifeTax charges the caster of item its targeting life tax.
func payTargetingLifeTax(gs *GameState, caster int, item *StackItem) {
	if item == nil || item.Card == nil {
		return
	}
	n := targetingLifeTax(gs, caster, item.Targets)
	if n <= 0 {
		return
	}
	LoseLife(gs, caster, n, item.Card.DisplayName())
	gs.LogEvent(Event{
		Kind:   "pay_life",
		Seat:   caster,
		Source: item.Card.DisplayName(),
		Amount: n,
		Details: map[string]interface{}{
			"reason": "targeting_tax",
			"rule":   "601.2f",
		},
	})
}
