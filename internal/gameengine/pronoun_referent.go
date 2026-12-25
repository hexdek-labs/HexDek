package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// pronoun_referent.go — "it" means the thing the ability just targeted.
//
// "Tap target creature an opponent controls and put a stun counter on it"
// parses to a Sequence whose second item's filter is the bare pronoun
// "it". PickTarget resolved every pronoun to the SOURCE, so Grappling
// Kraken stunned itself (tape r2 g104 #849-#850). While a Sequence
// resolves, the permanent chosen by its last single-target TARGETED pick
// is remembered; a later "it" / "that creature" in the same Sequence
// refers to it while it is still on the battlefield. With no such pick the
// pronoun keeps its old meaning (the source), so self-referencing
// sequences are unchanged.

// pushPronounFrame opens a pronoun frame and returns the depth to pop
// back to.
func pushPronounFrame(gs *GameState) int {
	if gs == nil {
		return -1
	}
	n := len(gs.pronounFrames)
	gs.pronounFrames = append(gs.pronounFrames, nil)
	return n
}

func popPronounFrame(gs *GameState, depth int) {
	if gs == nil || depth < 0 || depth > len(gs.pronounFrames) {
		return
	}
	gs.pronounFrames = gs.pronounFrames[:depth]
}

func isPronounBase(base string) bool {
	switch base {
	case "it", "that_creature", "that creature", "that_thing",
		"pronoun", "pronoun_it":
		return true
	}
	return false
}

func pronounReferent(gs *GameState, f gameast.Filter) *Permanent {
	if gs == nil || len(gs.pronounFrames) == 0 || !isPronounBase(f.Base) {
		return nil
	}
	p := gs.pronounFrames[len(gs.pronounFrames)-1]
	if p == nil || !IsEffectivelyOnBattlefield(gs, p) {
		return nil
	}
	return p
}

func notePronounReferent(gs *GameState, f gameast.Filter, ts []Target) {
	if gs == nil || len(gs.pronounFrames) == 0 || !f.Targeted || isPronounBase(f.Base) {
		return
	}
	if len(ts) != 1 || ts[0].Kind != TargetKindPermanent || ts[0].Permanent == nil {
		return
	}
	gs.pronounFrames[len(gs.pronounFrames)-1] = ts[0].Permanent
}
