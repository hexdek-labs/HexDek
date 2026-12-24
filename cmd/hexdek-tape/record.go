package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Step is one tape frame: the action, the decisions that led to it, and
// the board right after it. Board holds the full state line for every
// key ("S0".."Sn", "stack"); the writer prints only the lines that
// changed, the reader carries the rest forward.
type Step struct {
	N         int
	Turn      int
	Phase     string
	Active    int
	Seat      int
	Kind      string
	Text      string
	Decisions []string
	Board     map[string]string
}

// Recorder turns the engine's event stream into Steps. Attach with
// gs.EventTap = rec.Tap. DecisionLogs are the per-seat hat trace buffers
// (YggdrasilHat.DecisionLog); nil entries mean that seat's reasoning is
// not recorded.
type Recorder struct {
	Steps        []Step
	DecisionLogs []*[]string
	CardsSeen    map[string]bool

	// AllEvents keeps the bookkeeping kinds listed in quietKinds.
	AllEvents bool

	pending []string    // decision lines waiting for the action they led to
	drained []int       // per-seat read offset into DecisionLogs
	decided map[int]int // seat -> frame holding its latest unclaimed decision
}

// quietKinds are engine bookkeeping events hidden by default: they carry
// no player choice, and any board change they cause still shows on the
// next frame's @ lines. trigger_evaluated is hidden only when no handler
// existed (capped=no_handlers).
var quietKinds = map[string]bool{
	"priority_pass": true, "phase_step": true, "state": true, "untap_done": true,
	"conviction_diagnostic": true, "sba_cycle_complete": true, "pool_drain": true,
	"unspent_mana_untapped": true,
}

// dupDecisionKinds are hat_decision_* events whose content the same
// decision's hat trace line already carries (with the options).
var dupDecisionKinds = map[string]bool{
	"cast": true, "mulligan": true, "block": true, "attack_target": true,
	"mode": true, "reactive_removal": true,
}

// noiseTrace drops hat trace lines that restate scores without naming a
// choice or an option.
func noiseTrace(ln string) bool {
	return strings.Contains(ln, "CAST eval seat=") || strings.HasPrefix(strings.TrimSpace(ln), "pass: ucb=")
}

func (r *Recorder) hidden(ev *gameengine.Event) bool {
	if r.AllEvents {
		return false
	}
	if quietKinds[ev.Kind] {
		return true
	}
	return ev.Kind == "trigger_evaluated" && fmt.Sprint(ev.Details["capped"]) == "no_handlers"
}

func NewRecorder(nSeats int) *Recorder {
	return &Recorder{
		DecisionLogs: make([]*[]string, nSeats),
		CardsSeen:    map[string]bool{},
		drained:      make([]int, nSeats),
		decided:      map[int]int{},
	}
}

// Snapshot records the current board as a frame with no triggering event
// (used for the opening state and the final state).
func (r *Recorder) Snapshot(gs *gameengine.GameState, kind, text string) {
	r.Steps = append(r.Steps, Step{
		N: len(r.Steps), Turn: gs.Turn, Phase: phaseLabel(gs), Active: gs.Active,
		Seat: -1, Kind: kind, Text: text, Board: r.board(gs),
	})
}

// Tap is the gameengine.EventTap callback.
func (r *Recorder) Tap(gs *gameengine.GameState, ev *gameengine.Event) {
	r.drainHatTraces()
	if k := strings.TrimPrefix(ev.Kind, "hat_decision_"); k != ev.Kind {
		if r.AllEvents || !dupDecisionKinds[k] {
			r.pending = append(r.pending, decisionLine(ev))
		}
		return
	}
	if r.hidden(ev) {
		return
	}
	if ev.Source != "" {
		r.CardsSeen[ev.Source] = true
	}
	decs := r.pending
	r.pending = nil
	n := len(r.Steps)
	for _, d := range decs {
		var seat int
		if _, err := fmt.Sscanf(d, "S%d ", &seat); err == nil {
			r.decided[seat] = n
		}
	}
	if choiceKinds[ev.Kind] && ev.Seat >= 0 {
		// A decision often lands a frame or two before its action (the
		// cast choice precedes pay_mana, which precedes cast). Point at it
		// rather than claiming nothing was recorded.
		if at, ok := r.decided[ev.Seat]; ok && n-at <= linkWindow {
			if at != n {
				decs = append(decs, fmt.Sprintf("S%d %s: see decision at frame #%d", ev.Seat, ev.Kind, at))
			}
		} else {
			decs = append(decs, fmt.Sprintf("S%d %s: choice not recorded", ev.Seat, ev.Kind))
		}
		delete(r.decided, ev.Seat)
	}
	r.Steps = append(r.Steps, Step{
		N: len(r.Steps), Turn: gs.Turn, Phase: phaseLabel(gs), Active: gs.Active,
		Seat: ev.Seat, Kind: ev.Kind, Text: eventText(ev), Decisions: decs,
		Board: r.board(gs),
	})
}

