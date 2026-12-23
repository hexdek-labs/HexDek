package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// ChooseBlackMarketModes picks at least one mode when Mothman owns the trigger.
func (h *YggdrasilHat) ChooseBlackMarketModes(gs *gameengine.GameState, seat int) ([]string, string) {
	if !isMothmanPilot(gs, seat) {
		return nil, ""
	}
	player := gs.Seats[seat]
	if player.Life <= 1 {
		return []string{"treasure"}, "all_modes_lethal"
	}
	if player.Life <= 3 || len(player.Library) == 0 {
		return []string{"treasure"}, "conserve_life"
	}
	incoming := 0
	for _, opponent := range gs.Opponents(seat) {
		incoming = max(incoming, mothmanBoardPower(gs, opponent))
	}
	if player.Life > 8 && player.Life-3 <= incoming && len(player.Battlefield) > 0 {
		return []string{"creature"}, "need_blocker"
	}
	if player.Life-3 <= max(8, incoming) {
		return []string{"treasure"}, "conserve_life"
	}
	if h.mothmanRadiationWindfall(gs, seat) {
		return []string{"draw"}, "draw_windfall_after_radiation"
	}
	if player.Life-6 > max(14, incoming) {
		return []string{"treasure", "draw", "creature"}, "life_buffer"
	}
	return []string{"treasure", "draw"}, "mana_and_cards"
}
