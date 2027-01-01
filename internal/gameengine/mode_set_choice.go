package gameengine

import (
	"sort"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mode_set_choice.go — modal spells and abilities whose controller picks
// HOW MANY modes, not just which: "choose one or more —", "choose one or
// both —", escalate (CR 702.120a: an additional cost for each mode chosen
// beyond the first) and entwine (CR 702.42a: all modes instead of the
// number specified, for an additional cost). The modes are chosen as the
// spell is cast (CR 700.2a) or as the triggered ability is put on the
// stack (CR 700.2b); a mode without legal targets can't be chosen; the
// chosen modes are followed in the order written (CR 608.2c).
//
// Before this every such Choice ran exactly ONE mode: the Choice's pick
// ("1+") read as 1 and no player decision asked for more, so Casualties
// of War destroyed one permanent and Collective Defiance was a one-mode
// sorcery.
//
// ModeSetChooser is the one player decision for it. It is an optional
// interface beside Hat so player implementations opt in; a Hat without it
// keeps the old behaviour (the minimum number of modes, picked one at a
// time through ChooseMode).

// ModeSetRequest describes one "choose how many modes" decision.
type ModeSetRequest struct {
	// Card is the spell or the source of the ability (may be nil).
	Card *Card
	// Modes are all the printed modes, in printed order.
	Modes []gameast.Effect
	// Legal holds the indices (printed order) of the modes that can be
	// chosen now.
	Legal []int
	// Min and Max bound the number of modes. Min is 0 for "choose up to
	// N" (an empty choice is then valid).
	Min, Max int
	// ExtraCost names what choosing more costs: "escalate", "entwine" or
	// "" when the extra modes are free.
	ExtraCost string
	// ExtraCostHeavy marks an extra-mode cost that gives up permanents
	// (entwine "sacrifice two lands"), which a player should weigh harder
	// than mana.
	ExtraCostHeavy bool
	// Allowed reports whether n modes may be chosen and paid for (escalate
	// per extra mode, entwine only for all of them). nil means any n in
	// [Min, Max] is fine.
	Allowed func(n int) bool
}

// CanChoose reports whether choosing n modes is within bounds and payable.
func (r ModeSetRequest) CanChoose(n int) bool {
	if n < r.Min || n > r.Max {
		return false
	}
	return r.Allowed == nil || r.Allowed(n)
}

// ModeSetChooser is the optional player decision for a ModeSetRequest. It
// returns mode indices from req.Legal; the engine keeps them only if their
// count passes req.CanChoose.
type ModeSetChooser interface {
	ChooseModeSet(gs *GameState, seatIdx int, req ModeSetRequest) []int
}

// ModeWorthChoosing reports whether mode eff has something useful to do
// for seatIdx now: its required targets exist, and a harmful targeted
// mode (destroy, exile, damage, bounce, tap, a -N/-N) has a target that is not
// seatIdx's own permanent. Shared by the simple player policies so an
// extra mode is never bought only to hit the caster's own board.
func ModeWorthChoosing(gs *GameState, seatIdx int, card *Card, eff gameast.Effect) bool {
	if eff == nil {
		return false
	}
	if counterBodyNeedsSpell(eff) && !stackHasCounterableSpell(gs) {
		return false
	}
	if !effectTargetsExist(gs, seatIdx, card, eff) {
		return false
	}
	f, harmful := harmfulModeFilter(eff)
	if !harmful || gs == nil || isPlayerFilter(f) || isAnyTargetShape(f) {
		return true
	}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	for _, t := range legalSinglePermanentTargets(gs, f, seatIdx, src) {
		if t.Permanent != nil && t.Permanent.Controller != seatIdx {
			return true
		}
	}
	return false
}

// harmfulModeFilter returns the single-target filter of a harmful mode.
func harmfulModeFilter(eff gameast.Effect) (gameast.Filter, bool) {
	var f gameast.Filter
	if seq, ok := eff.(*gameast.Sequence); ok && len(seq.Items) > 0 {
		eff = seq.Items[0] // a mode's leading effect names its target
	}
	switch e := eff.(type) {
	case *gameast.Destroy:
		f = e.Target
	case *gameast.Exile:
		f = e.Target
	case *gameast.Damage:
		f = e.Target
	case *gameast.Bounce:
		f = e.Target
	case *gameast.TapEffect:
		f = e.Target
	case *gameast.Buff:
		if e.Power >= 0 && e.Toughness >= 0 {
			return f, false
		}
		f = e.Target
	default:
		return f, false
	}
	if !f.Targeted || filterHasExtra(f, "from_graveyard") {
		return f, false
	}
	switch f.Quantifier {
	case "", "one":
		return f, true
	}
	return f, false
}

// DefaultModeSet is the simple shared policy: the worthwhile legal modes
// (the ones the engine models as a typed effect first, then unparsed text
// modes, each in printed order), as many as req allows, topped up to
// req.Min with the other legal modes.
func DefaultModeSet(gs *GameState, seatIdx int, req ModeSetRequest) []int {
	var typed, text, rest []int
	for _, i := range req.Legal {
		switch {
		case i < 0 || i >= len(req.Modes) || !ModeWorthChoosing(gs, seatIdx, req.Card, req.Modes[i]):
			rest = append(rest, i)
		case isTextMode(req.Modes[i]):
			text = append(text, i)
		default:
			typed = append(typed, i)
		}
	}
	prefs := append(append(typed, text...), rest...)
	return LargestAllowedModeSet(req, prefs, len(typed)+len(text))
}

// isTextMode: a mode the exporter left as raw text (resolved through the
// residual text dispatcher, which may do nothing with it).
func isTextMode(eff gameast.Effect) bool {
	_, ok := eff.(*gameast.ModificationEffect)
	return ok
}

// LargestAllowedModeSet takes modes from prefs (most wanted first) and
// returns the largest prefix, no shorter than req.Min and no longer than
// want (when at least req.Min), whose size req allows: an empty, non-nil
// slice when that size is 0. Returns nil when no size is allowed.
func LargestAllowedModeSet(req ModeSetRequest, prefs []int, want int) []int {
	if want < req.Min {
		want = req.Min
	}
	if want > len(prefs) {
		want = len(prefs)
	}
	for n := want; n >= req.Min; n-- {
		if req.CanChoose(n) {
			out := append([]int{}, prefs[:n]...)
			sort.Ints(out)
			return out
		}
	}
	return nil
}

// chooseModeSet asks seatIdx's player for req and returns a valid choice
// in printed order: distinct legal indices whose count req allows. A
// player without ModeSetChooser, or an invalid answer, falls back to the
// minimum through ChooseMode (the pre-mode-set behaviour), then to the
// first legal modes.
func chooseModeSet(gs *GameState, seatIdx int, req ModeSetRequest) []int {
	if req.Max > len(req.Legal) {
		req.Max = len(req.Legal)
	}
	if req.Min < 0 {
		req.Min = 0
	}
	if len(req.Legal) == 0 || req.Min > req.Max {
		if len(req.Legal) > 0 && req.Min > len(req.Legal) {
			// Fewer legal modes than the minimum: every legal one.
			return append([]int(nil), req.Legal...)
		}
		return nil
	}
	var h Hat
	if gs != nil && seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil {
		h = gs.Seats[seatIdx].Hat
	}
	if msc, ok := h.(ModeSetChooser); ok && h != nil {
		if got := validModeSet(req, msc.ChooseModeSet(gs, seatIdx, req)); got != nil {
			return got
		}
	}
	// Without the decision: the minimum, and one mode for "up to N" (the
	// pre-mode-set greedy behaviour took the first applicable mode).
	target := req.Min
	if target == 0 {
		target = 1
	}
	var chosen []int
	if h != nil {
		remaining := make([]gameast.Effect, 0, len(req.Legal))
		remainingIdx := append([]int(nil), req.Legal...)
		for _, i := range req.Legal {
			remaining = append(remaining, req.Modes[i])
		}
		for len(chosen) < target && len(remaining) > 0 {
			local := h.ChooseMode(gs, seatIdx, remaining)
			if local < 0 || local >= len(remaining) {
				break
			}
			chosen = append(chosen, remainingIdx[local])
			remaining = append(remaining[:local], remaining[local+1:]...)
			remainingIdx = append(remainingIdx[:local], remainingIdx[local+1:]...)
		}
	}
	if got := validModeSet(req, chosen); got != nil && len(got) == target {
		return got
	}
	return LargestAllowedModeSet(req, req.Legal, target)
}

// validModeSet returns picks sorted (non-nil, possibly empty) when every
// pick is legal and distinct and req allows their count; otherwise nil.
func validModeSet(req ModeSetRequest, picks []int) []int {
	legal := map[int]bool{}
	for _, i := range req.Legal {
		legal[i] = true
	}
	seen := map[int]bool{}
	out := []int{}
	for _, i := range picks {
		if !legal[i] || seen[i] {
			return nil
		}
		seen[i] = true
		out = append(out, i)
	}
	if !req.CanChoose(len(out)) {
		return nil
	}
	sort.Ints(out)
	return out
}

// choiceMinPick is the "choose N or more" minimum of an or_more Choice:
// the N of its pick ("1+", "2+"), at least 1.
func choiceMinPick(gs *GameState, src *Permanent, e *gameast.Choice) int {
	if s, ok := e.Pick.StrVal(); ok {
		if n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(s), "+")); err == nil && n > 0 {
			return n
		}
	}
	if n, _ := evalNumber(gs, src, &e.Pick); n > 0 {
		return n
	}
	return 1
}

