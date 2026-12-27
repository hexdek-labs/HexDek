package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_unless_riders.go — the sentences after "Counter target spell
// unless its controller pays {N}."
//
//	Divert Disaster      "If they do, you create a Lander token."
//	Assimilate Essence   "If they do, you incubate 2."
//	Don't Make a Sound   "If they do, surveil 2."
//	Power Sink           "If that player doesn't, they tap all lands with
//	                      mana abilities they control and lose all unspent
//	                      mana."
//	Mindswipe            "Mindswipe deals X damage to that spell's
//	                      controller."
//
// The exporter writes the "if they do / if that player doesn't" sentences
// as if_intervening_tail gates on a prev_action_response condition, which
// no producer answered, so the spell body left them out; and "that
// spell's controller" as Filter{base: "that"}, which named nobody.
//
// The generic counter resolver records, in this resolution's effect
// chain, the controller of the spell it targeted and whether that player
// paid the unless cost. The tail gate reads the pay result; the damage
// and the Power Sink tap read the targeted spell's controller.

// chainRecordCounterTarget notes the controller of the spell a counterspell
// in this resolution targeted (countered or not).
func chainRecordCounterTarget(gs *GameState, seat int) {
	if ch := currentChain(gs); ch != nil && seat >= 0 {
		ch.counterTargetSeat = seat + 1
	}
}

// chainRecordUnlessPaid notes whether that controller paid the unless cost.
func chainRecordUnlessPaid(gs *GameState, paid bool) {
	if ch := currentChain(gs); ch != nil {
		if paid {
			ch.unlessPaid = 1
		} else {
			ch.unlessPaid = 2
		}
	}
}

// counterTargetSeat returns the controller of the spell this resolution's
// counterspell targeted, when that player is still in the game.
func counterTargetSeat(gs *GameState) (int, bool) {
	ch := currentChain(gs)
	if ch == nil || ch.counterTargetSeat == 0 {
		return -1, false
	}
	seat := ch.counterTargetSeat - 1
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return -1, false
	}
	return seat, true
}

// prevActionResponseArg reads an if_intervening_tail condition of the
// shape Modification{prev_action_response, [subject, affirm|deny]}.
func prevActionResponseArg(arg interface{}) (subject string, affirm bool, ok bool) {
	m, isMod := arg.(*gameast.Modification)
	if !isMod || m == nil || m.ModKind != "prev_action_response" || len(m.Args) < 2 {
		return "", false, false
	}
	subject, _ = m.Args[0].(string)
	verdict, _ := m.Args[1].(string)
	switch verdict {
	case "affirm":
		return subject, true, true
	case "deny":
		return subject, false, true
	}
	return "", false, false
}

// unlessResponseTailAllows decides "if they do" / "if that player
// doesn't" against the unless-cost result recorded this resolution. A
// resolving instant or sorcery with no recorded result fails closed (the
// gate names a choice nobody made); other sources stay undecided, as
// before.
func unlessResponseTailAllows(gs *GameState, src *Permanent, cond interface{}) (allow, decided, matched bool) {
	subject, affirm, ok := prevActionResponseArg(cond)
	if !ok {
		return false, false, false
	}
	switch subject {
	case "they", "that_player", "the_player":
	default:
		return false, false, false
	}
	if ch := currentChain(gs); ch != nil && ch.unlessPaid != 0 {
		return (ch.unlessPaid == 1) == affirm, true, true
	}
	if currentResolvingSpell(gs, src) != nil {
		return false, true, true
	}
	return false, false, true
}

// isPrevActionResponseTail: an if_intervening_tail condition this file can
// decide for a resolving spell.
func isPrevActionResponseTail(cond interface{}) bool {
	subject, _, ok := prevActionResponseArg(cond)
	return ok && (subject == "they" || subject == "that_player" || subject == "the_player")
}

// thatSpellsControllerTarget: "deals X damage to that spell's controller"
// (Mindswipe) after a counterspell — the targeted spell's controller.
func thatSpellsControllerTarget(gs *GameState, e *gameast.Damage) (Target, bool) {
	if e == nil || e.Target.Base != "that" {
		return Target{}, false
	}
	if !strings.Contains(strings.ToLower(resolvingNodeRaw(gs, e)), "that spell's controller") {
		return Target{}, false
	}
	seat, ok := counterTargetSeat(gs)
	if !ok {
		return Target{}, false
	}
	return Target{Kind: TargetKindSeat, Seat: seat}, true
}

// reResTapAllLandsLoseMana: Power Sink's "they tap all lands with mana
// abilities they control and lose all unspent mana".
var reResTapAllLandsLoseMana = regexp.MustCompile(`^(?:they|that player) taps? all lands(?: with mana abilities)? they control(?: and loses? all unspent mana)?\.?$`)

// resolveTapAllLandsResidual taps every land the targeted spell's
// controller controls and empties their mana pool.
func resolveTapAllLandsResidual(gs *GameState, src *Permanent, raw string) bool {
	low := strings.ToLower(strings.TrimSpace(raw))
	if !reResTapAllLandsLoseMana.MatchString(low) {
		return false
	}
	seat, ok := counterTargetSeat(gs)
	if !ok {
		return false
	}
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsLand() && !p.Tapped {
			p.Tapped = true
			n++
		}
	}
	if strings.Contains(low, "unspent mana") {
		gs.Seats[seat].ManaPool = 0
		SyncManaAfterSpend(gs.Seats[seat])
	}
	gs.LogEvent(Event{
		Kind:   "tap_all_lands",
		Seat:   seat,
		Source: sourceName(src),
		Amount: n,
	})
	return true
}
