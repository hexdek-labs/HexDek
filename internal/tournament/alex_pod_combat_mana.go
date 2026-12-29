package tournament

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// manaForCombat picks the lands and rocks that stay untapped in the first main
// phase because the deck plan wants their mana in combat: colourless mana
// first, then the lands with the fewest colours.
func manaForCombat(gs *gameengine.GameState, seat *gameengine.Seat) map[*gameengine.Permanent]bool {
	h, ok := seat.Hat.(interface {
		ManaForCombat(*gameengine.GameState, int) int
	})
	if !ok || gs.Active != seat.Idx || gs.Step != "precombat_main" {
		return nil
	}
	need := h.ManaForCombat(gs, seat.Idx)
	if need == 0 {
		return nil
	}
	type source struct {
		p            *gameengine.Permanent
		mana, colors int
	}
	var sources []source
	for _, p := range seat.Battlefield {
		if p == nil || p.Tapped || p.PhasedOut {
			continue
		}
		if p.IsLand() && gameengine.LandColorFlexibility(gs, p) > 0 && !gameengine.IsFilterLand(p.Card) {
			sources = append(sources, source{p, 1, colorCount(func(c string) bool { return gameengine.LandCanProduceColor(p.Card, c) })})
		}
		text := gameengine.OracleTextLower(p.Card)
		if gameengine.IsArtifactOnly(p) && !gameengine.ArtifactHasDestructiveCost(p) && strings.Contains(text, "{t}: add {c}") &&
			colorCount(func(c string) bool { return strings.Contains(text, "{"+strings.ToLower(c)+"}") }) == 0 {
			sources = append(sources, source{p, gameengine.ArtifactManaPotential(p), 0})
		}
	}
	sort.SliceStable(sources, func(i, j int) bool {
		a, b := sources[i], sources[j]
		if a.colors != b.colors {
			return a.colors < b.colors
		}
		return a.mana == need && b.mana != need // one that fits exactly
	})
	held := map[*gameengine.Permanent]bool{}
	for _, s := range sources {
		if need <= 0 {
			break
		}
		held[s.p] = true
		need -= s.mana
	}
	if need > 0 {
		return nil
	}
	return held
}

func colorCount(makes func(string) bool) (n int) {
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if makes(c) {
			n++
		}
	}
	return
}
