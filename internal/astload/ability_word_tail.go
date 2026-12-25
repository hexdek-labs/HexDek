package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessAbilityWordTail recovers a triggered ability carrying a
// flavor-word prefix ("Siege Monster — When this creature enters, roll a
// d20", "Weird Insight — When this creature dies, roll a d20") that the
// exporter left as a bare Static{parsed_tail}. A Static on a permanent is
// never triggered, so these abilities did nothing (tape r4: Earth-Cult
// Elemental, Nothic, Chaos Channeler, Lightfoot Rogue).
//
// The loader rewrites the Static into the ability_word wrapper the engine
// already dispatches (Static{ability_word, [word, "triggered",
// *Triggered]}; etb_dispatch.go unwrapAbilityWordTriggered), keeping the
// ability's index. Only self-referential trigger wordings, mapped to the
// event the exporter itself uses for the unprefixed wording, are taken:
//
//	when this creature / ~ / this artifact ... enters  -> etb
//	whenever this creature / ~ attacks                 -> attack
//	when this creature / ~ dies                        -> die
//	at the beginning of your upkeep / end step         -> phase
//
// The effect is the rest of the sentence as a parsed_tail, resolved by the
// residual-text resolver. A sentence whose effect opens with "if" (an
// intervening condition the residual resolver would not gate), or whose
// ability word carries a condition outside the text (abilityWordGated), is
// left alone.
func postProcessAbilityWordTail(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for i, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "parsed_tail" || st.Condition != nil {
			continue
		}
		m := abilityWordTailRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		word, clause, effect := strings.TrimSpace(m[1]), m[2], strings.TrimSpace(m[3])
		if effect == "" || strings.HasPrefix(effect, "if ") || abilityWordGated[word] {
			continue
		}
		trig, ok := abilityWordTrigger(clause)
		if !ok {
			continue
		}
		var body gameast.Effect = &gameast.ModificationEffect{ModKind: "parsed_tail", Args: []interface{}{effect}}
		if m := abilityWordRollRE.FindStringSubmatch(effect); m != nil {
			n, _ := cpNumber(m[1])
			body = &gameast.ModificationEffect{ModKind: "roll_die", Args: []interface{}{n}}
		}
		card.Abilities[i] = &gameast.Static{
			Modification: &gameast.Modification{
				ModKind: "ability_word",
				Args: []interface{}{word, "triggered", &gameast.Triggered{
					Trigger: trig,
					Effect:  body,
					Raw:     clause + ", " + effect,
				}},
			},
			Raw: st.Raw,
		}
	}
}

// abilityWordGated: ability words whose condition is NOT written in the
// ability's own text ("Max speed — ..." works only at max speed; "Solved —
// ..." only once the Case is solved; Odyssey-era "Threshold — ..." keeps
// its condition in reminder text the parser drops). Converting those would
// make the ability unconditional.
var abilityWordGated = map[string]bool{
	"max speed": true, "solved": true, "threshold": true, "hellbent": true,
	"metalcraft": true, "delirium": true, "exhaust": true,
}

var (
	abilityWordTailRE      = regexp.MustCompile(`^([a-z0-9' !\-]+?) - ((?:when|whenever|at) [^,]+), (.+)$`)
	abilityWordSelfETB     = regexp.MustCompile(`^when (?:this (?:creature|artifact|enchantment|permanent|vehicle|land)|~) enters$`)
	abilityWordAttacks     = regexp.MustCompile(`^whenever (?:this creature|~) attacks$`)
	abilityWordDies        = regexp.MustCompile(`^when (?:this creature|~) dies$`)
	abilityWordRollRE      = regexp.MustCompile(`^roll a d(\d+)$`)
	abilityWordObserverETB = regexp.MustCompile(`^whenever (?:a|an|another) (?:nontoken )?(?:creature|artifact|enchantment|land|permanent)(?: or (?:creature|artifact))? you control enters$`)
)

func abilityWordTrigger(clause string) (gameast.Trigger, bool) {
	switch {
	case abilityWordSelfETB.MatchString(clause):
		return gameast.Trigger{Event: "etb"}, true
	case abilityWordAttacks.MatchString(clause):
		return gameast.Trigger{Event: "attack"}, true
	case abilityWordDies.MatchString(clause):
		return gameast.Trigger{Event: "die"}, true
	case abilityWordObserverETB.MatchString(clause):
		// "whenever another creature you control enters" — the subject is
		// read from the raw clause by the observer walk.
		return gameast.Trigger{Event: "etb"}, true
	case clause == "at the beginning of your upkeep":
		return gameast.Trigger{Event: "phase", Phase: "upkeep"}, true
	case clause == "at the beginning of your end step":
		return gameast.Trigger{Event: "phase", Phase: "end_step"}, true
	}
	return gameast.Trigger{}, false
}
