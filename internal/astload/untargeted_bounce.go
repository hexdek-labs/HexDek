package astload

import (
	"github.com/hexdek/hexdek/internal/gameast"
)

// untargeted_bounce.go — tape r11 g1004 (Golgari Rot Farm).
//
// The bounce lands ("When this land enters, return a land you control to
// its owner's hand": Golgari Rot Farm, Simic Growth Chamber, the whole
// Ravnica karoo cycle, Coral Atoll, ...) export their Bounce filter with
// targeted: true although the text never says "target". An ability only
// targets when its text uses the word "target" (CR 115.1c, 115.1d), so the engine
// treated the return as targeted: the land was chosen when the trigger
// went on the stack, and when another bounce land returned that same
// land first, the trigger fizzled ("all_targets_illegal") and its
// controller kept an extra land. An untargeted return picks its land on
// resolution and can't fizzle.
//
// Scope: Bounce effects only, on triggered and activated abilities whose
// text has no "target". 26 prod rows match (all "return a land / creature
// you control to its owner's hand" shapes).

func postProcessUntargetedBounce(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		var raw string
		var eff gameast.Effect
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw, eff = a.Raw, a.Effect
		case *gameast.Activated:
			raw, eff = a.Raw, a.Effect
		default:
			continue
		}
		if raw == "" || raw[0] == '<' || targetWordRE.MatchString(lowerASCII(raw)) {
			continue
		}
		untargetBounces(eff, 0)
	}
	for _, f := range card.Faces {
		postProcessUntargetedBounce(f)
	}
}

func untargetBounces(e gameast.Effect, depth int) {
	if e == nil || depth > 8 {
		return
	}
	switch v := e.(type) {
	case *gameast.Bounce:
		v.Target.Targeted = false
	case *gameast.Sequence:
		for _, item := range v.Items {
			untargetBounces(item, depth+1)
		}
	case *gameast.Optional_:
		untargetBounces(v.Body, depth+1)
	}
}

func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}
