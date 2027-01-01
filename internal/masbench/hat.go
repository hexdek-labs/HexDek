package masbench

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// scriptHat answers the engine's questions from the board's script: its
// targets, x and how first, then the words in choices. With nothing in the
// script that fits it passes, pays nothing optional, and otherwise takes
// the engine's own default (the GreedyHat it embeds, which declines target
// choices so the engine's policy picks).
type scriptHat struct {
	hat.GreedyHat
	r    *runner
	seat int
}

var (
	_ gameengine.Hat            = (*scriptHat)(nil)
	_ gameengine.ModeSetChooser = (*scriptHat)(nil)
	_ gameengine.AmountChooser  = (*scriptHat)(nil)
)

func (h *scriptHat) note(format string, args ...interface{}) {
	h.r.notef("seat %d: "+format, append([]interface{}{h.seat}, args...)...)
}

// The seat never acts on its own.
func (h *scriptHat) ChooseMulligan(*gameengine.GameState, int, []*gameengine.Card) bool { return false }
func (h *scriptHat) ChooseLandToPlay(*gameengine.GameState, int, []*gameengine.Card) *gameengine.Card {
	return nil
}
func (h *scriptHat) ChooseCastFromHand(*gameengine.GameState, int, []*gameengine.Card) *gameengine.Card {
	return nil
}
func (h *scriptHat) ChooseActivation(*gameengine.GameState, int, []gameengine.Activation) *gameengine.Activation {
	return nil
}
func (h *scriptHat) ShouldCastCommander(*gameengine.GameState, int, string, int) bool { return false }
func (h *scriptHat) ShouldConcede(*gameengine.GameState, int) bool                    { return false }

// -- combat ---------------------------------------------------------------

func (h *scriptHat) ChooseAttackers(gs *gameengine.GameState, seatIdx int, legal []*gameengine.Permanent) []*gameengine.Permanent {
	m := h.r.attack
	if m == nil || m.Seat != seatIdx {
		return nil
	}
	var out []*gameengine.Permanent
	h.r.attackDefender = map[*gameengine.Permanent]string{}
	used := map[*gameengine.Permanent]bool{}
	for _, a := range m.Attackers {
		p := h.r.permFor(a.ID)
		// "name:X" repeated in one attack names that many different
		// permanents called X (Kiki-Jiki's copies of Zealous Conscripts):
		// each entry takes the next legal one not yet declared.
		if name, ok := strings.CutPrefix(a.ID, "name:"); ok {
			p = nil
			for _, l := range legal {
				if l != nil && l.Card != nil && !used[l] && strings.EqualFold(l.Card.DisplayName(), name) {
					p = l
					break
				}
			}
		}
		if p == nil {
			h.note("attacker %q not found", a.ID)
			continue
		}
		ok := false
		for _, l := range legal {
			if l == p {
				ok = true
				break
			}
		}
		if !ok || used[p] {
			continue
		}
		used[p] = true
		h.r.attackDefender[p] = a.Defender
		out = append(out, p)
	}
	return out
}

func (h *scriptHat) ChooseAttackTarget(gs *gameengine.GameState, seatIdx int, attacker *gameengine.Permanent, legal []int) int {
	m := h.r.attack
	if d, ok := h.r.attackDefender[attacker]; ok && strings.HasPrefix(d, "seat:") {
		n, _ := strconv.Atoi(strings.TrimPrefix(d, "seat:"))
		for _, l := range legal {
			if l == n {
				return n
			}
		}
	}
	if m != nil {
		for _, a := range m.Attackers {
			if h.r.permFor(a.ID) != attacker {
				continue
			}
			if strings.HasPrefix(a.Defender, "seat:") {
				n, _ := strconv.Atoi(strings.TrimPrefix(a.Defender, "seat:"))
				for _, l := range legal {
					if l == n {
						return n
					}
				}
				h.note("defender %s not legal for %s (legal %v)", a.Defender, attacker.Card.DisplayName(), legal)
			} else if pw := h.r.permFor(a.Defender); pw != nil {
				// A planeswalker: the attack goes to its controller, and
				// ChooseAttackPermanent names the planeswalker.
				for _, l := range legal {
					if l == pw.Controller {
						return l
					}
				}
				h.note("defender %s not legal for %s (legal %v)", a.Defender, attacker.Card.DisplayName(), legal)
			} else {
				h.r.gap("attack at %s (not found)", a.Defender)
			}
		}
	}
	if len(legal) > 0 {
		return legal[0]
	}
	return -1
}

