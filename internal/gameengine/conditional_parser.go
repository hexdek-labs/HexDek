package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// wordToInt converts English number words to integers.
// Returns (n, true) on success, (0, false) if not a number word.
func wordToInt(s string) (int, bool) {
	switch strings.ToLower(s) {
	case "a", "an", "one":
		return 1, true
	case "two":
		return 2, true
	case "three":
		return 3, true
	case "four":
		return 4, true
	case "five":
		return 5, true
	case "six":
		return 6, true
	case "seven":
		return 7, true
	case "eight":
		return 8, true
	case "nine":
		return 9, true
	case "ten":
		return 10, true
	}
	return 0, false
}

// resolveConditionalEffect attempts to parse and execute a conditional_effect
// Modification at runtime. The parser stored "if CONDITION, EFFECT" as raw
// text; this function decomposes it into a structured Condition + Effect and
// resolves it through the normal conditional path.
//
// Returns true if the conditional was handled, false if it fell through
// (caller should log as unhandled).
func resolveConditionalEffect(gs *GameState, src *Permanent, raw string) bool {
	raw = strings.TrimSpace(raw)

	condText, effText := splitConditional(raw)
	if condText == "" || effText == "" {
		return false
	}

	cond := parseConditionText(condText)
	eff := parseEffectText(effText, src)

	if cond == nil && eff == nil {
		return false
	}

	if cond == nil {
		cond = &gameast.Condition{Kind: "raw", Args: []interface{}{condText}}
	}

	if !evalCondition(gs, src, cond) {
		gs.LogEvent(Event{
			Kind:   "conditional_effect_false",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"condition": condText,
			},
		})
		return true
	}

	// The effect half didn't parse to a typed effect: try the residual
	// text dispatcher (it owns most clause vocabulary). Only a handled
	// residual counts as resolved — otherwise the gap stays visible.
	if eff == nil && cond.Kind != "raw" {
		if resolveResidualByText(gs, src, effText) {
			gs.LogEvent(Event{
				Kind:   "conditional_effect_fires",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"condition": condText,
					"effect":    effText,
					"via":       "residual",
				},
			})
			return true
		}
		return false
	}

	if eff != nil {
		gs.LogEvent(Event{
			Kind:   "conditional_effect_fires",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"condition": condText,
				"effect":    effText,
			},
		})
		ResolveEffect(gs, src, eff)
		return true
	}

	return false
}

// splitConditional splits "if CONDITION, EFFECT" into condition and effect text.
func splitConditional(raw string) (string, string) {
	lower := strings.ToLower(raw)
	if !strings.HasPrefix(lower, "if ") {
		return "", ""
	}

	text := raw[3:]

	idx := strings.Index(text, ", ")
	if idx < 0 {
		return "", ""
	}

	cond := strings.TrimSpace(text[:idx])
	eff := strings.TrimSpace(text[idx+2:])

	return strings.ToLower(cond), strings.ToLower(eff)
}

