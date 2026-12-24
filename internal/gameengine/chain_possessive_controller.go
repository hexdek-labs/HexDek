package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// chain_possessive_controller.go — #1322 (Rapid Hybridization).
//
// "Destroy target creature. It can't be regenerated. That creature's
// controller creates a 3/3 green Frog Lizard creature token." The third
// sentence is exported as Modification{chain_possessive_controller,
// ["that creature's controller creates …"]}, which had no case, so no
// Frog Lizard was ever made (and Solitude / Swords-style "that creature's
// controller gains life equal to its power" gained nothing). "That
// creature" is the object the earlier effect of the same resolution acted
// on (effect_chain.go); its controller performs the rest of the sentence.
//
// Handled: "creates <token>" (via the residual token grammar) and "gains
// life equal to its power|toughness". Anything else returns false and
// stays on the census.

func resolveChainPossessiveController(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	txt := strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0)))
	var rest string
	for _, p := range []string{"that creature's controller ", "that permanent's controller "} {
		if r, ok := strings.CutPrefix(txt, p); ok {
			rest = r
			break
		}
	}
	if rest == "" {
		return false
	}
	obj, ok := chainStatObject(gs, src, "referent")
	if !ok || obj.perm == nil {
		return false
	}
	seat := obj.perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	switch {
	case strings.HasPrefix(rest, "creates "):
		proxy := &Permanent{Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
		if src != nil {
			proxy.Card = src.Card
		}
		return resolveTokensResidual(gs, proxy, "create "+strings.TrimPrefix(rest, "creates "))
	case rest == "gains life equal to its power":
		if obj.power > 0 {
			GainLife(gs, seat, obj.power, sourceName(src))
		}
		return true
	case rest == "gains life equal to its toughness":
		if obj.toughness > 0 {
			GainLife(gs, seat, obj.toughness, sourceName(src))
		}
		return true
	}
	return false
}
