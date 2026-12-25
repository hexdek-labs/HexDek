package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerPrimoTheUnbounded wires Primo, the Unbounded. Batch #33.
//
// Oracle text (Streets of New Capenna Commander, {X}{G}{G}{U}, Legendary
// Creature — Fractal Wolf, 0/0):
//
//	Trample
//	Primo enters with twice X +1/+1 counters on it.
//	Whenever one or more creatures you control with base power 0 deal
//	combat damage to a player, create a 0/0 green and blue Fractal
//	creature token. Put a number of +1/+1 counters on it equal to the
//	damage dealt.
//
// Implementation:
//   - Trample: AST keyword.
//   - OnCast: capture StackItem.ChosenX into gs.Flags["_primo_x_<seat>"]
//     so the ETB hook (which doesn't see the stack item) can read it.
//   - ETB: read the X flag (consume it), add 2X +1/+1 counters.
//   - The combat trigger runs on the combat damage step event: once per
//     player dealt damage by creatures Primo's controller controls with
//     base power 0, per step, making one Fractal with that much damage in
//     +1/+1 counters (#1442). It used to run per creature that connected
//     and pool the damage into one end-of-combat token.
func registerPrimoTheUnbounded(r *Registry) {
	r.OnCast("Primo, the Unbounded", primoOnCast)
	r.OnETB("Primo, the Unbounded", primoETB)
	onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r, "Primo, the Unbounded", primoBasePower0, primoCombatDamage)
}

func primoBasePower0(gs *gameengine.GameState, src *gameengine.Permanent) bool {
	return src != nil && gameengine.GetEffectiveCharacteristics(gs, src).BasePower == 0
}

func primoCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	amount, _ := ctx["amount"].(int)
	if amount <= 0 {
		return
	}
	primoCreateFractalToken(gs, perm, amount)
}

func primoOnCast(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["_primo_x_"+intToStr(item.Controller)] = item.ChosenX
}

func primoETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "primo_the_unbounded_etb_with_2x_counters"
	if gs == nil || perm == nil {
		return
	}
	x := 0
	key := "_primo_x_" + intToStr(perm.Controller)
	if gs.Flags != nil {
		if v, ok := gs.Flags[key]; ok {
			x = v
			delete(gs.Flags, key)
		}
	}
	if x < 0 {
		x = 0
	}
	counters := 2 * x
	if counters > 0 {
		perm.AddCounter("+1/+1", counters)
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"x_value":        x,
		"counters_added": counters,
	})
}

func primoCreateFractalToken(gs *gameengine.GameState, primo *gameengine.Permanent, counters int) {
	const slug = "primo_the_unbounded_fractal_token_create"
	if gs == nil || primo == nil {
		return
	}
	// Minted through the token pipeline (#1468): it used to append a raw
	// Permanent, skipping token doublers, InstanceID minting and
	// token_created triggers. The +1/+1 counters are a separate "put"
	// after creation, so counter doublers apply; if a replacement creates
	// more than one Fractal, each gets them.
	seatIdx := primo.Controller
	gameengine.CreateDoubledTokens(gs, seatIdx, 1, primo, func() *gameengine.Permanent {
		tok := gameengine.CreateCreatureToken(gs, seatIdx, "Fractal Token", []string{"creature", "fractal"}, 0, 0)
		if tok == nil {
			return nil
		}
		tok.Card.Colors = []string{"G", "U"}
		tok.Card.TypeLine = "Token Creature — Fractal"
		tok.Flags["primo_fractal_token"] = 1
		if counters > 0 {
			gameengine.PutCountersTriggered(gs, tok, "+1/+1", counters, primo)
		}
		return tok
	})
	emit(gs, slug, primo.Card.DisplayName(), map[string]interface{}{
		"seat":     primo.Controller,
		"counters": counters,
	})
}
