package hat

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// mode_set.go — every player implementation's answer to the engine's
// "how many modes" decision (gameengine.ModeSetChooser): "choose one or
// more", "choose one or both", escalate. See
// internal/gameengine/mode_set_choice.go.

var (
	_ gameengine.ModeSetChooser = (*GreedyHat)(nil)
	_ gameengine.ModeSetChooser = (*OctoHat)(nil)
	_ gameengine.ModeSetChooser = (*MCTSHat)(nil)
	_ gameengine.ModeSetChooser = (*YggdrasilHat)(nil)
)

// ChooseModeSet — the shared simple policy: every mode with something
// useful to do, as many as can be paid for.
func (*GreedyHat) ChooseModeSet(gs *gameengine.GameState, seatIdx int, req gameengine.ModeSetRequest) []int {
	return gameengine.DefaultModeSet(gs, seatIdx, req)
}

// ChooseModeSet — every legal mode that can be paid for, to stress the
// multi-mode resolution paths.
func (*OctoHat) ChooseModeSet(gs *gameengine.GameState, seatIdx int, req gameengine.ModeSetRequest) []int {
	return gameengine.LargestAllowedModeSet(req, req.Legal, len(req.Legal))
}

// ChooseModeSet delegates to the inner hat.
func (h *MCTSHat) ChooseModeSet(gs *gameengine.GameState, seatIdx int, req gameengine.ModeSetRequest) []int {
	if msc, ok := h.Inner.(gameengine.ModeSetChooser); ok {
		return msc.ChooseModeSet(gs, seatIdx, req)
	}
	return gameengine.DefaultModeSet(gs, seatIdx, req)
}

// Mode-set thresholds on scoreModeEffect's 0..1 scale (0.05 is its "nothing
// to do" floor). A free extra mode is taken when it does something; one
// that costs escalate mana or a card has to be worth more.
const (
	modeSetFreeThreshold = 0.10
	modeSetPaidThreshold = 0.30
	// A cost that sacrifices permanents (Solar Tide's entwine) needs
	// every extra mode to be near the top of the scale.
	modeSetHeavyThreshold = 0.70
)

// ChooseModeSet scores each legal mode with the ChooseMode scorer, takes
// the best req.Min, then adds every other mode that is useful and scores
// above the threshold (higher when the extra mode costs something).
func (h *YggdrasilHat) ChooseModeSet(gs *gameengine.GameState, seatIdx int, req gameengine.ModeSetRequest) []int {
	if len(req.Legal) == 0 {
		return nil
	}
	pos := h.evalPosition(gs, seatIdx)
	type scored struct {
		idx   int
		score float64
		worth bool
	}
	all := make([]scored, 0, len(req.Legal))
	for _, i := range req.Legal {
		if i < 0 || i >= len(req.Modes) {
			continue
		}
		all = append(all, scored{
			idx:   i,
			score: h.scoreModeEffect(gs, seatIdx, req.Modes[i], pos),
			worth: gameengine.ModeWorthChoosing(gs, seatIdx, req.Card, req.Modes[i]),
		})
	}
	sort.SliceStable(all, func(a, b int) bool {
		if all[a].worth != all[b].worth {
			return all[a].worth
		}
		return all[a].score > all[b].score
	})
	threshold := modeSetFreeThreshold
	if req.ExtraCost != "" {
		threshold = modeSetPaidThreshold
	}
	if req.ExtraCostHeavy {
		threshold = modeSetHeavyThreshold
	}
	want := 0
	prefs := make([]int, len(all))
	for k, s := range all {
		prefs[k] = s.idx
		if k < req.Min || (s.worth && s.score >= threshold) {
			want = k + 1
		}
	}
	chosen := gameengine.LargestAllowedModeSet(req, prefs, want)
	scores := make([]float64, len(all))
	for k, s := range all {
		scores[k] = s.score
	}
	h.emitDecisionEvent(gs, seatIdx, "mode_set", map[string]interface{}{
		"chosen":     chosen,
		"ranked":     prefs,
		"scores":     scores,
		"extra_cost": req.ExtraCost,
		"position":   pos,
	})
	h.logf("MODESET seat=%d -> %v (ranked %v scores %v)", seatIdx, chosen, prefs, scores)
	return chosen
}