// ChooseAttackPermanent names the planeswalker a scripted attacker
// attacks (gameengine.AttackPermanentChooser).
func (h *scriptHat) ChooseAttackPermanent(gs *gameengine.GameState, seatIdx int, attacker *gameengine.Permanent, defenderSeat int) *gameengine.Permanent {
	m := h.r.attack
	if m == nil {
		return nil
	}
	for _, a := range m.Attackers {
		if h.r.permFor(a.ID) != attacker || strings.HasPrefix(a.Defender, "seat:") {
			continue
		}
		if pw := h.r.permFor(a.Defender); pw != nil && pw.Controller == defenderSeat {
			return pw
		}
	}
	return nil
}

func (h *scriptHat) AssignBlockers(gs *gameengine.GameState, seatIdx int, attackers []*gameengine.Permanent) map[*gameengine.Permanent][]*gameengine.Permanent {
	out := map[*gameengine.Permanent][]*gameengine.Permanent{}
	for _, m := range h.r.blocks {
		if m.Seat != seatIdx {
			continue
		}
		for _, bl := range m.Blocks {
			b, a := h.r.permFor(bl.Blocker), h.r.permFor(bl.Attacker)
			if b == nil || a == nil {
				h.note("block %s->%s: id not found", bl.Blocker, bl.Attacker)
				continue
			}
			attacking := false
			for _, x := range attackers {
				if x == a {
					attacking = true
				}
			}
			if !attacking {
				continue
			}
			out[a] = append(out[a], b)
		}
	}
	return out
}

// -- responses ------------------------------------------------------------

func (h *scriptHat) ChooseResponse(gs *gameengine.GameState, seatIdx int, top *gameengine.StackItem) *gameengine.StackItem {
	if top == nil {
		return nil
	}
	name := stackItemName(top)
	for _, pr := range h.r.responses {
		if pr.done || pr.move.Seat != seatIdx || !strings.EqualFold(pr.move.InResponseTo, name) {
			continue
		}
		pr.done = true
		h.r.execMove(pr.move)
		return nil
	}
	return nil
}

func stackItemName(it *gameengine.StackItem) string {
	if it.Card != nil {
		return it.Card.DisplayName()
	}
	if it.Source != nil && it.Source.Card != nil {
		return it.Source.Card.DisplayName()
	}
	return ""
}

// -- targets and choices ----------------------------------------------------

func (h *scriptHat) ChooseTarget(gs *gameengine.GameState, seatIdx int, filter gameast.Filter, legal []gameengine.Target) gameengine.Target {
	r := h.r
	if m := r.cur; m != nil && m.Seat == seatIdx && r.curTarget < len(m.Targets) {
		spec := m.Targets[r.curTarget]
		for _, t := range legal {
			if r.targetMatches(t, spec) {
				r.curTarget++
				return t
			}
		}
		h.note("scripted target %q is not among %d legal targets for %s", spec, len(legal), filter.Base)
	}
	// Words: a card or seat the choices name.
	words := r.choiceWords(seatIdx)
	for _, t := range legal {
		if targetNamed(t, words) {
			return t
		}
	}
	return gameengine.Target{Kind: gameengine.TargetKindNone}
}

var seatRE = regexp.MustCompile(`seat (\d)`)

