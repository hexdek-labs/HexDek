package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// where_x_anthem.go — "<subject> get(s) +X/+X, where X is <count>".
//
// Knowledge Is Power ("Creatures you control get +X/+X, where X is the
// number of cards you've drawn this turn"), Exoskeletal Armor and
// Nighthowler ("... where X is the number of creature cards in all
// graveyards") export as a bare parsed_tail static. The lord grammar does
// not read a "where X is" rider, so nothing was registered: Varina hit for
// her base 4 with three cards drawn that turn (tape r18 g1704 #1135,
// #1453).
//
// The count is read live on every layer pass from state that does not go
// through the layer system (seat tallies, graveyards), so it cannot
// recurse. A subject or count this file doesn't know registers nothing.

var whereXAnthemRE = regexp.MustCompile(
	`^(creatures you control|enchanted creature|equipped creature|this creature and enchanted creature each) gets? \+x/\+(x|0), where x is the number of (.+)$`)

// whereXAnthemCount returns the live count for a "where X is the number of
// <basis>" basis, or nil when the basis is not understood.
func whereXAnthemCount(basis string) func(gs *GameState, src *Permanent) int {
	switch strings.TrimSpace(basis) {
	case "cards you've drawn this turn":
		return func(gs *GameState, src *Permanent) int {
			return seatCardsDrawnThisTurn(gs, src)
		}
	case "creature cards in all graveyards":
		return func(gs *GameState, _ *Permanent) int {
			n := 0
			for i := range gs.Seats {
				if gs.Seats[i] != nil {
					n += forEachCountGraveyard(gs, i, "creature")
				}
			}
			return n
		}
	case "creature cards in your graveyard":
		return func(gs *GameState, src *Permanent) int {
			if s := riderSeat(gs, src); s == nil {
				return 0
			}
			return forEachCountGraveyard(gs, src.Controller, "creature")
		}
	}
	return nil
}

// seatCardsDrawnThisTurn reads src's controller's draw tally for the turn
// (Seat.Turn.CardsDrawn, bumped by every draw and reset each game turn by
// ResetTurnTallies). The "cards_drawn_this_turn" seat flag is only ever
// cleared, never written, so it always reads 0.
func seatCardsDrawnThisTurn(gs *GameState, src *Permanent) int {
	if s := riderSeat(gs, src); s != nil {
		return s.Turn.CardsDrawn
	}
	return 0
}

// registerWhereXAnthem registers a parsed_tail "+X/+X, where X is ..."
// static. Returns false (nothing registered) for any other static.
func registerWhereXAnthem(gs *GameState, p *Permanent, st *gameast.Static) bool {
	if gs == nil || p == nil || p.Card == nil || st == nil || st.Modification == nil ||
		st.Modification.ModKind != "parsed_tail" || st.Condition != nil {
		return false
	}
	raw := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
	m := whereXAnthemRE.FindStringSubmatch(raw)
	if m == nil {
		return false
	}
	count := whereXAnthemCount(m[3])
	if count == nil {
		return false
	}
	subject, toughToo := m[1], m[2] == "x"
	src := p
	var pred func(*GameState, *Permanent) bool
	switch subject {
	case "creatures you control":
		pred = func(_ *GameState, t *Permanent) bool { return t != nil && t.Controller == src.Controller }
	case "enchanted creature", "equipped creature":
		pred = func(_ *GameState, t *Permanent) bool { return t != nil && src.AttachedTo != nil && t == src.AttachedTo }
	default: // this creature and enchanted creature each
		pred = func(_ *GameState, t *Permanent) bool {
			return t != nil && (t == src || (src.AttachedTo != nil && t == src.AttachedTo))
		}
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey("ast-where-x-anthem", src),
		Predicate:      pred,
		ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
			if !charsHaveType(chars.Types, "creature") {
				return
			}
			n := count(gs, src)
			chars.Power += n
			if toughToo {
				chars.Toughness += n
			}
		},
	})
	return true
}
