package hat

import (
	"slices"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

type sylvanLibraryReturns struct {
	game  *gameengine.GameState
	turn  int
	seat  int
	cards []*gameengine.Card
}

// RememberSylvanLibraryReturns receives only cards this pilot put back.
func (h *YggdrasilHat) RememberSylvanLibraryReturns(gs *gameengine.GameState, seat int, cards []*gameengine.Card) {
	if isMothmanPilot(gs, seat) {
		h.mothmanLibraryReturns = sylvanLibraryReturns{gs, gs.Turn, seat, slices.Clone(cards)}
	}
}

func (h *YggdrasilHat) observeMothmanLibraryChange(gs *gameengine.GameState, seat int, event *gameengine.Event) {
	known := h.mothmanLibraryReturns
	if known.game == nil {
		return
	}
	if known.game != gs || known.turn != gs.Turn {
		h.mothmanLibraryReturns = sylvanLibraryReturns{}
		return
	}
	if known.seat != seat || event.Seat != seat {
		return
	}
	from, _ := event.Details["from_zone"].(string)
	to, _ := event.Details["to_zone"].(string)
	shuffled, _ := event.Details["shuffled"].(bool)
	if shuffled || strings.Contains(event.Kind, "shuffle") ||
		(event.Kind == "zone_change" && (strings.HasPrefix(from, "library") || strings.HasPrefix(to, "library"))) {
		h.mothmanLibraryReturns = sylvanLibraryReturns{}
	}
}

func mothmanLargestOpponentHand(gs *gameengine.GameState, seat int) int {
	largest := 0
	for _, opponent := range gs.Opponents(seat) {
		largest = max(largest, len(gs.Seats[opponent].Hand))
	}
	return largest
}

func (h *YggdrasilHat) mothmanRadiationWindfall(gs *gameengine.GameState, seat int) bool {
	if !isMothmanPilot(gs, seat) || gs.Active != seat || gs.Step != "precombat_main" {
		return false
	}
	known := h.mothmanLibraryReturns
	if known.game != gs || known.turn != gs.Turn || known.seat != seat || len(known.cards) != 2 {
		return false
	}
	player := gs.Seats[seat]
	largest := mothmanLargestOpponentHand(gs, seat)
	if player.Flags["rad_counters"] != 1 || player.Life <= 12 ||
		largest < 5 || largest < len(player.Hand)+2 || known.cards[1].DisplayName() != "Windfall" {
		return false
	}
	if !gameengine.CanPayColoredCost(gameengine.AvailableColoredManaEstimate(gs, player), known.cards[1]) {
		return false
	}
	// Confirm only the cards the pilot already knows. A move or reorder
	// outside the observed zone-change path cancels the prediction.
	return len(player.Library) >= 2 && slices.Equal(known.cards, player.Library[:2])
}

func (h *YggdrasilHat) orderMothmanRadiation(gs *gameengine.GameState, seat int, triggers []*gameengine.StackItem) {
	modes, _ := h.ChooseBlackMarketModes(gs, seat)
	if !slices.Equal(modes, []string{"draw"}) || !h.mothmanRadiationWindfall(gs, seat) {
		return
	}
	radiation, connections := -1, -1
	for i, item := range triggers {
		if gameengine.IsRadiationTrigger(item) {
			radiation = i
		}
		if item != nil && item.Card != nil && item.Card.DisplayName() == "Black Market Connections" {
			connections = i
		}
	}
	if radiation < 0 || connections < 0 {
		return
	}
	if radiation < connections {
		triggers[radiation], triggers[connections] = triggers[connections], triggers[radiation]
	}
}
