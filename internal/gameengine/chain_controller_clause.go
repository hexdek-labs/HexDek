package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// chain_controller_clause.go — "Its controller creates a 3/3 green Ape
// creature token" (Pongify, Generous Gift, Beast Within's kin, Swan Song),
// "its controller discards a card" (Assassin's Strike), "its controller
// mills four cards" (Countermand), "its controller loses life equal to its
// power plus its toughness" (Phthisis), "its controller sacrifices it".
//
// The exporter types these later sentences as chain_controller_creates /
// chain_controller_verb / chain_controller_loses_var, and nothing in the
// engine read those kinds: the spell destroyed the creature and its
// controller never got the token (and the census counted the card as
// fully typed). "Its" is the object the ability just acted on: the chain's
// last object, the trigger's event object or the announced target, by last
// known information (chainStatObject "referent"; CR 608.2h). Its controller
// does the rest of the sentence.

const chainControllerClauseKind = "chain_controller_clause"

// chainControllerKinds are the exporter kinds this file reads.
var chainControllerKinds = map[string]bool{
	"chain_controller_creates":  true,
	"chain_controller_verb":     true,
	"chain_controller_loses_var": true,
	"chain_that_player_loses":    true,
	"chain_that_player_draws":    true,
}

var reChainControllerSubject = regexp.MustCompile(`^(?:its controller|that (?:creature|permanent|card|spell)'s controller) (.+)$`)

// reThatPlayerSubject: "that player <does ...>" (Blizzard Specter's "that
// player returns a permanent they control to its owner's hand", Crosstown
// Courier's "that player mills that many cards").
var reThatPlayerSubject = regexp.MustCompile(`^that player ([a-z]+s) (.+)$`)

// chainControllerVerbs turns the third-person verb into the imperative the
// residual reader takes for "you".
var chainControllerVerbs = map[string]string{
	"creates": "create", "draws": "draw", "discards": "discard", "mills": "mill",
	"reveals": "reveal", "exiles": "exile", "scries": "scry", "surveils": "surveil",
	"loses": "you lose", "gains": "you gain", "shuffles": "shuffle",
	"sacrifices": "sacrifice", "returns": "return",
}

// thatPlayerSeat is the player "that player" names: the resolving
// trigger's event player, else the player the ability targeted.
func thatPlayerSeat(gs *GameState) (int, bool) {
	if seat, ok := thatPlayerEventSeat(gs); ok {
		return seat, true
	}
	for _, t := range gs.announcedTargets {
		if t.Kind == TargetKindSeat && t.Seat >= 0 && t.Seat < len(gs.Seats) && gs.Seats[t.Seat] != nil && !gs.Seats[t.Seat].Lost {
			return t.Seat, true
		}
	}
	return -1, false
}

// resolveThatPlayerText does "that player <verb> ..." for that player.
func resolveThatPlayerText(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reThatPlayerSubject.FindStringSubmatch(low)
	if gs == nil || m == nil {
		return false
	}
	imp, ok := chainControllerVerbs[m[1]]
	if !ok {
		return false
	}
	seat, ok := thatPlayerSeat(gs)
	if !ok {
		return false
	}
	// "their" / "they" in the rest are that player's, which is "your" /
	// "you" for the player doing it.
	rest := strings.NewReplacer(" their ", " your ", " they ", " you ").Replace(" " + m[2] + " ")
	proxy := &Permanent{Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
	if src != nil {
		proxy.Card = src.Card
	}
	return resolveResidualByText(gs, proxy, imp+" "+strings.TrimSpace(rest))
}

// chainReferentSeat is the controller of the object "its" names.
func chainReferentSeat(gs *GameState, src *Permanent) (chainObject, int, bool) {
	obj, ok := chainStatObject(gs, src, "referent")
	if ok && obj.perm != nil && obj.perm.Controller >= 0 && obj.perm.Controller < len(gs.Seats) {
		return obj, obj.perm.Controller, true
	}
	// A spell target ("Counter target spell. Its controller mills four
	// cards.") has no permanent: its controller is the stack item's.
	for _, t := range gs.announcedTargets {
		if t.Stack != nil && t.Stack.Controller >= 0 && t.Stack.Controller < len(gs.Seats) {
			return obj, t.Stack.Controller, true
		}
	}
	return chainObject{}, -1, false
}

// resolveChainControllerText does "<its controller> <verb> ..." for the
// referent's controller. False when the sentence is not one it reads.
func resolveChainControllerText(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reChainControllerSubject.FindStringSubmatch(low)
	if gs == nil || m == nil {
		return false
	}
	rest := m[1]
	verb, tail, _ := strings.Cut(rest, " ")
	if strings.HasPrefix(rest, "may ") {
		return false // chain_controller_may / chain_controller_basic_search.go
	}
	obj, seat, ok := chainReferentSeat(gs, src)
	if !ok || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return false
	}
	switch {
	case rest == "sacrifices it":
		if obj.perm != nil && permanentOnBattlefield(gs, obj.perm) {
			SacrificePermanent(gs, obj.perm, sourceName(src))
		}
		reportEffectOutcome(gs, true)
		return true
	case strings.HasPrefix(rest, "loses life equal to "):
		n, ok := chainControllerAmount(gs, src, obj, strings.TrimPrefix(rest, "loses life equal to "))
		if !ok {
			return false
		}
		if n > 0 {
			LoseLife(gs, seat, n, sourceName(src))
		}
		reportEffectOutcome(gs, true)
		return true
	}
	imp, ok := chainControllerVerbs[verb]
	if !ok {
		return false
	}
	proxy := &Permanent{Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
	if src != nil {
		proxy.Card = src.Card
	}
	return resolveResidualByText(gs, proxy, imp+" "+tail)
}

// chainControllerAmount reads "its power", "its toughness", "its power
// plus its toughness", "its mana value" (the referent by last known
// information) or a count the engine knows ("the number of creatures you
// control": you, the ability's controller).
func chainControllerAmount(gs *GameState, src *Permanent, obj chainObject, phrase string) (int, bool) {
	switch phrase {
	case "its power":
		return obj.power, obj.perm != nil || obj.card != nil
	case "its toughness":
		return obj.toughness, obj.perm != nil || obj.card != nil
	case "its power plus its toughness":
		return obj.power + obj.toughness, obj.perm != nil || obj.card != nil
	case "its mana value":
		return obj.manaValue, obj.perm != nil || obj.card != nil
	}
	if cnt, ok := parseSelfCalcCount(phrase); ok {
		return cnt(gs, src), true
	}
	return 0, false
}

// chainControllerEffect turns a chain_controller_* static into a later
// sentence of the ability or spell before it, or nil.
func chainControllerEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Condition != nil || st.Modification == nil || !chainControllerKinds[st.Modification.ModKind] ||
		len(st.Modification.Args) == 0 {
		return nil
	}
	txt, _ := st.Modification.Args[0].(string)
	if txt == "" {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: chainControllerClauseKind, Args: []interface{}{txt}}
}
