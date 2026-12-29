package gameengine

import "strings"

// percard_cast_subject.go — does the cast spell match what the per_card
// trigger's printed condition casts?
//
// The cast-family scope gate (PerCardTriggerOutOfScope) only checked whose
// cast it was. Sai, Master Thopterist ("whenever you cast an artifact
// spell") then put a trigger on the stack for every spell its controller
// cast, and Rashmi and Ragavan ("whenever you cast your first spell during
// each of your turns") for every spell, not only the first (tape r7 g605,
// g606). Whether an ability triggers is decided when the event happens
// (CR 603.2), so the spell's characteristics are checked here.

// perCardCastSubjectMismatch reports whether every "cast" trigger
// condition on perm's card names a spell the cast one isn't. Any
// condition it cannot read keeps the push.
func perCardCastSubjectMismatch(gs *GameState, perm *Permanent, ctx map[string]interface{}) bool {
	spell, _ := ctx["card"].(*Card)
	if spell == nil || perm == nil || perm.Card == nil {
		return false
	}
	texts, ok := perCardScopeTexts(perm.Card)
	if !ok {
		return false
	}
	found := 0
	for _, t := range texts {
		for _, cond := range triggerConditions(t) {
			subject, ok := strings.CutPrefix(cond, "whenever ")
			if !ok {
				if subject, ok = strings.CutPrefix(cond, "when "); !ok {
					continue
				}
			}
			what, ok := castObject(subject)
			if !ok {
				continue
			}
			found++
			match, known := castObjectMatches(gs, perm, what, spell, ctx)
			if !known || match {
				return false
			}
		}
	}
	return found > 0
}

// castObject returns what follows the cast verb in a "<who> cast(s) <X>"
// trigger subject.
func castObject(subject string) (string, bool) {
	for _, verb := range []string{" casts ", " cast "} {
		if i := strings.Index(subject, verb); i >= 0 {
			return strings.TrimSpace(subject[i+len(verb):]), true
		}
	}
	return "", false
}

// castObjectMatches reports (matches, understood) for one cast object.
func castObjectMatches(gs *GameState, perm *Permanent, what string, spell *Card, ctx map[string]interface{}) (bool, bool) {
	// "your first spell during each of your turns" (Rashmi and Ragavan),
	// "your first spell each turn", "your second spell each turn".
	for ord, n := range map[string]int{"first": 1, "second": 2, "third": 3} {
		rest, ok := strings.CutPrefix(what, "your "+ord+" spell ")
		if !ok {
			continue
		}
		casts, ok := ctx["casts_this_turn"].(int)
		if !ok {
			return false, false
		}
		switch rest {
		case "each turn":
			return casts == n, true
		case "during each of your turns", "during your turn", "each of your turns":
			return casts == n && gs.Active == perm.Controller, true
		}
		return false, false
	}
	// "a spell of the chosen type" (Chronicle of Victory), "a creature
	// spell of the chosen type" (Vanquisher's Banner).
	if rest, ok := strings.CutSuffix(what, " of the chosen type"); ok {
		ct := perm.ChosenCreatureType
		if ct == "" {
			return false, false
		}
		if !CardIsCreatureType(spell, ct) {
			return false, true
		}
		what = rest
	}
	what = strings.TrimPrefix(strings.TrimPrefix(what, "an "), "a ")
	words, ok := strings.CutSuffix(what, " spell")
	if !ok {
		if what == "spell" {
			return true, true // "a spell"
		}
		return false, false
	}
	for _, alt := range strings.Split(words, " or ") {
		m, known := spellHasAllWords(spell, strings.Fields(alt))
		if !known {
			return false, false
		}
		if m {
			return true, true
		}
	}
	return false, true
}

// spellHasAllWords checks a conjunction of characteristic words
// ("noncreature", "artifact", "legendary creature", "red") on a spell.
func spellHasAllWords(spell *Card, words []string) (bool, bool) {
	if len(words) == 0 {
		return false, false
	}
	all := true
	for _, w := range words {
		neg := false
		if rest, ok := strings.CutPrefix(w, "non-"); ok {
			w, neg = rest, true
		} else if rest, ok := strings.CutPrefix(w, "non"); ok && spellWordKnown(rest) {
			w, neg = rest, true
		}
		if !spellWordKnown(w) {
			return false, false
		}
		if spellHasWord(spell, w) == neg {
			all = false
		}
	}
	return all, true
}

var spellTypeWords = map[string]bool{
	"artifact": true, "creature": true, "enchantment": true, "instant": true,
	"sorcery": true, "planeswalker": true, "land": true, "battle": true,
	"legendary": true, "kindred": true, "tribal": true,
}

var spellColorWords = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

func spellWordKnown(w string) bool {
	if spellTypeWords[w] {
		return true
	}
	if _, ok := spellColorWords[w]; ok {
		return true
	}
	switch w {
	case "permanent", "historic", "multicolored", "monocolored", "colorless":
		return true
	}
	// A creature type: "a Spirit or Arcane spell", "an instant, sorcery,
	// or Wizard spell" (Relic Amulet), "a Beast or Bird creature spell".
	return spellSubtypeWords[w] || isCreatureTypeWord(w)
}

// spellSubtypeWords are noncreature subtypes a cast trigger names: "whenever
// you cast an Aura spell" (Kor Spiritdancer; tape r19 g1802: three Auras,
// no draw), "an Aura or Equipment spell" (Mister Gutsy, Armory Paladin),
// "a Lesson, Saga, or Shrine spell" (Guru Pathik), "a Lesson spell" (Aang).
var spellSubtypeWords = map[string]bool{
	"aura": true, "equipment": true, "vehicle": true, "saga": true, "lesson": true,
	"shrine": true, "curse": true, "trap": true, "arcane": true, "class": true,
	"room": true, "case": true, "background": true, "food": true,
}

func spellHasWord(spell *Card, w string) bool {
	if spellTypeWords[w] {
		return cardHasTypeInZone(spell, "stack", w)
	}
	if c, ok := spellColorWords[w]; ok {
		for _, col := range spell.Colors {
			if strings.EqualFold(col, c) {
				return true
			}
		}
		return false
	}
	switch w {
	case "permanent":
		return !cardHasType(spell, "instant") && !cardHasType(spell, "sorcery")
	case "historic":
		return cardHasType(spell, "artifact") || cardHasType(spell, "legendary") || cardHasType(spell, "saga")
	case "multicolored":
		return len(spell.Colors) > 1
	case "monocolored":
		return len(spell.Colors) == 1
	case "colorless":
		return len(spell.Colors) == 0
	}
	if spellSubtypeWords[w] {
		return cardHasType(spell, w) || cardHasSubtype(spell, w)
	}
	if isCreatureTypeWord(w) {
		return CardIsCreatureType(spell, w)
	}
	return false
}