// targetNamed reports whether one of the choice phrases names t.
func targetNamed(t gameengine.Target, words []string) bool {
	for _, w := range words {
		lw := strings.ToLower(w)
		switch t.Kind {
		case gameengine.TargetKindSeat:
			for _, m := range seatRE.FindAllStringSubmatch(lw, -1) {
				if strings.Contains(lw, "at seat "+m[1]) || strings.Contains(lw, "to seat "+m[1]) ||
					strings.Contains(lw, "targets seat "+m[1]) || strings.Contains(lw, "target seat "+m[1]) {
					if n, _ := strconv.Atoi(m[1]); n == t.Seat {
						return true
					}
				}
			}
		case gameengine.TargetKindPermanent:
			if t.Permanent != nil && t.Permanent.Card != nil && nameIn(t.Permanent.Card.DisplayName(), lw) {
				return true
			}
		case gameengine.TargetKindCard:
			if t.Card != nil && nameIn(t.Card.DisplayName(), lw) {
				return true
			}
		case gameengine.TargetKindStackItem:
			if t.Stack != nil && nameIn(stackItemName(t.Stack), lw) {
				return true
			}
		}
	}
	return false
}

func nameIn(name, phrase string) bool {
	n := strings.ToLower(name)
	if n == "" {
		return false
	}
	if strings.Contains(phrase, n) {
		return true
	}
	if i := strings.Index(n, " // "); i > 0 && strings.Contains(phrase, n[:i]) {
		return true
	}
	// A legendary card is often called by the part before its comma
	// ("untap Kiki-Jiki" for Kiki-Jiki, Mirror Breaker).
	if i := strings.Index(n, ", "); i >= 4 && strings.Contains(phrase, n[:i]) {
		return true
	}
	return false
}

// cardsNamed returns the cards whose names the phrases mention, in order of
// the cards, at most n (n<0: all).
func cardsNamed(cards []*gameengine.Card, words []string, n int) []*gameengine.Card {
	var out []*gameengine.Card
	used := map[*gameengine.Card]bool{}
	for _, w := range words {
		lw := strings.ToLower(w)
		for _, c := range cards {
			if c == nil || used[c] || !nameIn(c.DisplayName(), lw) {
				continue
			}
			// "the three Craw Wurms": count words take several.
			out = append(out, c)
			used[c] = true
			if n >= 0 && len(out) >= n {
				return out
			}
		}
	}
	return out
}

// answer finds a yes/no answer for a question whose phrase contains key.
// ok is false when no choice speaks to it.
func (h *scriptHat) answer(keys ...string) (yes, ok bool) {
	for _, w := range h.r.choiceWords(h.seat) {
		lw := strings.ToLower(w)
		for _, k := range keys {
			if !strings.Contains(lw, k) {
				continue
			}
			if strings.HasSuffix(lw, ": yes") {
				return true, true
			}
			if strings.HasSuffix(lw, ": no") {
				return false, true
			}
		}
	}
	return false, false
}

func (h *scriptHat) ChooseMode(gs *gameengine.GameState, seatIdx int, modes []gameast.Effect) int {
	if len(modes) == 0 {
		return -1
	}
	return 0
}

// ChooseModeSet ("choose one or more", escalate): the modes the script
// names ("modes: 1, 3", printed order counted from 1); otherwise the
// fewest allowed (one for "choose up to N"), first legal first, so nothing
// optional is bought.
func (h *scriptHat) ChooseModeSet(gs *gameengine.GameState, seatIdx int, req gameengine.ModeSetRequest) []int {
	for _, w := range h.r.choiceWords(seatIdx) {
		lw := strings.ToLower(strings.TrimSpace(w))
		if !strings.HasPrefix(lw, "modes:") && !strings.HasPrefix(lw, "mode:") {
			continue
		}
		var picks []int
		for _, f := range strings.FieldsFunc(lw[strings.Index(lw, ":")+1:], func(r rune) bool { return r == ',' || r == ' ' }) {
			if n, err := strconv.Atoi(f); err == nil && n >= 1 {
				picks = append(picks, n-1)
			}
		}
		if len(picks) > 0 {
			return picks
		}
	}
	// "Choose up to N": one mode, as the engine did before the decision.
	want := req.Min
	if want == 0 {
		want = 1
	}
	return gameengine.LargestAllowedModeSet(req, req.Legal, want)
}

