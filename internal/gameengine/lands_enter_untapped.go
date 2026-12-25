package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// lands_enter_untapped.go — "Lands you control enter untapped" (Horizon
// Explorer; the exporter's lands_enter_untapped static). The kind had no
// reader, so with Horizon Explorer out Opulent Palace still entered tapped
// (tape r7 g604). The replacement wins over the land's own "enters
// tapped" and over an effect that puts it onto the battlefield tapped, so
// it runs after those have set the tapped state.

// ApplyLandsEnterUntapped untaps an entering land whose controller
// controls a permanent with a lands_enter_untapped static.
func ApplyLandsEnterUntapped(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || !perm.Tapped || !perm.IsLand() {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil || st.Modification.ModKind != "lands_enter_untapped" {
				continue
			}
			perm.Tapped = false
			if perm.Flags != nil {
				delete(perm.Flags, "enters_tapped")
			}
			gs.LogEvent(Event{
				Kind:   "enters_untapped",
				Seat:   seat,
				Source: perm.Card.DisplayName(),
				Details: map[string]interface{}{
					"mod_kind": "lands_enter_untapped",
					"by":       p.Card.DisplayName(),
				},
			})
			return
		}
	}
}