// choiceKinds are actions a player picks. When no hat trace or decision
// event explains one, the tape says so instead of guessing alternatives.
var choiceKinds = map[string]bool{
	"play_land": true, "cast": true, "activate": true, "activated_ability": true,
	"attack": true, "declare_attackers": true, "block": true, "declare_blockers": true,
	"target": true, "mulligan": true, "concede": true,
}

var (
	candRE = regexp.MustCompile(`^\s*candidate:\s*(.+?)\s+(?:is-rollout|rollout|heuristic)=`)
	castRE = regexp.MustCompile(`^\s*→ CAST (.+?) \(`)
)

// drainHatTraces folds new hat trace lines into pending decisions. The
// cast picker's "candidate:" block collapses to one line naming the pick
// and the cards passed over; every other trace line is kept verbatim.
func (r *Recorder) drainHatTraces() {
	for seat, logp := range r.DecisionLogs {
		if logp == nil || r.drained[seat] >= len(*logp) {
			continue
		}
		lines := (*logp)[r.drained[seat]:]
		r.drained[seat] = len(*logp)
		var cands []string
		for _, ln := range lines {
			if m := candRE.FindStringSubmatch(ln); m != nil {
				cands = append(cands, m[1])
				continue
			}
			if m := castRE.FindStringSubmatch(ln); m != nil {
				r.pending = append(r.pending, fmt.Sprintf("S%d cast-choice: chose %s; passed over: %s",
					seat, m[1], listOrNone(without(cands, m[1]))))
				cands = nil
				continue
			}
			if strings.Contains(ln, "→ PASS") {
				r.pending = append(r.pending, fmt.Sprintf("S%d cast-choice: cast nothing; passed over: %s",
					seat, listOrNone(cands)))
				cands = nil
				continue
			}
			if r.AllEvents || !noiseTrace(ln) {
				r.pending = append(r.pending, fmt.Sprintf("S%d hat: %s", seat, strings.TrimSpace(ln)))
			}
		}
	}
}

func without(xs []string, drop string) []string {
	var out []string
	removed := false
	for _, x := range xs {
		if !removed && x == drop {
			removed = true
			continue
		}
		out = append(out, x)
	}
	return out
}

func listOrNone(xs []string) string {
	if len(xs) == 0 {
		return "(none)"
	}
	return strings.Join(xs, ", ")
}

func phaseLabel(gs *gameengine.GameState) string {
	if gs.Step != "" {
		return gs.Phase + "/" + gs.Step
	}
	if gs.Phase == "" {
		return "-"
	}
	return gs.Phase
}

// linkWindow is how many frames back a choice frame may point to find
// the decision that produced it (decision -> pay_mana -> cast is 1).
const linkWindow = 3

// targetKinds are event kinds whose Target seat means "affected player".
var targetKinds = map[string]bool{
	"damage": true, "combat_damage": true, "commander_damage": true,
	"lose_life": true, "gain_life": true, "life_change": true, "poison": true,
	"discard": true, "mill": true, "mill_batch": true, "seat_eliminated": true,
	"goad": true, "attack": true,
}

// skipDetail drops bookkeeping keys that say nothing to a reviewer.
var skipDetail = map[string]bool{"turn": true, "resolution_stack_id": true, "archetype": true}

func eventText(ev *gameengine.Event) string {
	var b strings.Builder
	b.WriteString(ev.Kind)
	if ev.Source != "" {
		fmt.Fprintf(&b, " %q", ev.Source)
	}
	// Event.Target defaults to 0 when an event has no target, so S0 is
	// shown only for kinds whose target seat is meaningful.
	if ev.Target > 0 || (ev.Target == 0 && targetKinds[ev.Kind]) {
		fmt.Fprintf(&b, " -> S%d", ev.Target)
	}
	if ev.Amount != 0 {
		fmt.Fprintf(&b, " amt=%d", ev.Amount)
	}
	if d := detailText(ev.Details); d != "" {
		b.WriteString(" {" + d + "}")
	}
	return b.String()
}

