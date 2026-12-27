package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Worldwalker Helm — {2}{U} Artifact.
//
//	If you would create one or more artifact tokens, instead create those
//	tokens plus an additional Map token.
//	{1}{U}, {T}: Create a token that's a copy of target artifact token you
//	control.
//
// The replacement exports as an if_intervening_tail node nothing reads,
// so Gremlins, Thopters and token copies arrived without a Map and no Map
// ever appeared (tape r6 g505 #566, #817, #1109). Same shape as Peregrin
// Took: a token_created state hook (nothing goes on the stack), once per
// creation event (gs.TokenEventSeq), only when the event made artifact
// tokens under Helm's controller. token_created's re-entrancy guard keeps
// the Map itself from feeding back in.
func init() {
	registerWorldwalkerHelm(Global())
	AddResetHook(registerWorldwalkerHelm)
}

func registerWorldwalkerHelm(r *Registry) {
	r.OnStateHook("Worldwalker Helm", "token_created", worldwalkerHelmExtraMap)
}

const worldwalkerHelmSeqFlag = "worldwalker_helm_map_event_seq"

func worldwalkerHelmExtraMap(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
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
	if types, ok := ctx["types"].([]string); ok {
		for _, t := range types {
			if t == "artifact" {
				artifact = true
				break
			}
		}
	}
	if !artifact {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	// TokenEventSeq is >= 1 once any event has fired; store seq+1 so the
	// zero value means "never".
	if gs.TokenEventSeq > 0 && perm.Flags[worldwalkerHelmSeqFlag] == gs.TokenEventSeq+1 {
		return
	}
	perm.Flags[worldwalkerHelmSeqFlag] = gs.TokenEventSeq + 1
	gameengine.CreateMapToken(gs, perm.Controller)
	emit(gs, "worldwalker_helm_extra_map", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller,
	})
}
