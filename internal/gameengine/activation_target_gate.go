package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// activation_target_gate.go — required targets the activation gate
// (ActivateAbility, CR 602.2b) couldn't see:
//
//   - "Create a token that's a copy of target artifact token you control"
//     (Worldwalker Helm): the target is CreateToken.IsCopyOf, not a
//     Target field;
//   - an untyped Modification effect whose sentence starts with its target
//     ("target artifact you control becomes a copy of ...": Saheeli,
//     Sublime Artificer's -2).
//
// Without them both were activated with no legal target (tape r11 g1001
// #206/#345 paid 2 loyalty for nothing; g1004 #126 every upkeep).

// activationRequiredTargetFilter returns the required single target of
// activated ability ab in the shapes above.
func activationRequiredTargetFilter(ab *gameast.Activated) (gameast.Filter, bool) {
	if ab == nil || ab.Effect == nil {
		return gameast.Filter{}, false
	}
	switch e := ab.Effect.(type) {
	case *gameast.CreateToken:
		if e.IsCopyOf != nil && e.IsCopyOf.Targeted && (e.IsCopyOf.Quantifier == "" || e.IsCopyOf.Quantifier == "one") {
			return *e.IsCopyOf, true
		}
	case *gameast.ModificationEffect:
		raw := strings.ToLower(strings.TrimSpace(ab.Raw))
		i := strings.Index(raw, ": ")
		if i < 0 {
			return gameast.Filter{}, false
		}
		return leadingTargetFilter(raw[i+2:])
	}
	return gameast.Filter{}, false
}

// leadingTargetFilter reads the required target of an effect sentence that
// starts with it ("target creature phases out", "target artifact you
// control becomes a copy of ..."). "Target X or Y" compounds are refused:
// the phrase reader would keep only X.
func leadingTargetFilter(sentence string) (gameast.Filter, bool) {
	s := strings.ToLower(strings.TrimSpace(sentence))
	// "return target creature to its owner's hand unless its controller
	// pays {1}" (Erratic Portal, Crystal Shard), "destroy / exile / tap /
	// untap target ...": a one-word verb before the target.
	for _, verb := range []string{"return ", "destroy ", "exile ", "tap ", "untap "} {
		if rest, ok := strings.CutPrefix(s, verb); ok && strings.HasPrefix(rest, "target ") {
			s = rest
			break
		}
	}
	if !strings.HasPrefix(s, "target ") {
		return gameast.Filter{}, false
	}
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i]
	}
	if loc := placeholderTargetRE.FindStringIndex(s); loc == nil || strings.HasPrefix(s[loc[1]:], " or ") {
		return gameast.Filter{}, false
	}
	return placeholderTargetFilter(s)
}