// ChooseAmount ("pay any amount of life", "sacrifice any number of"): the
// number the script names ("amount: 3"), otherwise the minimum, so nothing
// optional is paid.
func (h *scriptHat) ChooseAmount(gs *gameengine.GameState, seatIdx int, req gameengine.AmountRequest) int {
	for _, w := range h.r.choiceWords(seatIdx) {
		lw := strings.ToLower(strings.TrimSpace(w))
		if rest, ok := strings.CutPrefix(lw, "amount:"); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil {
				return n
			}
		}
	}
	return req.Min
}

func (h *scriptHat) ShouldRedirectCommanderZone(gs *gameengine.GameState, seatIdx int, commander *gameengine.Card, to string) bool {
	if yes, ok := h.answer("command zone"); ok {
		return yes
	}
	return true
}

func (h *scriptHat) ChooseDiscard(gs *gameengine.GameState, seatIdx int, hand []*gameengine.Card, n int) []*gameengine.Card {
	picked := cardsNamed(hand, h.r.choiceWords(seatIdx), n)
	if len(picked) >= n || len(picked) == len(hand) {
		return picked
	}
	rest := h.GreedyHat.ChooseDiscard(gs, seatIdx, without(hand, picked), n-len(picked))
	return append(picked, rest...)
}

func without(cards, drop []*gameengine.Card) []*gameengine.Card {
	var out []*gameengine.Card
	for _, c := range cards {
		keep := true
		for _, d := range drop {
			if c == d {
				keep = false
			}
		}
		if keep {
			out = append(out, c)
		}
	}
	return out
}

func (h *scriptHat) ChooseX(gs *gameengine.GameState, seatIdx int, card *gameengine.Card, available int) int {
	if m := h.r.cur; m != nil && m.Seat == seatIdx && m.X != nil {
		return *m.X
	}
	return 0
}

// ChooseLifeX: the scripted x for "as an additional cost, pay X life"
// (gameengine.LifeXChooser).
func (h *scriptHat) ChooseLifeX(gs *gameengine.GameState, seatIdx int, card *gameengine.Card, maxLife int) int {
	if m := h.r.cur; m != nil && m.Seat == seatIdx && m.X != nil {
		return *m.X
	}
	return 0
}

// ChooseColor: a scripted "white"/"blue"/... choice for "the color of your
// choice" (gameengine.ColorChooser).
func (h *scriptHat) ChooseColor(gs *gameengine.GameState, seatIdx int, source *gameengine.Card, reason string) string {
	m := h.r.cur
	if m == nil || m.Seat != seatIdx {
		return ""
	}
	letters := map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}
	for _, c := range m.Choices {
		for w, l := range letters {
			if strings.Contains(strings.ToLower(c), w) {
				return l
			}
		}
	}
	return ""
}

var kickTimesRE = regexp.MustCompile(`kicked (once|twice|three times|(\d+) times)`)

func (h *scriptHat) ChooseKickCount(gs *gameengine.GameState, seatIdx int, card *gameengine.Card, kickerCost, maxKicks int) int {
	m := h.r.cur
	if m == nil || m.Seat != seatIdx || !strings.Contains(strings.ToLower(m.How), "kicked") {
		return 0
	}
	n := 1
	if sm := kickTimesRE.FindStringSubmatch(strings.ToLower(m.How)); sm != nil {
		switch sm[1] {
		case "once":
			n = 1
		case "twice":
			n = 2
		case "three times":
			n = 3
		default:
			n, _ = strconv.Atoi(sm[2])
		}
	}
	if n > maxKicks {
		n = maxKicks
	}
	return n
}

