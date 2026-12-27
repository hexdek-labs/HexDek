package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Stridehangar Automaton — {3}, Artifact Creature — Construct, 2/2.
//
//	Thopters you control get +1/+1.
//	If one or more artifact tokens would be created under your control,
//	those tokens plus an additional 1/1 colorless Thopter artifact
//	creature token with flying are created instead.
//
// The anthem is a parsed_tail lord sentence the layer system registers
// (layers.go). The token clause is a replacement effect with no AST node
// (if_intervening_tail) — #1473, tape r4 g305: no Thopter with the Gremlin
// or Construct tokens. It runs as a state hook on token_created, so the
// Thopter is created with the tokens and nothing goes on the stack (a
// replacement is not a triggered ability). token_created's re-entrancy
// guard keeps the Thopter from feeding back into this.
func init() {
	registerStridehangarAutomaton(Global())
	AddResetHook(registerStridehangarAutomaton)
}

func registerStridehangarAutomaton(r *Registry) {
	r.OnStateHook("Stridehangar Automaton", "token_created", stridehangarExtraThopter)
}

// stridehangarArtifactTokenTypes are the predefined token subtypes that
// are artifacts even when "artifact" is not spelled out in the type list.
var stridehangarArtifactTokenTypes = map[string]bool{
	"artifact": true, "treasure": true, "clue": true, "food": true, "blood": true,
	"map": true, "gold": true, "powerstone": true, "junk": true, "incubator": true,
}

func stridehangarExtraThopter(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || perm.Card == nil || ctx == nil {
		return
	}
	// A token made by this event can't replace its own creation (a token
	// copy of this card; tape r16 g1504).
	if gameengine.TokenCreatedByCurrentEvent(gs, perm) {
		return
	}
	if seat, ok := ctx["controller_seat"].(int); !ok || seat != perm.Controller {
		return
	}
	if n, _ := ctx["count"].(int); n <= 0 {
		return
	}
	artifact := false
	switch types := ctx["types"].(type) {
	case []string:
		for _, t := range types {
			if stridehangarArtifactTokenTypes[strings.ToLower(t)] {
				artifact = true
			}
		}
	}
	if !artifact {
		return
	}
	tok := gameengine.CreateCreatureToken(gs, perm.Controller, "Thopter Token",
		[]string{"artifact", "creature", "thopter", "flying"}, 1, 1)
	if tok == nil {
		return
	}
	emit(gs, "stridehangar_extra_thopter", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller,
	})
}
