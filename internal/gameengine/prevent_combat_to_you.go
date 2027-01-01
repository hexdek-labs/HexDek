package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// prevent_combat_to_you.go — "Prevent all combat damage that would be dealt
// to you this turn." (Inkshield, Druid's Deliverance), CR 615.1.
//
// The Prevent node carries no target, so it resolved as a global fog and
// stopped combat damage to every player. The spell's own sentence says
// "to you": the caster's seat is shielded for the turn instead. Inkshield
// goes on: "For each 1 damage prevented this way, create a 2/1 ... Inkling"
// (a per_damage_prevented node on the spell); that effect runs once per
// point the shield prevents.

const flagPreventCombatToYouTurn = "prevent_combat_to_you_turn"

// preventCombatRider is a "for each 1 damage prevented this way" effect
// waiting on a seat's shield this turn.
type preventCombatRider struct {
	seat   int
	turn   int
	card   *Card
	effect gameast.Effect
}

// preventCombatToYouThisTurn shields the controller when the resolving
// spell's sentence for e reads "... combat damage that would be dealt to
// you this turn". Returns false (leave the global fog) otherwise.
func preventCombatToYouThisTurn(gs *GameState, src *Permanent, e *gameast.Prevent) bool {
	if gs == nil || src == nil || src.Card == nil || src.Card.AST == nil {
		return false
	}
	found := false
	for _, ab := range src.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
			continue
		}
		if p, ok := st.Modification.Args[0].(*gameast.Prevent); ok && p == e &&
			strings.Contains(strings.ToLower(st.Raw), "combat damage that would be dealt to you this turn") {
			found = true
		}
	}
	if !found {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return true
	}
	if gs.Seats[seat].Flags == nil {
		gs.Seats[seat].Flags = map[string]int{}
	}
	gs.Seats[seat].Flags[flagPreventCombatToYouTurn] = gs.Turn + 1
	// Riders last the turn; drop earlier turns' so the list stays small.
	kept := gs.preventCombatRiders[:0:0]
	for _, r := range gs.preventCombatRiders {
		if r.turn == gs.Turn {
			kept = append(kept, r)
		}
	}
	gs.preventCombatRiders = kept
	for _, ab := range src.Card.AST.Abilities {
		if t, ok := ab.(*gameast.Triggered); ok && t.Trigger.Event == "per_damage_prevented" && t.Effect != nil {
			gs.preventCombatRiders = append(gs.preventCombatRiders, preventCombatRider{seat: seat, turn: gs.Turn, card: src.Card, effect: t.Effect})
		}
	}
	return true
}

// preventCombatDamageToYou prevents combat damage to a shielded seat and
// runs its riders once per point. Returns whether it prevented.
func preventCombatDamageToYou(gs *GameState, seatIdx, amount int, src *Permanent) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil || amount <= 0 {
		return false
	}
	s := gs.Seats[seatIdx]
	if s.Flags == nil || s.Flags[flagPreventCombatToYouTurn] != gs.Turn+1 {
		return false
	}
	gs.LogEvent(Event{
		Kind: "damage_prevented", Seat: seatIdx, Source: permanentName(src), Amount: amount,
		Details: map[string]interface{}{"reason": "prevent_combat_damage_to_you", "rule": "615.1"},
	})
	for _, r := range gs.preventCombatRiders {
		if r.seat != seatIdx || r.turn != gs.Turn {
			continue
		}
		proxy := &Permanent{Card: r.card, Controller: r.seat, Owner: r.card.Owner, Flags: map[string]int{}, Counters: map[string]int{}}
		for i := 0; i < amount; i++ {
			ResolveEffect(gs, proxy, r.effect)
		}
	}
	return true
}
