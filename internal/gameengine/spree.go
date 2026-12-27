package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/mana"
)

// spree.go — Spree (CR 702.172): "Choose one or more additional costs."
// Each "+ {cost} — effect" mode is chosen as the spell is cast, its cost
// is added to the total cost, and the spell does only what the chosen
// modes say. The export keeps each mode as a Static spree_mode
// Modification [cost, effect text, ...]; nothing chose or paid them, so a
// spree spell was cast for its base cost alone and resolved doing nothing
// (tape r9 g801 / r10 g906: Requisition Raid cast for {W}).
//
// Cast: the modes whose effect has something to do (a harmful "target
// <permanent>" mode needs a legal target an opponent controls, a
// beneficial one is always worth it) are chosen in printed order while the
// pool covers base cost + chosen mode costs; no affordable useful mode
// means the spell can't be cast (CR 702.172a: at least one mode). Mode
// costs are paid as their mana value from the pool (colored pips aren't
// checked separately). The chosen indices ride on the stack item.
// Resolve: each chosen mode's text goes through the residual resolver,
// in printed order.

// SpreeMode is one "+ {cost} — effect" mode.
type SpreeMode struct {
	Cost   int
	Effect string
}

// SpreeModes returns card's spree modes, in printed order.
func SpreeModes(card *Card) []SpreeMode {
	if card == nil || card.AST == nil {
		return nil
	}
	var out []SpreeMode
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "spree_mode" || len(st.Modification.Args) < 2 {
			continue
		}
		costText, _ := st.Modification.Args[0].(string)
		effect, _ := st.Modification.Args[1].(string)
		cost := 0
		if c, err := mana.Parse(strings.ToUpper(costText)); err == nil {
			cost = c.CMC()
		}
		out = append(out, SpreeMode{Cost: cost, Effect: strings.TrimSpace(effect)})
	}
	return out
}

var reSpreeHarmful = regexp.MustCompile(`^(destroy|exile|return|tap|counter|.*deals? \d+ damage|.* gets -)`)

// spreeModeUseful reports whether mode has something to do for seatIdx.
func spreeModeUseful(gs *GameState, seatIdx int, card *Card, m SpreeMode) bool {
	text := strings.ToLower(m.Effect)
	f, targeted := placeholderTargetFilter(text)
	if !targeted {
		return true
	}
	switch f.Base {
	case "player", "opponent":
		return true
	}
	if reSpreeHarmful.MatchString(text) && !f.YouControl {
		f.OpponentControls = true
	}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	return len(PickTarget(gs, src, f)) > 0
}

// reSpreeRemoval: a single-target removal mode, whose target is chosen
// as the spell is cast (CR 601.2c) and used on resolution.
var reSpreeRemoval = regexp.MustCompile(`^(destroy|exile|return) target [a-z ]+?(?: to its owner's hand)?\.?$`)

// reSpreeTeamCounters: "put a +1/+1 counter on each creature target player
// controls" (Requisition Raid) — the caster targets themself.
var reSpreeTeamCounters = regexp.MustCompile(`^put a \+1/\+1 counter on each creature target player controls\.?$`)

// spreeModeHandled: the modes resolveSpreeSpell executes itself; any
// other mode goes to the residual resolver, which may not know it.
func spreeModeHandled(m SpreeMode) bool {
	t := strings.ToLower(m.Effect)
	return reSpreeRemoval.MatchString(t) || reSpreeTeamCounters.MatchString(t)
}

// chooseSpreeModes picks the modes for a cast with avail mana beyond the
// base cost: the useful modes this file executes, in printed order; only
// if none fits, the first useful other mode (the spell needs one).
// Returns the chosen indices, their total cost, and the announced
// permanent for each chosen removal mode.
func chooseSpreeModes(gs *GameState, seatIdx int, card *Card, modes []SpreeMode, avail int) ([]int, int, map[int]*Permanent) {
	chosen, total, targets := chooseSpreeModesPass(gs, seatIdx, card, modes, avail, true)
	if len(chosen) == 0 {
		chosen, total, targets = chooseSpreeModesPass(gs, seatIdx, card, modes, avail, false)
		if len(chosen) > 1 {
			chosen, total = chosen[:1], modes[chosen[0]].Cost
		}
	}
	return chosen, total, targets
}

func chooseSpreeModesPass(gs *GameState, seatIdx int, card *Card, modes []SpreeMode, avail int, handledOnly bool) ([]int, int, map[int]*Permanent) {
	var chosen []int
	total := 0
	targets := map[int]*Permanent{}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	for i, m := range modes {
		if handledOnly != spreeModeHandled(m) {
			continue
		}
		if total+m.Cost > avail || !spreeModeUseful(gs, seatIdx, card, m) {
			continue
		}
		if reSpreeTeamCounters.MatchString(strings.ToLower(m.Effect)) && countCreatures(gs, seatIdx) == 0 {
			continue
		}
		text := strings.ToLower(m.Effect)
		if reSpreeRemoval.MatchString(text) {
			f, ok := placeholderTargetFilter(text)
			if !ok {
				continue
			}
			if !f.YouControl {
				f.OpponentControls = true
			}
			var pick *Permanent
			for _, t := range PickTargetHarmful(gs, src, f) {
				if t.Kind == TargetKindPermanent && t.Permanent != nil {
					pick = t.Permanent
					break
				}
			}
			if pick == nil {
				continue
			}
			targets[i] = pick
		}
		chosen = append(chosen, i)
		total += m.Cost
	}
	return chosen, total, targets
}

// resolveSpreeSpell resolves the chosen modes of a spree spell. Returns
// false when item isn't a spree spell with recorded modes.
func resolveSpreeSpell(gs *GameState, item *StackItem) bool {
	if gs == nil || item == nil || item.Card == nil || item.CostMeta == nil {
		return false
	}
	chosen, ok := item.CostMeta["spree_modes"].([]int)
	if !ok {
		return false
	}
	modes := SpreeModes(item.Card)
	targets, _ := item.CostMeta["spree_targets"].(map[int]*Permanent)
	src := &Permanent{
		Card:       item.Card,
		Controller: item.Controller,
		Owner:      item.Card.Owner,
		Flags:      map[string]int{},
	}
	for _, i := range chosen {
		if i < 0 || i >= len(modes) {
			continue
		}
		var done bool
		text := strings.ToLower(modes[i].Effect)
		if p, ok := targets[i]; ok {
			// The removal mode's announced target, if still legal.
			f, _ := placeholderTargetFilter(text)
			if p != nil && permanentOnBattlefield(gs, p) && matchesPermanentIn(gs, f, p) {
				switch {
				case strings.HasPrefix(text, "destroy"):
					done = DestroyPermanent(gs, p, src)
				case strings.HasPrefix(text, "exile"):
					done = ExilePermanent(gs, p, src)
				default:
					done = BouncePermanent(gs, p, src, "hand")
				}
			}
		} else if reSpreeTeamCounters.MatchString(text) {
			for _, c := range append([]*Permanent(nil), gs.Seats[item.Controller].Battlefield...) {
				if c != nil && c.IsCreature() && !c.PhasedOut {
					PutCountersTriggered(gs, c, "+1/+1", 1, src)
					done = true
				}
			}
		} else {
			done = resolveResidualByText(gs, src, modes[i].Effect)
		}
		gs.LogEvent(Event{
			Kind: "spree_mode_resolved", Seat: item.Controller, Source: item.Card.DisplayName(),
			Details: map[string]interface{}{"mode": i, "effect": modes[i].Effect, "handled": done, "rule": "702.172"},
		})
		if gs.CheckEnd() {
			break
		}
	}
	return true
}
