package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// anthem_commander_casts.go — "Spirits you control get +1/+1 for each time
// you've cast your commander from the command zone this game" (Vanguard of
// the Restless; tape r12 g1102: King of the Oathbreakers had been cast
// from the command zone once and every Spirit was still missing +1/+1)
// and the "creatures you control" version. The static exported as a bare
// parsed_tail, which registers nothing.
//
// The count is the controller's commander casts from the command zone
// (the commander-tax tally, CR 903.8).

var reCommanderCastAnthem = regexp.MustCompile(`^([a-z]+) you control get \+(\d+)/\+(\d+) for each time you've cast your commander from the command zone this game$`)

func registerCommanderCastAnthems(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "parsed_tail" || st.Condition != nil {
			continue
		}
		m := reCommanderCastAnthem.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), "."))
		if m == nil {
			continue
		}
		pred, ok := nounToPermPredicate(m[1])
		if !ok {
			continue
		}
		pw, tg := 0, 0
		for _, ch := range m[2] {
			pw = pw*10 + int(ch-'0')
		}
		for _, ch := range m[3] {
			tg = tg*10 + int(ch-'0')
		}
		src := p
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerPT, Sublayer: "c",
			Timestamp:      src.Timestamp,
			SourcePerm:     src,
			SourceCardName: src.Card.DisplayName(),
			ControllerSeat: src.Controller,
			HandlerID:      layerHandlerKey("commander-cast-anthem-"+itoaLayers(i), src),
			Predicate: func(_ *GameState, t *Permanent) bool {
				return t != nil && t.Controller == src.Controller && pred(t)
			},
			ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
				if !charsHaveType(chars.Types, "creature") {
					return
				}
				n := commanderCastsFromCommandZone(gs, src.Controller)
				chars.Power += pw * n
				chars.Toughness += tg * n
			},
		})
	}
}

// commanderCastsFromCommandZone totals seat's commander casts from the
// command zone this game.
func commanderCastsFromCommandZone(gs *GameState, seat int) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, c := range gs.Seats[seat].CommanderCastCounts {
		n += c
	}
	return n
}