var (
	reYouControl     = regexp.MustCompile(`^you control (?:a |an |another )?(.+)$`)
	reYouDontControl = regexp.MustCompile(`^you (?:don't|do not) control (?:a |an )?(.+)$`)
	reControlNo      = regexp.MustCompile(`^you control no (.+)$`)
	// r178 — quantified control gates. These MUST be tried before
	// reYouControl, whose `(.+)` swallows the quantifier and hands
	// countControlledByType an unmatchable filter ("three or more
	// artifacts"). Before r178 reControlNo was dead for exactly that
	// reason: reYouControl matched "you control no X" first, so the
	// negation never ran and the gate read false where it should read
	// true.
	reControlCount   = regexp.MustCompile(`^you control (\w+) or (more|fewer|less) (.+)$`)
	reControlExactly = regexp.MustCompile(`^you control exactly (\w+) (.+)$`)
	// reGraveyardGE: "there are / you have N or more [<type>] cards in
	// your graveyard" and "N or more mana values among cards in your
	// graveyard". The count is a digit or a number word; the qualifier
	// narrows what is counted (graveyard_count_gate.go). The old pair of
	// regexes matched the number words without capturing them, so
	// "seven or more cards" parsed as ">= 0" and always held.
	reGraveyardGE     = regexp.MustCompile(`^(?:you have |there are )(\d+|two|three|four|five|six|seven|eight|nine|ten) or more (cards?|(creature|instant|sorcery|land|artifact|enchantment|permanent|instant and/or sorcery) cards?|mana values? among cards) in (?:your )?graveyard`)
	reLifeGE          = regexp.MustCompile(`^(?:you have|your life total is) (\d+) or more life`)
	reLifeLE          = regexp.MustCompile(`^(?:you have|your life total is) (\d+) or less life`)
	reLifeMoreThan    = regexp.MustCompile(`^you have at least (\d+) life more than your starting life total`)
	reKicked          = regexp.MustCompile(`^(?:it|~|this creature|this permanent|this spell) was kicked`)
	reKickedTwice     = regexp.MustCompile(`^(?:it|~) was kicked twice`)
	reDescended       = regexp.MustCompile(`^you (?:have )?descended this turn`)
	reAttacked        = regexp.MustCompile(`^you attacked (?:with a creature )?this turn`)
	reOpponentDiscard = regexp.MustCompile(`^an opponent discarded a card this turn`)
	rePermanentLeft   = regexp.MustCompile(`^a permanent left the battlefield`)
	reFirstCombat     = regexp.MustCompile(`^it'?s the first combat phase`)
	reNotYourTurn     = regexp.MustCompile(`^it'?s not (?:your|their) turn`)
	reYourTurn        = regexp.MustCompile(`^it'?s your turn`)
	reSelfIs          = regexp.MustCompile(`^(?:it|~|this creature|this permanent|that creature) (?:is|was) (?:a |an )?(.+)$`)
	reCounterOnSelf   = regexp.MustCompile(`^(?:it|~|this creature) has (?:a |an |one or more )?(\+\d+/\+\d+|\-\d+/\-\d+|\w+) counters? on it`)
	reNoCounterOnSelf = regexp.MustCompile(`^(?:it|~|this creature) (?:has|had) no (\+\d+/\+\d+|\-\d+/\-\d+|\w+) counters? on it`)
	reManaSpent       = regexp.MustCompile(`^at least (\d+) (\w+) mana was spent`)
	// r178 — state-of-self gates. reSelfIs below is greedy enough to
	// claim all of these as *type* checks ("this creature is tapped" ->
	// self_is_type("tapped")), which self_is_type then answers false
	// forever. They are matched first and routed to real kinds; the
	// states the engine does not track are rejected outright by
	// reSelfIsNonType so they stay honestly unrecognized instead of
	// masquerading as an evaluated type gate.
	reSelfTapped       = regexp.MustCompile(`^(?:it|~|this (?:creature|permanent|artifact)|that creature) is tapped$`)
	reSelfUntapped     = regexp.MustCompile(`^(?:it|~|this (?:creature|permanent|artifact)|that creature) is untapped$`)
	reCreatureDied     = regexp.MustCompile(`^a creature died(?: under your control)? this turn$`)
	reMonarch          = regexp.MustCompile(`^you'?re the monarch$`)
	reOpponentMonarch  = regexp.MustCompile(`^an opponent is the monarch$`)
	reNoCardsInHand    = regexp.MustCompile(`^you have no cards in hand$`)
	reControlCommander = regexp.MustCompile(`^you control (?:your|a) commander$`)
	// Coven, spelled out. The quantified-control arm would hand the
	// "with different powers" clause to countControlledByType, which
	// cannot express it; CovenActive can, and already does.
	reCoven = regexp.MustCompile(`^you control three or more creatures with different powers$`)
	// States that are genuinely about the source but are NOT card types.
	// self_is_type would answer every one of them false.
	reSelfIsNonType = regexp.MustCompile(`^(?:it|~|this (?:creature|permanent|spell|card)|that creature) (?:is|was) (?:a |an )?(?:suspected|monstrous|renowned|enchanted|equipped|attacking|blocked|blocking|bargained|historic|modified|face up|face down|on the battlefield|in (?:your|the) (?:graveyard|command zone|hand)|destroyed|dealt damage|the (?:second|third|first) spell)`)
	// CR §603.6c "if you cast it" intervening-if. Matches "you cast it",
	// "you cast this", "it was cast", and "it was cast from your hand"
	// variants. The inverse forms ("wasn't cast", "you didn't cast it")
	// are handled by reSelfNotCast below.
	reYouCastIt    = regexp.MustCompile(`^you cast (?:it|this|~|this (?:creature|spell|permanent))(?: from your hand)?$`)
	reSelfWasCast  = regexp.MustCompile(`^(?:it|~|this (?:creature|spell|permanent)) was cast(?: from your hand)?$`)
	reSelfAttacked = regexp.MustCompile(`^(?:it|~|this (?:creature|permanent)) attacked this turn$`)
	reSelfNotCast  = regexp.MustCompile(`^(?:(?:it|~|this (?:creature|spell|permanent)) (?:wasn'?t|was not) cast|you (?:didn'?t|did not) cast (?:it|this|~))$`)
	reCastFromHand = regexp.MustCompile(`from your hand`)
)

