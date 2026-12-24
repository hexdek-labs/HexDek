package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tutor_put_destination.go — #1322 (Goblin Engineer and the
// "search … put it into your graveyard / onto the battlefield" family).
//
// The parser splits "search your library for an artifact card, put it into
// your graveyard, then shuffle" into Tutor{destination: hand} followed by a
// put_effect Modification carrying the real destination as text. Resolved
// literally, the tutored card went to HAND and the put_effect then milled
// an unrelated card (Goblin Engineer tutored the artifact to hand and put a
// Plains in the graveyard). foldTutorPutDestination merges the pair: the
// tutor takes the stated destination and the put_effect is dropped. The
// AST is shared across games, so the Tutor is copied, never mutated.

// tutorPutDestination maps a put_effect's text to a placeTutoredCard
// destination. Only plain referent wordings ("put it/that card/them/those
// cards …") are folded; anything with an extra clause (attached to, under
// another player's control, the other cards …) is left alone.
func tutorPutDestination(arg string) (string, bool) {
	t := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(arg)), ".")
	var rest string
	for _, ref := range []string{"put it ", "put that card ", "put them ", "put those cards "} {
		if r, ok := strings.CutPrefix(t, ref); ok {
			rest = r
			break
		}
	}
	switch rest {
	case "into your graveyard":
		return "graveyard", true
	case "onto the battlefield":
		return "battlefield", true
	case "onto the battlefield tapped":
		return "battlefield_tapped", true
	}
	return "", false
}

// unwrapOptionalTutor returns the Tutor under any Optional_ wrappers, and a
// rebuild func that re-wraps a replacement Tutor the same way.
func unwrapOptionalTutor(e gameast.Effect) (*gameast.Tutor, func(*gameast.Tutor) gameast.Effect) {
	switch v := e.(type) {
	case *gameast.Tutor:
		return v, func(t *gameast.Tutor) gameast.Effect { return t }
	case *gameast.Optional_:
		inner, rebuild := unwrapOptionalTutor(v.Body)
		if inner == nil {
			return nil, nil
		}
		return inner, func(t *gameast.Tutor) gameast.Effect {
			cp := *v
			cp.Body = rebuild(t)
			return &cp
		}
	}
	return nil, nil
}

func foldTutorPutDestination(items []gameast.Effect) []gameast.Effect {
	var out []gameast.Effect
	for i := 0; i < len(items); i++ {
		if i+1 < len(items) {
			if tut, rebuild := unwrapOptionalTutor(items[i]); tut != nil &&
				(tut.Destination == "" || tut.Destination == "hand") {
				if me, ok := items[i+1].(*gameast.ModificationEffect); ok && me.ModKind == "put_effect" {
					if dest, ok := tutorPutDestination(modArgString(me.Args, 0)); ok {
						if out == nil {
							out = append([]gameast.Effect(nil), items[:i]...)
						}
						cp := *tut
						cp.Destination = dest
						out = append(out, rebuild(&cp))
						i++ // drop the put_effect
						continue
					}
				}
			}
		}
		if out != nil {
			out = append(out, items[i])
		}
	}
	if out == nil {
		return items
	}
	return out
}
