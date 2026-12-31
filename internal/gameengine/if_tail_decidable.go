package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// if_tail_decidable.go — "If you control a Wizard, draw a card." / "If you
// control another Hero, you gain 2 life." as the later sentence of a
// spell, a triggered ability or an activated ability.
//
// The exporter writes such a sentence as its own if_intervening_tail
// Static. A spell read it only when the condition was one the engine
// could answer (spellTailEvaluable), and a triggered or activated ability
// never read it, so Scroll of Avacyn, Hero in Training, Saheeli's +1,
// Sage's Dousing, Peppersmoke and the rest skipped the sentence. This
// file adds the conditions answerable from the board: "you control
// a/an/another <type>" and any condition text parseConditionText turns
// into a condition the engine evaluates. A condition outside that set
// still leaves the sentence alone.

// controlsNounTailCondition reads controls_permanent ["a"|"an"|"another",
// "<one-word type>"] and controls_creature_subtype ["<subtype>"].
func controlsNounTailCondition(arg interface{}) (noun string, another, ok bool) {
	kind, args, ok := modShape(arg)
	if !ok || len(args) < 1 {
		return "", false, false
	}
	switch kind {
	case "controls_creature_subtype":
		noun, _ = args[0].(string)
	case "controls_permanent":
		if len(args) < 2 {
			return "", false, false
		}
		det, _ := args[0].(string)
		switch det {
		case "a", "an":
		case "another":
			another = true
		default:
			return "", false, false
		}
		noun, _ = args[1].(string)
	default:
		return "", false, false
	}
	noun = strings.ToLower(strings.TrimSpace(noun))
	if noun == "" || strings.ContainsAny(noun, " ,") {
		return "", false, false
	}
	return noun, another, true
}

// controlsNounTailAllows: whether src's controller controls a permanent
// of that type (other than src for "another").
func controlsNounTailAllows(gs *GameState, src *Permanent, noun string, another bool) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut || (another && p == src) {
			continue
		}
		if matchesControlFilter(p, noun) || gs.HasTypeOf(p, noun) {
			return true
		}
	}
	return false
}

// textTailCondition reads a condition written as text that the engine can
// evaluate ("you control a creature with flying", "you have less life
// than an opponent").
func textTailCondition(arg interface{}) (*gameast.Condition, bool) {
	s, ok := arg.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return nil, false
	}
	// "it"/"that creature"/"this way" name an object of the ability
	// before; the evaluator reads the source instead.
	padded := " " + strings.ToLower(s) + " "
	for _, w := range []string{" it ", " its ", " it's ", " that ", " they ", " them ", " this way ", " those "} {
		if strings.Contains(padded, w) {
			return nil, false
		}
	}
	c := parseConditionText(s)
	if c == nil || c.Kind == "raw" || !StaticConditionIsEvaluable(c) {
		return nil, false
	}
	return c, true
}

// boardTailDecidable: the condition is answered from the board alone, so
// it reads the same for a spell, a triggered ability or an activated
// ability.
func boardTailDecidable(arg interface{}) bool {
	if _, ok := controlsTypeTailCondition(arg); ok {
		return true
	}
	if _, _, ok := controlsCountTailCondition(arg); ok {
		return true
	}
	if _, _, ok := controlsNounTailCondition(arg); ok {
		return true
	}
	_, ok := textTailCondition(arg)
	return ok
}

// abilityIfTailEffect: an if_intervening_tail Static after a triggered or
// activated ability whose condition is answered from the board, as a
// later sentence of that ability; else nil.
func abilityIfTailEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Condition != nil || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" ||
		len(st.Modification.Args) < 2 {
		return nil
	}
	body, _ := st.Modification.Args[1].(string)
	// "... instead" replaces the sentence before it (instead_rider.go
	// reads those); it is not a further sentence.
	if lb := strings.ToLower(body); strings.TrimSpace(lb) == "" || strings.Contains(lb, "instead") {
		return nil
	}
	if !boardTailDecidable(st.Modification.Args[0]) {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args}
}

// IfTailContinues reports whether the engine reads this Static as a later
// sentence of the triggered or activated ability before it (the corpus
// census asks it).
func IfTailContinues(st *gameast.Static) bool {
	return abilityIfTailEffect(st) != nil || clashWinTailEffect(st) != nil
}
