package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// placeholder_targets.go — the target a placeholder-AST card's spell or
// activated ability requires, read from its oracle text.
//
// Cards whose text did not parse export as a "<per-card:...>" /
// "<long-tail:...>" placeholder; a per_card handler implements them. The
// engine's target machinery reads targets off AST filters, so for these it
// saw none: The Black Gate and Minas Morgul were activated with no
// creature anywhere, and Reality Shift was cast with no target announced,
// so its handler (which reads item.Targets) failed even with creatures on
// the battlefield (tape r5, #1465 pattern 2; CR 601.2c, 602.2b). astload
// keeps the oracle text of exactly these cards (CardAST.OracleText).

// placeholderTargetRE matches the first required single target in an
// ability sentence. "Up to one target" and "any number of target" are
// optional; "target creature card" is a card in a zone — both are left
// alone.
var placeholderTargetRE = regexp.MustCompile(`(^|[^a-z])(up to one |any number of |one or two )?target (creature|artifact|enchantment|land|planeswalker|permanent|player|opponent)( card)?( you control| an opponent controls| you don't control)?`)

// placeholderTargetFilter reads the first target phrase of one ability
// sentence.
func placeholderTargetFilter(text string) (gameast.Filter, bool) {
	m := placeholderTargetRE.FindStringSubmatch(strings.ToLower(text))
	if m == nil || m[2] != "" || m[4] != "" {
		return gameast.Filter{}, false
	}
	f := gameast.Filter{Base: m[3], Quantifier: "one", Targeted: true}
	switch m[5] {
	case " you control":
		f.YouControl = true
	case " an opponent controls", " you don't control":
		f.OpponentControls = true
	}
	return f, true
}

// placeholderAbilityText reports whether an ability's own text is a
// stand-in for the real oracle text.
func placeholderAbilityText(raw string) bool {
	return strings.HasPrefix(strings.TrimSpace(raw), "<")
}

// placeholderSpellTargetFilter: the required target of an instant or
// sorcery whose spell text is a placeholder — the first sentence of its
// first oracle line that is not a keyword line.
func placeholderSpellTargetFilter(card *Card) (gameast.Filter, bool) {
	if card == nil || card.AST == nil || card.AST.OracleText == "" {
		return gameast.Filter{}, false
	}
	if !cardHasType(card, "instant") && !cardHasType(card, "sorcery") {
		return gameast.Filter{}, false
	}
	for _, line := range perCardOracleTexts(card.AST.OracleText) {
		if strings.Contains(line, "choose one") || strings.Contains(line, "choose two") ||
			strings.Contains(line, "•") || strings.HasPrefix(line, "if ") {
			return gameast.Filter{}, false
		}
		if !strings.Contains(line, " ") && !strings.Contains(line, "target") {
			continue // a bare keyword ("flash")
		}
		if i := strings.Index(line, ". "); i >= 0 {
			line = line[:i]
		}
		return placeholderTargetFilter(line)
	}
	return gameast.Filter{}, false
}

// placeholderActivatedTargetFilter: the required target of activated
// ability abilityIdx when that ability's text is a placeholder. The
// card's activated abilities and its oracle "cost: effect" lines are
// matched by order, only when their counts agree.
func placeholderActivatedTargetFilter(card *Card, abilityIdx int) (gameast.Filter, bool) {
	if card == nil || card.AST == nil || card.AST.OracleText == "" ||
		abilityIdx < 0 || abilityIdx >= len(card.AST.Abilities) {
		return gameast.Filter{}, false
	}
	act, ok := card.AST.Abilities[abilityIdx].(*gameast.Activated)
	if !ok || !activatedIsPlaceholder(act) {
		return gameast.Filter{}, false
	}
	ordinal, total := 0, 0
	for i, ab := range card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			if i == abilityIdx {
				ordinal = total
			}
			total++
		}
	}
	var lines []string
	for _, line := range perCardOracleTexts(card.AST.OracleText) {
		if i := strings.Index(line, ": "); i > 0 && !strings.HasPrefix(line, "when") &&
			!strings.HasPrefix(line, "at the beginning") {
			lines = append(lines, line[i+2:])
		}
	}
	if len(lines) != total {
		return gameast.Filter{}, false
	}
	effect := lines[ordinal]
	if i := strings.Index(effect, ". "); i >= 0 && !strings.Contains(effect[:i], "target") {
		// "Choose a player ... . Target creature ..." — the target sits in
		// the second sentence (The Black Gate).
		effect = effect[i+2:]
	}
	return placeholderTargetFilter(effect)
}

func activatedIsPlaceholder(act *gameast.Activated) bool {
	if act == nil {
		return false
	}
	if placeholderAbilityText(act.Raw) {
		return true
	}
	if m, ok := act.Effect.(*gameast.ModificationEffect); ok && len(m.Args) > 0 {
		if s, ok := m.Args[0].(string); ok && placeholderAbilityText(s) {
			return true
		}
	}
	return false
}

// ActivationTargetsAvailable reports whether activated ability abilityIdx
// of perm has a legal target for every target it requires (as far as the
// engine can tell; unknown shapes report true). Used by the AI's option
// builder so it doesn't pick an ability the engine will reject.
func ActivationTargetsAvailable(gs *GameState, seatIdx int, perm *Permanent, abilityIdx int) bool {
	if gs == nil || perm == nil || perm.Card == nil || perm.Card.AST == nil ||
		abilityIdx < 0 || abilityIdx >= len(perm.Card.AST.Abilities) {
		return true
	}
	act, ok := perm.Card.AST.Abilities[abilityIdx].(*gameast.Activated)
	if !ok {
		return true
	}
	if avail, known := activationPolicyTargets(gs, seatIdx, perm, abilityIdx); known {
		return avail
	}
	f, ok := requiredTargetFilter(&StackItem{Source: perm, Effect: act.Effect})
	if !ok {
		f, ok = placeholderActivatedTargetFilter(perm.Card, abilityIdx)
	}
	if !ok {
		return true
	}
	return len(PickTarget(gs, perm, f)) > 0
}
