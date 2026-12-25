package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGimbalGremlinProdigy wires Gimbal, Gremlin Prodigy.
//
// Oracle text:
//
//	Artifact creatures you control have trample.
//	At the beginning of your end step, create a 0/0 red Gremlin artifact
//	creature token. Put X +1/+1 counters on it, where X is the number of
//	differently named artifact tokens you control.
//
// The AST splits the end-step ability: the trigger's effect makes a 0/0
// token (typed without "creature"), and "put X +1/+1 counters on it" is a
// separate continuation whose "it" resolved to Gimbal and whose X was not
// evaluated (tape review r2 P3: Gimbal grew every turn while 0/0
// non-creature Gremlins piled up). This handler owns the whole ability;
// owning "end_step" suppresses the AST trigger (phases.go).
//
// X counts after the Gremlin is created, so the new Gremlin's own name
// counts. If a replacement effect creates more than one Gremlin, each one
// gets the counters.
func registerGimbalGremlinProdigy(r *Registry) {
	r.OnTrigger("Gimbal, Gremlin Prodigy", "end_step", gimbalEndStep)
}

func gimbalEndStep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "gimbal_gremlin_end_step"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := perm.Controller
	if active, ok := ctx["active_seat"].(int); ok && active != seat {
		return
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return
	}
	gremlins := gameengine.CreateDoubledTokens(gs, seat, 1, perm, func() *gameengine.Permanent {
		tok := gameengine.CreateCreatureToken(gs, seat, "Gremlin Token",
			[]string{"artifact", "creature", "gremlin"}, 0, 0)
		if tok != nil && tok.Card != nil {
			tok.Card.Colors = []string{"R"}
		}
		return tok
	})
	x := gimbalDistinctArtifactTokenNames(gs, seat)
	for _, g := range gremlins {
		if g == nil || x <= 0 {
			continue
		}
		gameengine.PutCountersTriggered(gs, g, "+1/+1", x, perm)
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     seat,
		"gremlins": len(gremlins),
		"x":        x,
	})
}

// gimbalDistinctArtifactTokenNames counts the differently named artifact
// tokens seat controls.
func gimbalDistinctArtifactTokenNames(gs *gameengine.GameState, seat int) int {
	names := map[string]bool{}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || !p.IsToken() || !cardHasType(p.Card, "artifact") {
			continue
		}
		// A token with no name of its own is named for its subtypes plus
		// "Token" (CR 111.4), but some token makers name a Treasure just
		// "Treasure": compare without the suffix so one kind of token is
		// one name (tape r7 g605: Treasure and Treasure Token counted 2).
		n := strings.ToLower(strings.TrimSpace(p.Card.DisplayName()))
		names[strings.TrimSuffix(n, " token")] = true
	}
	return len(names)
}