func detailText(d map[string]interface{}) string {
	keys := make([]string, 0, len(d))
	for k := range d {
		if !skipDetail[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		v := fmt.Sprint(d[k])
		if len(v) > 80 {
			v = v[:77] + "..."
		}
		v = strings.ReplaceAll(v, "\n", " ")
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, " ")
}

func decisionLine(ev *gameengine.Event) string {
	return fmt.Sprintf("S%d %s: %s", ev.Seat, strings.TrimPrefix(ev.Kind, "hat_decision_"), detailText(ev.Details))
}

func (r *Recorder) board(gs *gameengine.GameState) map[string]string {
	m := make(map[string]string, len(gs.Seats)+1)
	for i, s := range gs.Seats {
		if s != nil {
			m[fmt.Sprintf("S%d", i)] = r.seatLine(gs, s)
		}
	}
	var stk []string
	for _, it := range gs.Stack {
		if it == nil {
			continue
		}
		name := "ability"
		if it.Card != nil {
			name = it.Card.DisplayName()
		} else if it.Source != nil && it.Source.Card != nil {
			name = it.Source.Card.DisplayName() + " (ability)"
		}
		stk = append(stk, fmt.Sprintf("%s by S%d", name, it.Controller))
	}
	m["stack"] = listOrNone(stk)
	return m
}

func (r *Recorder) seatLine(gs *gameengine.GameState, s *gameengine.Seat) string {
	var b strings.Builder
	fmt.Fprintf(&b, "life=%d", s.Life)
	if s.PoisonCounters > 0 {
		fmt.Fprintf(&b, " poison=%d", s.PoisonCounters)
	}
	if s.Lost {
		b.WriteString(" LOST")
		if s.LossReason != "" {
			b.WriteString("(" + s.LossReason + ")")
		}
	}
	fmt.Fprintf(&b, " lib=%d gy=%d exile=%d", len(s.Library), len(s.Graveyard), len(s.Exile))
	fmt.Fprintf(&b, " | hand: %s", r.names(s.Hand))
	fmt.Fprintf(&b, " | cmdzone: %s", r.names(s.CommandZone))
	perms := make([]string, 0, len(s.Battlefield))
	for _, p := range s.Battlefield {
		if p == nil || p.Card == nil {
			continue
		}
		perms = append(perms, r.permText(p))
	}
	fmt.Fprintf(&b, " | bf: %s", listOrNone(perms))
	return b.String()
}

func (r *Recorder) names(cs []*gameengine.Card) string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		if c != nil {
			n := c.DisplayName()
			r.CardsSeen[n] = true
			out = append(out, n)
		}
	}
	return listOrNone(out)
}

func (r *Recorder) permText(p *gameengine.Permanent) string {
	name := p.Card.DisplayName()
	r.CardsSeen[name] = true
	var tags []string
	if p.IsCreature() {
		tags = append(tags, fmt.Sprintf("%d/%d", p.Power(), p.Toughness()))
	}
	if p.Tapped {
		tags = append(tags, "T")
	}
	if p.IsCreature() && p.SummoningSick {
		tags = append(tags, "sick")
	}
	if p.MarkedDamage > 0 {
		tags = append(tags, fmt.Sprintf("dmg%d", p.MarkedDamage))
	}
	if len(p.Counters) > 0 {
		keys := make([]string, 0, len(p.Counters))
		for k, v := range p.Counters {
			if v != 0 {
				keys = append(keys, fmt.Sprintf("%s:%d", k, v))
			}
		}
		sort.Strings(keys)
		tags = append(tags, keys...)
	}
	if p.AttachedTo != nil && p.AttachedTo.Card != nil {
		tags = append(tags, "on "+p.AttachedTo.Card.DisplayName())
	}
	if p.Controller != p.Owner {
		tags = append(tags, fmt.Sprintf("owner S%d", p.Owner))
	}
	if len(tags) == 0 {
		return name
	}
	return name + " (" + strings.Join(tags, ",") + ")"
}