// resolveOrMoreChoice resolves an or_more Choice that carries no cast-time
// choice (a triggered ability: Black Market Connections, Sentinel of Lost
// Lore): its controller picks the modes (CR 700.2b) and they run in
// printed order (CR 608.2c).
func resolveOrMoreChoice(gs *GameState, src *Permanent, e *gameast.Choice) {
	seatIdx := controllerSeat(src)
	var card *Card
	if src != nil {
		card = src.Card
	}
	req := ModeSetRequest{
		Card:  card,
		Modes: e.Options,
		Legal: legalChoiceOptions(gs, seatIdx, card, e),
		Min:   choiceMinPick(gs, src, e),
		Max:   len(e.Options),
	}
	chosen := chooseModeSet(gs, seatIdx, req)
	gs.LogEvent(Event{
		Kind:    "modal_modes_chosen",
		Seat:    seatIdx,
		Source:  sourceName(src),
		Details: map[string]interface{}{"modes": chosen, "rule": "700.2b"},
	})
	for _, i := range chosen {
		resolveModeOption(gs, src, e.Options[i])
	}
}

// resolveModeOption resolves one chosen mode. A mode the exporter kept only
// as text (UnknownEffect) runs through the text-mode executor the modal
// text path uses (modal_handler_r63.go), so moving a modal spell from a
// text body to a Choice doesn't drop the modes that executor handles.
//
// A mode the exporter labelled but left as text (untyped_effect,
// targeted_effect, put_effect, destroy_effect, ...) tries the same text
// executor first and falls back to its ModKind resolver when the executor
// does nothing.
func resolveModeOption(gs *GameState, src *Permanent, opt gameast.Effect) {
	if u, ok := opt.(*gameast.UnknownEffect); ok && u != nil && strings.TrimSpace(u.RawText) != "" {
		executeModeText(gs, src, u.RawText)
		return
	}
	if me, ok := opt.(*gameast.ModificationEffect); ok && me != nil && textModeKinds[me.ModKind] {
		if raw := strings.TrimSpace(modArgString(me.Args, 0)); raw != "" && executeModeText(gs, src, raw) {
			return
		}
	}
	ResolveEffect(gs, src, opt)
}

// textModeKinds are the exporter's labels for a clause it kept as text.
var textModeKinds = map[string]bool{
	"untyped_effect": true, "targeted_effect": true, "put_effect": true,
	"return_effect": true, "exile_effect": true, "destroy_effect": true,
	"choose_effect": true, "tap_untap_effect": true, "draw_discard_effect": true,
	"damage_effect": true, "until_duration_effect": true, "optional_effect": true,
	"remove_effect": true, "search_effect": true,
}

// preferWorthModes narrows legal to the modes ModeWorthChoosing accepts
// when at least pick of them are, so a fixed "choose one/two" spell isn't
// pointed at its caster's own board while a better mode exists.
func preferWorthModes(gs *GameState, seatIdx int, card *Card, opts []gameast.Effect, legal []int, pick int) []int {
	var worth []int
	for _, i := range legal {
		if i >= 0 && i < len(opts) && ModeWorthChoosing(gs, seatIdx, card, opts[i]) {
			worth = append(worth, i)
		}
	}
	if len(worth) >= pick && len(worth) > 0 {
		return worth
	}
	return legal
}