func (h *scriptHat) ChooseOptionalCost(gs *gameengine.GameState, seatIdx int, card *gameengine.Card, kind string, cost, max int) int {
	if max <= 0 {
		return 0
	}
	if m := h.r.cur; m != nil && m.Seat == seatIdx && card != nil && strings.EqualFold(card.DisplayName(), m.Card) {
		if strings.Contains(strings.ToLower(m.How), strings.ToLower(kind)) {
			return max
		}
	}
	return 0
}

func (h *scriptHat) ChooseScry(gs *gameengine.GameState, seatIdx int, cards []*gameengine.Card) (top, bottom []*gameengine.Card) {
	for _, c := range cards {
		if h.r.phraseFor(seatIdx, c.DisplayName(), "bottom") {
			bottom = append(bottom, c)
		} else {
			top = append(top, c)
		}
	}
	return top, bottom
}

func (h *scriptHat) ChooseSurveil(gs *gameengine.GameState, seatIdx int, cards []*gameengine.Card) (graveyard, top []*gameengine.Card) {
	for _, c := range cards {
		if h.r.phraseFor(seatIdx, c.DisplayName(), "graveyard") {
			graveyard = append(graveyard, c)
		} else {
			top = append(top, c)
		}
	}
	return graveyard, top
}

func (h *scriptHat) ChoosePutBack(gs *gameengine.GameState, seatIdx int, hand []*gameengine.Card, count int) []*gameengine.Card {
	picked := cardsNamed(hand, h.r.choiceWords(seatIdx), count)
	if len(picked) >= count {
		return picked
	}
	return append(picked, h.GreedyHat.ChoosePutBack(gs, seatIdx, without(hand, picked), count-len(picked))...)
}

func (h *scriptHat) ChooseBottomCards(gs *gameengine.GameState, seatIdx int, hand []*gameengine.Card, count int) []*gameengine.Card {
	picked := cardsNamed(hand, h.r.choiceWords(seatIdx), count)
	if len(picked) >= count {
		return picked
	}
	return append(picked, h.GreedyHat.ChooseBottomCards(gs, seatIdx, without(hand, picked), count-len(picked))...)
}

// Optional interfaces.

func (h *scriptHat) ChooseTutorTargets(gs *gameengine.GameState, seatIdx int, candidates []*gameengine.Card, count int, query gameast.Filter, destination string) []*gameengine.Card {
	words := h.r.choiceWords(seatIdx)
	for _, w := range words {
		if strings.HasPrefix(strings.ToLower(w), "find a ") && strings.HasSuffix(strings.ToLower(w), ": no") {
			return nil
		}
		if strings.Contains(strings.ToLower(w), "never take") {
			return nil
		}
	}
	picked := cardsNamed(candidates, words, count)
	if len(picked) > 0 {
		return picked
	}
	if count > len(candidates) {
		count = len(candidates)
	}
	if count < 0 {
		count = 0
	}
	return candidates[:count]
}

