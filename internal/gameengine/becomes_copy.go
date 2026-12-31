package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// becomes_copy.go — "{2}, {T}: This land becomes a copy of target land,
// except it has this ability." (Thespian's Stage), "{2}: This artifact
// becomes a copy of target artifact, creature, enchantment, or land until
// end of turn." (Mirage Mirror), "{X}: ~ becomes a copy of target creature
// card in your graveyard with mana value X" (Lazav, Likeness Looter, The
// Mycosynth Gardens, Shifting Woodland, Mizzium Transreliquat, ...).
//
// The exporter writes these as a residual ("becomes_copy:subj=this
// land;target=target land") or as becomes_creature_subject [["copy",
// "copy of target ..."]]; neither was resolved, so the permanent never
// became anything. The ability's own permanent now becomes a copy (CR
// 707.2, layer 1) of the announced target, a permanent or a card, for the
// duration the text states; "except it has this ability" keeps the
// activated ability that did it (CR 707.9b).

var reBecomesCopySubj = regexp.MustCompile(`^becomes_copy:subj=(this land|this artifact|this creature|this permanent|this enchantment|~);target=`)

// selfBecomesCopy reports whether e is a "this permanent becomes a copy of
// target ..." effect (either export shape).
func selfBecomesCopy(e *gameast.ModificationEffect) bool {
	if e == nil {
		return false
	}
	switch e.ModKind {
	case "parsed_effect_residual":
		return reBecomesCopySubj.MatchString(strings.ToLower(modArgString(e.Args, 0)))
	case "becomes_creature_subject":
		for _, a := range e.Args {
			if pair, ok := a.([]interface{}); ok && len(pair) == 2 {
				if k, _ := pair[0].(string); k == "copy" {
					return true
				}
			}
		}
	}
	return false
}

// resolveSelfBecomesCopy makes src a copy of the resolving ability's
// target. Reports whether it applied.
func resolveSelfBecomesCopy(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || src == nil || src.Card == nil || !selfBecomesCopy(e) || !permanentOnBattlefield(gs, src) || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return false
	}
	var srcCard *Card
	for _, t := range it.Targets {
		switch {
		case t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent):
			srcCard = t.Permanent.Card
		case t.Card != nil:
			srcCard = t.Card
		}
		if srcCard != nil {
			break
		}
	}
	if srcCard == nil || srcCard == src.Card {
		return false
	}
	raw := ""
	var kept gameast.Ability
	if it.AbilityIdx >= 0 && src.Card.AST != nil && it.AbilityIdx < len(src.Card.AST.Abilities) {
		kept = src.Card.AST.Abilities[it.AbilityIdx]
		raw = strings.ToLower(abilityRaw(kept))
	}
	duration := DurationPermanent
	switch {
	case strings.Contains(raw, "until end of turn"):
		duration = DurationEndOfTurn
	case strings.Contains(raw, "until your next turn"):
		duration = DurationUntilYourNextTurn
	}
	copied := srcCard.DeepCopy()
	if copied == nil {
		return false
	}
	if kept != nil && strings.Contains(raw, "except it has this ability") {
		if copied.AST == nil {
			copied.AST = &gameast.CardAST{Name: copied.Name}
		} else {
			ast := *copied.AST
			ast.Abilities = append([]gameast.Ability(nil), ast.Abilities...)
			copied.AST = &ast
		}
		copied.AST.Abilities = append(copied.AST.Abilities, kept)
	}
	stand := &Permanent{Card: copied, Controller: src.Controller, Owner: srcCard.Owner, Flags: map[string]int{}, Counters: map[string]int{}}
	CopyPermanentLayered(gs, src, stand, duration)
	reportEffectOutcome(gs, true)
	return true
}