// parseConditionText converts condition text into a structured Condition.
// reCombatDmgBy: "a player was dealt combat damage by a Zombie this turn"
// (Lost Monarch of Ifnir).
var reCombatDmgBy = regexp.MustCompile(`^a player was dealt combat damage by an? ([a-z]+) this turn$`)

var reAPermYouControlHas = regexp.MustCompile(`^an? ([a-z]+) you control has ([a-z ]+)$`)

func parseConditionText(cond string) *gameast.Condition {
	cond = strings.TrimSpace(strings.ToLower(cond))
	// "a creature you control has flying" says the same as "you control
	// a creature with flying".
	// "you have less life than an opponent" (condition_compare_opponent.go),
	// read before the plain "you control ..." shape swallows it.
	if c := parseCompareOpponent(cond); c != nil {
		return c
	}
	if m := reAPermYouControlHas.FindStringSubmatch(cond); m != nil {
		cond = "you control a " + m[1] + " with " + m[2]
	}

	if reKickedTwice.MatchString(cond) {
		return &gameast.Condition{Kind: "kicked", Args: []interface{}{2}}
	}
	if reKicked.MatchString(cond) {
		return &gameast.Condition{Kind: "kicked", Args: []interface{}{1}}
	}

	// "you cast it [from your hand]" / "it was cast [from your hand]".
	if reYouCastIt.MatchString(cond) || reSelfWasCast.MatchString(cond) {
		fromHand := reCastFromHand.MatchString(cond)
		return &gameast.Condition{Kind: "self_was_cast", Args: []interface{}{fromHand}}
	}
	// "it wasn't cast" / "you didn't cast it" — inverse.
	if reSelfNotCast.MatchString(cond) {
		return &gameast.Condition{Kind: "self_was_not_cast"}
	}

	// "it had a revival counter on it" (Nine-Lives Familiar): the counters
	// the source left with (a leave trigger's stand-in carries them).
	if m := reSelfHadCounter.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "self_had_counter", Args: []interface{}{m[1]}}
	}
	if cond == "it had no counters on it" {
		return &gameast.Condition{Kind: "self_had_no_counters"}
	}

	// "this creature attacked this turn" (Riders of the Mark): the source
	// itself attacked, not merely its controller (that is raid's "you
	// attacked this turn").
	if reSelfAttacked.MatchString(cond) {
		return &gameast.Condition{Kind: "self_attacked_this_turn"}
	}

	// "you gained life this turn" (Sproutback Trudge, Lunar Hatchling …):
	// evalCondition already owns the gained_life_this_turn kind.
	if cond == "you gained life this turn" || cond == "you've gained life this turn" {
		return &gameast.Condition{Kind: "gained_life_this_turn"}
	}

	// Named control gates come before the generic ones: reYouControl's
	// trailing `(.+)` swallows every one of them otherwise.
	if reControlCommander.MatchString(cond) {
		return &gameast.Condition{Kind: "you_control_commander"}
	}
	if reCoven.MatchString(cond) {
		return &gameast.Condition{Kind: "coven"}
	}
	// Quantified and negated control gates come next: reYouControl's
	// trailing `(.+)` would otherwise swallow the quantifier.
	if m := reControlNo.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "you_dont_control", Args: []interface{}{m[1]}}
	}
	if m := reControlCount.FindStringSubmatch(cond); m != nil {
		if n, ok := wordToInt(m[1]); ok {
			op := ">="
			if m[2] != "more" {
				op = "<="
			}
			return &gameast.Condition{Kind: "you_control_count", Args: []interface{}{m[3], op, n}}
		}
	}
	if m := reControlExactly.FindStringSubmatch(cond); m != nil {
		if n, ok := wordToInt(m[1]); ok {
			return &gameast.Condition{Kind: "you_control_count", Args: []interface{}{m[2], "==", n}}
		}
	}
	if m := reYouControl.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "you_control", Args: []interface{}{m[1]}}
	}
	if m := reYouDontControl.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "you_dont_control", Args: []interface{}{m[1]}}
	}

	if c := graveyardCountCondition(cond); c != nil {
		return c
	}

	if m := reLifeGE.FindStringSubmatch(cond); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.Condition{Kind: "life_threshold", Args: []interface{}{">=", n}}
	}
	if m := reLifeLE.FindStringSubmatch(cond); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.Condition{Kind: "life_threshold", Args: []interface{}{"<=", n}}
	}
	if m := reLifeMoreThan.FindStringSubmatch(cond); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.Condition{Kind: "life_threshold", Args: []interface{}{">=", 20 + n}}
	}

	if reDescended.MatchString(cond) {
		return &gameast.Condition{Kind: "descended_this_turn"}
	}
	if reAttacked.MatchString(cond) {
		return &gameast.Condition{Kind: "you_attacked_this_turn"}
	}
	if m := reCombatDmgBy.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "combat_damage_by_subtype", Args: []interface{}{m[1]}}
	}
	if reOpponentDiscard.MatchString(cond) {
		return &gameast.Condition{Kind: "opponent_discarded_this_turn"}
	}
	if rePermanentLeft.MatchString(cond) {
		return &gameast.Condition{Kind: "permanent_left_this_turn"}
	}
	if reFirstCombat.MatchString(cond) {
		return &gameast.Condition{Kind: "first_combat_phase"}
	}
	if reNotYourTurn.MatchString(cond) {
		return &gameast.Condition{Kind: "not_your_turn"}
	}
	if reYourTurn.MatchString(cond) {
		return &gameast.Condition{Kind: "your_turn"}
	}

	if m := reCounterOnSelf.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "counter_on_self", Args: []interface{}{m[1], ">=", 1}}
	}
	if m := reNoCounterOnSelf.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "counter_on_self", Args: []interface{}{m[1], "==", 0}}
	}

	if need, ok := parseSpentColors(cond); ok {
		return spentCondition(need)
	}
	if m := reManaSpent.FindStringSubmatch(cond); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.Condition{Kind: "mana_spent", Args: []interface{}{m[2], n}}
	}

	if reSelfTapped.MatchString(cond) {
		return &gameast.Condition{Kind: "self_is_tapped"}
	}
	if reSelfUntapped.MatchString(cond) {
		return &gameast.Condition{Kind: "self_is_untapped"}
	}
	if reCreatureDied.MatchString(cond) {
		return &gameast.Condition{Kind: "creature_died_this_turn"}
	}
	if reMonarch.MatchString(cond) {
		return &gameast.Condition{Kind: "you_are_monarch"}
	}
	if reOpponentMonarch.MatchString(cond) {
		return &gameast.Condition{Kind: "opponent_is_monarch"}
	}
	if reNoCardsInHand.MatchString(cond) {
		return &gameast.Condition{Kind: "hellbent"}
	}
	// A state-of-self clause that is not a type check must not be handed
	// to self_is_type, which would answer it false forever.
	if reSelfIsNonType.MatchString(cond) {
		return &gameast.Condition{Kind: "raw", Args: []interface{}{cond}}
	}
	if m := reSelfIs.FindStringSubmatch(cond); m != nil {
		return &gameast.Condition{Kind: "self_is_type", Args: []interface{}{m[1]}}
	}

	return &gameast.Condition{Kind: "raw", Args: []interface{}{cond}}
}

