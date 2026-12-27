package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// var_counts.go — #1290 (remainder): "var" amounts that count something.
//
//	"you gain 1 life for each creature you control"          (Folk Medicine)
//	"each opponent loses x life and you gain x life, where x is the number
//	 of creatures in your party"                              (Malakir Blood-Priest)
//	"draw cards equal to the number of elves you control"
//	"discard your hand, then draw three cards"                (Bedlam Reveler)
//
// The exporter writes "var" for all of these. This pass reads the amount
// back out of the clause that belongs to the effect's own verb and binds
//
//	count_phrase  args=(multiplier, phrase)  multiplier × the count of
//	                                         phrase (gameengine/count_phrase.go)
//	whole_hand    args=()                    the discarding player's hand
//
// Only the effect's own clause is read, so "you gain 2 life for each X and
// draw a card" never lends X to the draw. A phrase the engine cannot count
// still evaluates to 0, as before.

const cpNum = `(a|an|one|two|three|four|five|six|seven|eight|nine|ten|\d+)`

var (
	// "<verb> N <noun> for each <phrase>"
	cpForEach = map[string]*regexp.Regexp{
		"gain":     regexp.MustCompile(`\bgains? ` + cpNum + ` life for each ([^.;,]+)`),
		"lose":     regexp.MustCompile(`\bloses? ` + cpNum + ` life for each ([^.;,]+)`),
		"damage":   regexp.MustCompile(`\bdeals? ` + cpNum + ` damage (?:to [^.;,]*? )?for each ([^.;,]+)`),
		"draw":     regexp.MustCompile(`\bdraws? ` + cpNum + ` cards? for each ([^.;,]+)`),
		"discard":  regexp.MustCompile(`\bdiscards? ` + cpNum + ` cards? for each ([^.;,]+)`),
		"counters": regexp.MustCompile(`\bput ` + cpNum + ` [^.;,]*?counters? on [^.;,]*? for each ([^.;,]+)`),
	}
	// "<verb> X <noun>" — paired with a "where X is <phrase>" clause.
	cpUsesX = map[string]*regexp.Regexp{
		"gain":     regexp.MustCompile(`\bgains? x life\b`),
		"lose":     regexp.MustCompile(`\bloses? x life\b`),
		"damage":   regexp.MustCompile(`\bdeals? x damage\b`),
		"draw":     regexp.MustCompile(`\bdraws? x cards?\b`),
		"discard":  regexp.MustCompile(`\bdiscards? x cards?\b`),
		"counters": regexp.MustCompile(`\bput x [^.;,]*?counters?\b`),
	}
	// "<verb> <noun> equal to <phrase>"
	cpEqualTo = map[string]*regexp.Regexp{
		"gain":     regexp.MustCompile(`\bgains? life equal to ([^.;,]+)`),
		"lose":     regexp.MustCompile(`\bloses? life equal to ([^.;,]+)`),
		"damage":   regexp.MustCompile(`\bdeals? damage (?:to [^.;,]*? )?equal to ([^.;,]+)`),
		"draw":     regexp.MustCompile(`\bdraws? cards equal to ([^.;,]+)`),
		"discard":  regexp.MustCompile(`\bdiscards? cards equal to ([^.;,]+)`),
		"counters": regexp.MustCompile(`\bput a number of [^.;,]*?counters? on [^.;,]*? equal to ([^.;,]+)`),
	}
	cpWhereX     = regexp.MustCompile(`\bwhere x is ([^.;]+)`)
	cpWholeHand  = regexp.MustCompile(`\bdiscards? (?:your|their|his or her) hand\b`)
	cpPhraseStop = regexp.MustCompile(` (?:and|then|instead|until|if|unless)\b| to (?:any|target|each|that|it|you|him|her|them|~|this|another|defending)\b`)
	cpMultiplier = regexp.MustCompile(`^(?:the )?(twice|three times) (?:the )?`)
)

var cpNumWords = map[string]int{
	"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
}

func cpNumber(w string) (int, bool) {
	if n, ok := cpNumWords[w]; ok {
		return n, true
	}
	n, err := strconv.Atoi(w)
	return n, err == nil
}

// cpTrimPhrase cuts the counted phrase where the next clause starts.
// "and/or" is part of a phrase ("black and/or red creature"), not a stop.
func cpTrimPhrase(p string) string {
	p = strings.ReplaceAll(p, " and/or ", "\x00")
	if loc := cpPhraseStop.FindStringIndex(p); loc != nil {
		p = p[:loc[0]]
	}
	p = strings.ReplaceAll(p, "\x00", " and/or ")
	return strings.TrimSpace(p)
}

func cpScaling(mult int, phrase string) *gameast.ScalingAmount {
	phrase = cpTrimPhrase(phrase)
	if m := cpMultiplier.FindStringSubmatch(phrase); m != nil {
		if m[1] == "twice" {
			mult *= 2
		} else {
			mult *= 3
		}
		phrase = strings.TrimSpace(phrase[len(m[0]):])
	}
	if phrase == "" {
		return nil
	}
	return &gameast.ScalingAmount{ScalingKind: "count_phrase", Args: []interface{}{mult, phrase}}
}

// varCountScaling returns the counted amount verb's clause in raw states,
// or nil when the clause does not count anything this pass understands.
func varCountScaling(raw, verb string) *gameast.ScalingAmount {
	low := strings.ToLower(raw)
	if verb == "discard" && cpWholeHand.MatchString(low) {
		return &gameast.ScalingAmount{ScalingKind: "whole_hand"}
	}
	if re := cpForEach[verb]; re != nil {
		if m := re.FindStringSubmatch(low); m != nil {
			if n, ok := cpNumber(m[1]); ok {
				return cpScaling(n, m[2])
			}
		}
	}
	if re := cpUsesX[verb]; re != nil && re.MatchString(low) {
		if m := cpWhereX.FindStringSubmatch(low); m != nil {
			return cpScaling(1, m[1])
		}
	}
	if re := cpEqualTo[verb]; re != nil {
		if m := re.FindStringSubmatch(low); m != nil {
			return cpScaling(1, m[1])
		}
	}
	return nil
}
