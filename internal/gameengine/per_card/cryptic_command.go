package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerCrypticCommand wires Cryptic Command.
//
// Oracle text (verified via hexdek.dev/api/oracle/card/Cryptic%20Command):
//
//	Choose two —
//	  • Counter target spell.
//	  • Return target permanent to its owner's hand.
//	  • Tap all creatures your opponents control.
//	  • Draw a card.
//
// {1}{U}{U}{U} Instant. The original 4-mode flex spell. cEDH plays as
// a 1-card tempo swing; the canonical "draw + counter" or "tap +
// bounce" lines are commander-defining for U/x control shells.
//
// Implementation extends the Mystic Confluence pattern with two key
// changes:
//   - 4 modes instead of 3, choose 2 distinct (Cryptic Command does
//     NOT allow repeats — different from Mystic Confluence).
//   - Adds the "tap all opp creatures" mode (sweep all seats' battle-
//     fields and tap untapped opp creatures).
//
// Mode-scoring heuristic same shape as Mystic Confluence:
//   - counter: 30 if a counterable opp spell exists, 0 otherwise
//   - bounce:  10 + perm.Power() if a legal opp permanent exists
//   - tap:     2 * count of untapped opp creatures
//   - draw:    5 (steady value)
//
// Pick top 2 scored modes WITHOUT replacement, as the spell is cast
// (modal_cast_modes.go); at resolution the chosen modes are carried out
// and a counter mode whose spell is gone does nothing.
func registerCrypticCommand(r *Registry) {
	r.OnCast("Cryptic Command", onCastChooseModes(crypticCommandCastModes))
	r.OnResolve("Cryptic Command", crypticCommandResolve)
}

// crypticCommandModeNames are Cryptic Command's modes in printed order.
var crypticCommandModeNames = []string{"counter", "bounce", "tap", "draw"}

// crypticCommandPolicy scores the modes against the board now and returns
// the two to choose.
func crypticCommandPolicy(gs *gameengine.GameState, seat int) []string {
	scores := map[string]int{}
	if target := findCounterableSpell(gs, seat, nil); target != nil {
		scores["counter"] = 30
	}
	if best := pickCrypticCommandBounceTarget(gs, seat); best != nil {
		scores["bounce"] = 10 + best.Power()
	}
	if untapped := countUntappedOppCreatures(gs, seat); untapped > 0 {
		scores["tap"] = 2 * untapped
	}
	scores["draw"] = 5
	return pickTop2Modes(scores)
}

// crypticCommandCastModes chooses Cryptic Command's modes as it is cast
// (CR 700.2a), and the spell its counter mode is aimed at.
func crypticCommandCastModes(gs *gameengine.GameState, item *gameengine.StackItem) ([]int, *gameengine.StackItem) {
	var modes []int
	var counter *gameengine.StackItem
	for _, name := range crypticCommandPolicy(gs, item.Controller) {
		for i, n := range crypticCommandModeNames {
			if n == name {
				modes = append(modes, i)
			}
		}
		if name == "counter" {
			counter = findCounterableSpell(gs, item.Controller, nil)
		}
	}
	return modes, counter
}

func crypticCommandResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "cryptic_command"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	// The modes chosen as Cryptic Command was cast (CR 700.2a). Without
	// a recorded choice (a path that skipped the cast hook), choose now.
	var picked []string
	locked := false
	if modes, ok := gameengine.CastModalModes(item); ok {
		locked = true
		for _, i := range modes {
			if i >= 0 && i < len(crypticCommandModeNames) {
				picked = append(picked, crypticCommandModeNames[i])
			}
		}
	} else {
		picked = crypticCommandPolicy(gs, seat)
	}
	chosen := []string{}
	for _, mode := range picked {
		switch mode {
		case "counter":
			var target *gameengine.StackItem
			if locked {
				// A counter mode whose spell is gone does nothing
				// (CR 608.2b).
				if target = lockedCounterTarget(gs, item, slug); target == nil {
					chosen = append(chosen, "counter_fizzled")
					continue
				}
			} else if target = findCounterableSpell(gs, seat, nil); target == nil {
				drawOne(gs, seat, "Cryptic Command")
				chosen = append(chosen, "draw_fallback")
				continue
			}
			target.Countered = true
			emitCounter(gs, slug, "Cryptic Command", seat, target)
			chosen = append(chosen, "counter")
		case "bounce":
			best := pickCrypticCommandBounceTarget(gs, seat)
			if best == nil {
				if !locked {
					drawOne(gs, seat, "Cryptic Command")
					chosen = append(chosen, "draw_fallback")
				}
				continue
			}
			gameengine.BouncePermanent(gs, best, nil, "hand")
			chosen = append(chosen, "bounce")
		case "tap":
			n := tapAllOppCreatures(gs, seat)
			chosen = append(chosen, "tap")
			gs.LogEvent(gameengine.Event{
				Kind:   "tap_all_opp_creatures",
				Seat:   seat,
				Source: "Cryptic Command",
				Amount: n,
			})
		case "draw":
			drawOne(gs, seat, "Cryptic Command")
			chosen = append(chosen, "draw")
		}
	}

	emit(gs, slug, "Cryptic Command", map[string]interface{}{
		"seat":  seat,
		"modes": chosen,
	})
}

// pickCrypticCommandBounceTarget — Cryptic bounces ANY permanent, not
// just creatures (differs from Mystic Confluence). Picks highest-value
// opponent permanent — prioritize commander then creature by power
// then any nonland permanent.
func pickCrypticCommandBounceTarget(gs *gameengine.GameState, seat int) *gameengine.Permanent {
	if gs == nil {
		return nil
	}
	var bestCreature *gameengine.Permanent
	var bestOther *gameengine.Permanent
	for i, s := range gs.Seats {
		if s == nil || s.Lost || i == seat {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.IsLand() {
				continue
			}
			if p.IsCreature() {
				if bestCreature == nil || p.Power() > bestCreature.Power() {
					bestCreature = p
				}
			} else if bestOther == nil {
				bestOther = p
			}
		}
	}
	if bestCreature != nil {
		return bestCreature
	}
	return bestOther
}

func countUntappedOppCreatures(gs *gameengine.GameState, seat int) int {
	n := 0
	for i, s := range gs.Seats {
		if s == nil || s.Lost || i == seat {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || !p.IsCreature() || p.Tapped {
				continue
			}
			n++
		}
	}
	return n
}

func tapAllOppCreatures(gs *gameengine.GameState, seat int) int {
	tapped := 0
	for i, s := range gs.Seats {
		if s == nil || s.Lost || i == seat {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || !p.IsCreature() || p.Tapped {
				continue
			}
			p.Tapped = true
			tapped++
		}
	}
	return tapped
}

// pickTop2Modes returns the 2 highest-scoring modes (distinct). Ties
// broken by stable mode order: counter > bounce > tap > draw.
func pickTop2Modes(scores map[string]int) []string {
	order := []string{"counter", "bounce", "tap", "draw"}
	// Selection sort descending by score with stable tie-break order.
	picks := []string{}
	used := map[string]bool{}
	for k := 0; k < 2; k++ {
		bestScore := -1
		bestMode := ""
		for _, m := range order {
			if used[m] {
				continue
			}
			s := scores[m]
			if s > bestScore {
				bestScore = s
				bestMode = m
			}
		}
		if bestMode == "" {
			break
		}
		picks = append(picks, bestMode)
		used[bestMode] = true
	}
	return picks
}