var (
	reDealDamage     = regexp.MustCompile(`^(?:it |~ |that (?:creature |permanent )?)?deals? (\d+) damage`)
	reDraw           = regexp.MustCompile(`^(?:you )?(?:may )?draw (?:a |(\d+) )?cards?`)
	reDrawCard       = regexp.MustCompile(`^(?:you )?draw a card`)
	reGainLife       = regexp.MustCompile(`^(?:you )?(?:may )?gain (\d+) life`)
	reLoseLife       = regexp.MustCompile(`^(?:each opponent|target opponent|that player) loses? (\d+) life`)
	reYouLoseLife    = regexp.MustCompile(`^you lose (\d+) life`)
	rePutCounter     = regexp.MustCompile(`^put (?:a |an |(\d+) )?(\+\d+/\+\d+|\-\d+/\-\d+|\w+) counters? on`)
	reCreateToken    = regexp.MustCompile(`^create (?:a |an |(\d+|two|three|four|five|six|seven|eight|nine|ten) )?(.+?) (?:creature |artifact )?tokens?`)
	reDestroy        = regexp.MustCompile(`^destroy (?:target |that )?`)
	reExile          = regexp.MustCompile(`^exile (?:target |that )?`)
	reUntap          = regexp.MustCompile(`^untap (?:all |each |target |that )?`)
	reReturn         = regexp.MustCompile(`^return (?:it|~|this (?:creature|card)|that (?:creature|card|permanent)|target )`)
	reSelfHadCounter = regexp.MustCompile(`^it had (?:a|an|one or more) ([a-z]+|\+1/\+1) counters? on it$`)
	reReturnToHand   = regexp.MustCompile(`to (?:its owner's|their owner's|your|their) hand`)
	reSacrifice      = regexp.MustCompile(`^sacrifice (?:it|~|this|that|a |an )`)
	reDiscard        = regexp.MustCompile(`^(?:each player |each opponent |that player )?discards? (?:a |an? |(\d+|two|three|four|five|six|seven|eight|nine|ten) )?cards?`)
	reWinGame        = regexp.MustCompile(`^(?:you |that player )?wins? the game`)
	// Compound effects: "each opponent loses N life and you gain N life"
	reLoseGain = regexp.MustCompile(`^(?:each opponent|target (?:opponent|player)) loses? (\d+) life and you gain (\d+) life`)
)

