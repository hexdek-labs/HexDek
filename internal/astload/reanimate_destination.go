package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reanimate_destination.go — #1483 item 4: Reanimate nodes that lost part
// of the sentence.
//
//	Splendid Reclamation  "Return all land cards from your graveyard to the
//	                       battlefield tapped." exports destination
//	                       "battlefield": the lands came back untapped.
//	Pull Through the Weft "Return up to two target nonland permanent cards
//	                       from your graveyard to your hand, then return up
//	                       to two target land cards from your graveyard to
//	                       the battlefield tapped." exports ONE Reanimate of
//	                       "up to two nonland permanents" to the
//	                       battlefield: the permanents were put onto the
//	                       battlefield instead of into the hand, and the
//	                       land half was lost.
//
// This pass reads the destination back from the sentence ("to the
// battlefield tapped" → battlefield_tapped, only when the sentence names no
// other destination) and rebuilds the hand-then-battlefield split as a
// Recurse followed by a Reanimate.

var reReturnHandThenLands = regexp.MustCompile(`^return up to (two|three|one) target nonland permanent cards? from your graveyard to your hand, then return up to (two|three|one) target land cards? from your graveyard to the battlefield tapped$`)

var reanimateCountWords = map[string]int{"one": 1, "two": 2, "three": 3}

func postProcessReanimateDestination(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			a.Effect = fixReanimateDestination(a.Effect, a.Raw)
		case *gameast.Activated:
			a.Effect = fixReanimateDestination(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification == nil || a.Modification.ModKind != "typed_spell_effect" {
				continue
			}
			for i, arg := range a.Modification.Args {
				if e, ok := arg.(gameast.Effect); ok {
					a.Modification.Args[i] = fixReanimateDestination(e, a.Raw)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessReanimateDestination(f)
	}
}

func fixReanimateDestination(eff gameast.Effect, raw string) gameast.Effect {
	// "You may put a land card from your hand onto the battlefield
	// tapped" (Lessons from Life, Composer of Spring): the Reanimate sits
	// inside the "you may".
	if opt, ok := eff.(*gameast.Optional_); ok && opt != nil {
		if r, ok := opt.Body.(*gameast.Reanimate); ok && r != nil {
			low := strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ".")
			if r.Destination == "battlefield" && strings.HasSuffix(low, "onto the battlefield tapped") {
				r.Destination = "battlefield_tapped"
			}
		}
		return eff
	}
	r, ok := eff.(*gameast.Reanimate)
	if !ok || r == nil {
		return eff
	}
	low := strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ".")
	if m := reReturnHandThenLands.FindStringSubmatch(low); m != nil {
		nHand, nLand := reanimateCountWords[m[1]], reanimateCountWords[m[2]]
		return &gameast.Sequence{Items: []gameast.Effect{
			&gameast.Recurse{
				Query: gameast.Filter{Base: "permanent", Quantifier: "up_to_n", Count: gameast.NumInt(nHand),
					Targeted: true, Extra: []string{"nonland"}},
				FromZone:    "your_graveyard",
				Destination: "hand",
			},
			&gameast.Reanimate{
				Query: gameast.Filter{Base: "land", Quantifier: "up_to_n", Count: gameast.NumInt(nLand),
					Targeted: true},
				FromZone:    "your_graveyard",
				Destination: "battlefield_tapped",
				Controller:  "you",
			},
		}}
	}
	if r.Destination == "battlefield" && (strings.Contains(low, "to the battlefield tapped") || strings.HasSuffix(low, "onto the battlefield tapped")) &&
		!strings.Contains(low, "to your hand") && !strings.Contains(low, "into your hand") {
		r.Destination = "battlefield_tapped"
	}
	return eff
}