func (h *scriptHat) ChooseSacrifice(gs *gameengine.GameState, seatIdx int, source *gameengine.Permanent, reason string, candidates []*gameengine.Permanent) *gameengine.Permanent {
	for _, w := range h.r.choiceWords(seatIdx) {
		lw := strings.ToLower(w)
		if strings.Contains(lw, "sacrifice") {
			// "seat 2 sacrifices: Ornithopter" speaks for seat 2 only.
			if sm := seatRE.FindStringSubmatch(lw); sm != nil && strings.Contains(lw, "sacrifices") {
				if n, _ := strconv.Atoi(sm[1]); n != seatIdx {
					continue
				}
			}
			for _, c := range candidates {
				if c != nil && c.Card != nil && nameIn(c.Card.DisplayName(), lw) {
					return c
				}
			}
		}
	}
	// A bare choice that is exactly a candidate's name ("Gravecrawler" on
	// a Phyrexian Altar activation).
	for _, w := range h.r.choiceWords(seatIdx) {
		for _, c := range candidates {
			if c != nil && c.Card != nil && strings.EqualFold(strings.TrimSpace(w), c.Card.DisplayName()) {
				return c
			}
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return nil
}

func (h *scriptHat) ShouldPayWard(gs *gameengine.GameState, seatIdx int, item *gameengine.StackItem, target *gameengine.Permanent, wardCost int) bool {
	yes, _ := h.answer("ward")
	return yes
}

// ChooseUnlessPay answers "pay for <card>: yes/no" (or "pay two mana" /
// "pay {2}") from the script; with no word for it the seat takes the
// engine's default (gameengine.UnlessPayer).
func (h *scriptHat) ChooseUnlessPay(gs *gameengine.GameState, seatIdx int, offer gameengine.UnlessPayOffer) bool {
	keys := []string{fmt.Sprintf("pay {%d}", offer.Amount)}
	if offer.Life > 0 {
		keys = append(keys, fmt.Sprintf("pay %d life", offer.Life))
	}
	if offer.ManaCost != "" {
		keys = append(keys, "pay "+strings.ToLower(offer.ManaCost))
	}
	if offer.Source != "" {
		keys = append(keys, "pay for "+strings.ToLower(offer.Source))
	}
	if w, ok := unlessAmountWords[offer.Amount]; ok {
		keys = append(keys, "pay "+w+" mana")
	}
	if yes, ok := h.answer(keys...); ok {
		h.note("unless pay %d for %s: %v (scripted)", offer.Amount, offer.Source, yes)
		return yes
	}
	return gameengine.DefaultUnlessPayDecision(gs, seatIdx, offer)
}

// ChooseOptionalPayment answers "pay for <card>: yes/no" (or "pay {1}{G}")
// for the seat's own optional mana payment; with no word for it the seat
// takes the engine default (gameengine.OptionalCostPayer).
func (h *scriptHat) ChooseOptionalPayment(gs *gameengine.GameState, seatIdx int, offer gameengine.OptionalCostOffer) bool {
	keys := []string{"pay " + strings.ToLower(offer.Cost)}
	if offer.Source != "" {
		keys = append(keys, "pay for "+strings.ToLower(offer.Source))
	}
	if yes, ok := h.answer(keys...); ok {
		h.note("optional cost %s for %s: %v (scripted)", offer.Cost, offer.Source, yes)
		return yes
	}
	return gameengine.DefaultOptionalCostDecision(gs, seatIdx, offer)
}

var _ gameengine.OptionalCostPayer = (*scriptHat)(nil)

var unlessAmountWords = map[int]string{1: "one", 2: "two", 3: "three", 4: "four", 5: "five", 6: "six"}

var _ gameengine.UnlessPayer = (*scriptHat)(nil)

func (h *scriptHat) ChooseEntryLifePayment(gs *gameengine.GameState, seatIdx int, perm *gameengine.Permanent, cost int) bool {
	yes, _ := h.answer(fmt.Sprintf("pay %d life", cost), "pay 2 life", "life")
	return yes
}

func (h *scriptHat) ChooseExert(gs *gameengine.GameState, seatIdx int, attacker *gameengine.Permanent) bool {
	yes, ok := h.answer("exert")
	return ok && yes
}

// ChooseOptionalAction answers "<kind>: yes/no" (e.g. "draw: no",
// "sacrifice: yes") from the script; otherwise the engine default
// (gameengine.OptionalActionChooser).
func (h *scriptHat) ChooseOptionalAction(gs *gameengine.GameState, seat int, offer gameengine.OptionalActionOffer) bool {
	if yes, ok := h.answer(offer.Kind); ok {
		return yes
	}
	return gameengine.DefaultOptionalActionDecision(gs, seat, offer)
}

var _ gameengine.OptionalActionChooser = (*scriptHat)(nil)

func (h *scriptHat) ChooseDamageDistribution(gs *gameengine.GameState, seatIdx int, targets []gameengine.Target, total int) []int {
	out := make([]int, len(targets))
	if len(out) > 0 {
		out[0] = total
	}
	return out
}