// parseEffectText attempts to convert effect text into a structured Effect.
func parseEffectText(eff string, src *Permanent) gameast.Effect {
	eff = strings.TrimSpace(strings.ToLower(eff))

	// "transform ~" / "transform this <permanent>" — Growing Rites of
	// Itlimoc, Storm the Vault, the Ixalan flip-lands' end-step gates.
	switch strings.TrimSuffix(eff, ".") {
	case "transform ~", "transform it", "transform this creature", "transform this enchantment",
		"transform this artifact", "transform this land", "transform this permanent":
		return &gameast.ModificationEffect{ModKind: "transform_self"}
	}

	// Compound: "each opponent loses N life and you gain N life"
	if m := reLoseGain.FindStringSubmatch(eff); m != nil {
		loseN, _ := strconv.Atoi(m[1])
		gainN, _ := strconv.Atoi(m[2])
		return &gameast.Sequence{Items: []gameast.Effect{
			&gameast.LoseLife{Amount: *gameast.NumInt(loseN)},
			&gameast.GainLife{Amount: *gameast.NumInt(gainN)},
		}}
	}

	if reWinGame.MatchString(eff) {
		return &gameast.WinGame{}
	}

	if m := reDealDamage.FindStringSubmatch(eff); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.Damage{Amount: *gameast.NumInt(n)}
	}

	if reDrawCard.MatchString(eff) {
		return &gameast.Draw{Count: *gameast.NumInt(1)}
	}
	if m := reDraw.FindStringSubmatch(eff); m != nil {
		n := 1
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		return &gameast.Draw{Count: *gameast.NumInt(n)}
	}

	if m := reGainLife.FindStringSubmatch(eff); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.GainLife{Amount: *gameast.NumInt(n)}
	}

	if m := reLoseLife.FindStringSubmatch(eff); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.LoseLife{Amount: *gameast.NumInt(n)}
	}
	if m := reYouLoseLife.FindStringSubmatch(eff); m != nil {
		n, _ := strconv.Atoi(m[1])
		return &gameast.LoseLife{Amount: *gameast.NumInt(n)}
	}

	if loc := rePutCounter.FindStringSubmatchIndex(eff); loc != nil {
		m := rePutCounter.FindStringSubmatch(eff)
		n := 1
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		// The CounterMod below has no target filter, so it lands on the
		// SOURCE. Only claim self-targeted wordings; "on each creature you
		// control" / "on target creature" go to the residual dispatcher
		// (they used to put the counters on the source instead).
		switch strings.TrimSpace(strings.TrimSuffix(eff[loc[1]:], ".")) {
		case "~", "it", "this creature", "this artifact", "this enchantment", "this permanent", "this land":
			return &gameast.CounterMod{
				Op:          "put",
				Count:       *gameast.NumInt(n),
				CounterKind: m[2],
			}
		}
		return nil
	}

	if reCreateToken.MatchString(eff) && !strings.Contains(eff, "copies of") && !strings.Contains(eff, "copy of") {
		m := reCreateToken.FindStringSubmatch(eff)
		n := 1
		if m[1] != "" {
			if wn, ok := wordToInt(m[1]); ok {
				n = wn
			} else if parsed, err := strconv.Atoi(m[1]); err == nil {
				n = parsed
			}
		}
		return &gameast.CreateToken{Count: *gameast.NumInt(n), Types: []string{m[2]}}
	}

	if reDestroy.MatchString(eff) {
		return &gameast.Destroy{}
	}

	if reExile.MatchString(eff) {
		return &gameast.Exile{}
	}

	if reUntap.MatchString(eff) {
		return &gameast.UntapEffect{}
	}

	// Only a return to a hand is a bounce. "Return it to the battlefield
	// ..." goes to the residual dispatcher (residual_return_it_battlefield.go);
	// as a Bounce it threw an unrelated permanent back to its owner's hand.
	if reReturn.MatchString(eff) && reReturnToHand.MatchString(eff) {
		return &gameast.Bounce{}
	}

	if reSacrifice.MatchString(eff) {
		return &gameast.Sacrifice{}
	}

	if m := reDiscard.FindStringSubmatch(eff); m != nil {
		n := 1
		if m[1] != "" {
			if wn, ok := wordToInt(m[1]); ok {
				n = wn
			} else if parsed, err := strconv.Atoi(m[1]); err == nil {
				n = parsed
			}
		}
		return &gameast.Discard{Count: *gameast.NumInt(n)}
	}

	return nil
}
