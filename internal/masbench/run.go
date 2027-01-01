package masbench

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/tournament"
)

// Status of one board.
const (
	StatusRight = "RIGHT"
	StatusWrong = "WRONG"
	StatusGap   = "HARNESS-GAP"
)

// Result is the outcome of one board.
type Result struct {
	ID       string   `json:"id"`
	Area     string   `json:"area"`
	Status   string   `json:"status"`
	Expected []string `json:"expected"`
	Got      []string `json:"got"`
	Failed   []string `json:"failed,omitempty"`
	Notes    []string `json:"notes,omitempty"`
	Gap      string   `json:"gap,omitempty"`
	Trace    []string `json:"trace,omitempty"`
}

// TraceBoards names boards whose engine events are recorded in Result.Trace.
var TraceBoards = map[string]bool{}

type pendingResponse struct {
	move *Move
	done bool
}

type schedMove struct {
	move *Move
	turn int
	step string
	done bool
}

// runner plays one board.
type runner struct {
	// reservePidx: while funding an activation with {T} in its cost, the
	// battlefield index of the source on the activating seat; it must not
	// be tapped for mana to pay its own cost. -1 = none.
	reservePidx int

	board *Board
	// attackDefender is the scripted defender of each declared attacker
	// of the current attack move.
	attackDefender map[*gameengine.Permanent]string
	src   *CardSource
	gs    *gameengine.GameState
	ids   map[string]*gameengine.Permanent

	notes []string
	gaps  []string

	cur       *Move
	curTarget int

	sched     []*schedMove
	responses []*pendingResponse
	attack    *Move
	blocks    []*Move

	moveErrors []string

	rel int // turns taken since the board's turn

	// Replays (mana cost discovery, can_cast): a probe runner replays the
	// board from the start and stops before move stopAt; while the outer
	// runner drives the probe's game, inSubRun is set and sub/subIDs point
	// at it.
	probe     bool
	stopAt    int
	moveCount int
	curIdx    int
	funded    map[int]int
	inSubRun  bool
	sub       *gameengine.GameState
	subIDs    map[string]*gameengine.Permanent

	tokens     map[int]map[string]int
	seenTokens map[*gameengine.Card]bool
	tokenInit  bool

	blockMade     map[*Move]bool
	attackMade    map[*Move]map[string]bool
	attackChecked map[*Move]bool
}

func (r *runner) notef(format string, args ...interface{}) {
	if r.inSubRun || r.probe {
		return
	}
	if len(r.notes) < 60 {
		r.notes = append(r.notes, fmt.Sprintf(format, args...))
	}
}

func (r *runner) gap(format string, args ...interface{}) {
	if r.inSubRun || r.probe {
		return
	}
	r.gaps = append(r.gaps, fmt.Sprintf(format, args...))
}

// game is the game currently being played (the real one, or the clone of a
// cost-discovery run).
func (r *runner) game() *gameengine.GameState {
	if r.inSubRun && r.sub != nil {
		return r.sub
	}
	return r.gs
}

// RunBoard plays one board and scores it.
func RunBoard(b *Board, src *CardSource) (res Result) {
	res = Result{ID: b.ID, Area: b.Area}
	facts, err := b.Facts()
	if err != nil {
		res.Status, res.Gap = StatusGap, err.Error()
		return res
	}
	for _, f := range facts {
		res.Expected = append(res.Expected, f.String())
	}
	r := newRunner(b, src)
	defer func() {
		if p := recover(); p != nil {
			res.Status = StatusGap
			res.Gap = fmt.Sprintf("panic: %v", p)
			res.Notes = r.notes
		}
	}()
	if err := r.setupGame(); err != nil {
		res.Status, res.Gap = StatusGap, err.Error()
		return res
	}
	r.tokenInit = true
	r.trackTokens()
	r.tokenInit = false
	tracing := TraceBoards[b.ID]
	r.gs.EventTap = func(gs *gameengine.GameState, ev *gameengine.Event) {
		r.trackTokens()
		if tracing && len(res.Trace) < 4000 {
			res.Trace = append(res.Trace, fmt.Sprintf("T%d %s/%s %s seat=%d src=%q tgt=%d amt=%d %v",
				gs.Turn, gs.Phase, gs.Step, ev.Kind, ev.Seat, ev.Source, ev.Target, ev.Amount, ev.Details))
		}
	}
	if err := r.schedule(); err != nil {
		res.Status, res.Gap = StatusGap, err.Error()
		return res
	}
	target, err := r.checkPoint()
	if err != nil {
		res.Status, res.Gap = StatusGap, err.Error()
		return res
	}
	r.play(target)
	for _, m := range r.sched {
		if !m.done && !m.move.Refused {
			if m.move.Do == "attack" {
				r.moveErrors = append(r.moveErrors, "no combat for: "+moveString(m.move))
			} else {
				r.gap("move never taken: %s", moveString(m.move))
			}
		}
	}
	for _, pr := range r.responses {
		if !pr.done && !pr.move.Refused {
			r.notef("response never taken: %s", moveString(pr.move))
			r.moveErrors = append(r.moveErrors, "response not taken: "+moveString(pr.move))
		}
	}
	if tracing {
		for i, s := range r.gs.Seats {
			var bf []string
			for _, p := range s.Battlefield {
				ch := gameengine.GetEffectiveCharacteristics(r.gs, p)
				bf = append(bf, fmt.Sprintf("%s(%s %d/%d t=%v %v)", p.Card.DisplayName(), ch.Name, ch.Power, ch.Toughness, p.Tapped, p.Counters))
			}
			res.Trace = append(res.Trace, fmt.Sprintf("END seat%d life=%d lost=%v hand=%v gy=%v exile=%v cz=%v lib=%d bf=%v", i, s.Life, s.Lost,
				names(s.Hand), names(s.Graveyard), names(s.Exile), names(s.CommandZone), len(s.Library), bf))
		}
	}
	ok := true
	for _, f := range facts {
		good, got := r.evalFact(f)
		res.Got = append(res.Got, got)
		if !good {
			ok = false
			res.Failed = append(res.Failed, f.String()+" -> "+got)
		}
	}
	res.Notes = append(r.notes, r.moveErrors...)
	switch {
	case len(r.gaps) > 0 && !ok:
		res.Status, res.Gap = StatusGap, strings.Join(r.gaps, "; ")
	case ok && len(r.refusedAllowed()) == 0:
		res.Status = StatusRight
		if len(r.gaps) > 0 {
			res.Notes = append(res.Notes, "gaps (facts held anyway): "+strings.Join(r.gaps, "; "))
		}
	default:
		res.Status = StatusWrong
		for _, s := range r.refusedAllowed() {
			res.Failed = append(res.Failed, "refused move was allowed: "+s)
		}
	}
	return res
}

func (r *runner) refusedAllowed() []string {
	var out []string
	for _, e := range r.moveErrors {
		if strings.HasPrefix(e, "ALLOWED ") {
			out = append(out, strings.TrimPrefix(e, "ALLOWED "))
		}
	}
	return out
}

func moveString(m *Move) string {
	s := fmt.Sprintf("%s seat%d", m.Do, m.Seat)
	if m.Card != "" {
		s += " " + m.Card
	}
	if m.Ability != "" {
		s += " [" + m.Ability + "]"
	}
	if len(m.Targets) > 0 {
		s += " -> " + strings.Join(m.Targets, ",")
	}
	if m.How != "" {
		s += " (" + m.How + ")"
	}
	return s
}

// schedule sorts the script into timed moves and response moves.
func (r *runner) schedule() error {
	turn := 0
	for i := range r.board.Script {
		m := &r.board.Script[i]
		if m.Turn > 0 {
			turn = m.Turn
		}
		switch m.Do {
		case "cast", "activate", "play_land", "turn_up", "attack", "block":
		default:
			return gapf("unsupported move %q", m.Do)
		}
		if m.InResponseTo != "" {
			r.responses = append(r.responses, &pendingResponse{move: m})
			continue
		}
		r.sched = append(r.sched, &schedMove{move: m, turn: turn, step: m.moveStep()})
	}
	return nil
}

// A point in a turn at which the board can be read.
var pointOrder = map[string]int{
	"upkeep": 1, "draw": 2, "main1": 3, "combat_begin": 4, "attackers": 5,
	"blockers": 6, "damage": 7, "combat": 8, "main2": 9, "end": 10, "cleanup": 11, "turn": 12,
}

type point struct {
	turn int
	at   string
}

func (p point) before(q point) bool {
	if p.turn != q.turn {
		return p.turn < q.turn
	}
	return pointOrder[p.at] < pointOrder[q.at]
}

// checkPoint is where the facts are read.
func (r *runner) checkPoint() (point, error) {
	ca := r.board.CheckAt
	switch {
	case ca == "after_script":
		p := point{0, "main1"}
		for _, m := range r.sched {
			at := m.step
			switch at {
			case "combat_begin", "attackers", "blockers", "damage":
				at = "combat"
			}
			q := point{m.turn, at}
			if p.before(q) {
				p = q
			}
		}
		return p, nil
	case ca == "end_of_turn":
		return point{0, "turn"}, nil
	case ca == "next_turn":
		return point{1, "upkeep"}, nil
	case ca == "next_main":
		return point{1, "main1"}, nil
	case strings.HasPrefix(ca, "end_of_seat:"):
		n, err := strconv.Atoi(strings.TrimPrefix(ca, "end_of_seat:"))
		if err != nil {
			return point{}, gapf("check_at %q", ca)
		}
		return point{-1 - n, "turn"}, nil // resolved while playing
	case strings.HasPrefix(ca, "turn:"):
		parts := strings.Split(ca, ":")
		if len(parts) != 3 {
			return point{}, gapf("check_at %q", ca)
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			return point{}, gapf("check_at %q", ca)
		}
		return point{n, normStep(parts[2])}, nil
	}
	return point{}, gapf("check_at %q", ca)
}

// play runs the game from the board's moment to the check point.
func (r *runner) play(target point) {
	gs := r.gs
	const maxTurns = 16
	for r.rel = 0; r.rel <= maxTurns; r.rel++ {
		if target.turn < 0 && r.rel > 0 && gs.Active == -1-target.turn {
			target.turn = r.rel
		}
		if r.rel > 0 {
			if r.beginTurn(target) {
				return
			}
		}
		if gs.CheckEnd() {
			return
		}
		if r.mainPhase(1) || r.reached(target, "main1") {
			return
		}
		r.combat()
		if gs.CheckEnd() || r.reached(target, "combat") {
			return
		}
		if r.mainPhase(2) {
			return
		}
		// Additional combat phases followed by main phases (Aggravated
		// Assault, Relentless Assault) added during the second main phase.
		for extra := 0; extra < 4 && len(gs.PendingExtraCombats) > 0 && !gs.CheckEnd(); extra++ {
			current := gs.PendingExtraCombats[0]
			gs.PendingExtraCombats = gs.PendingExtraCombats[1:]
			gs.CurrentCombatRestriction = current.Restriction
			if current.OnBegin != nil {
				current.OnBegin(gs)
			}
			r.combat()
			gs.CurrentCombatRestriction = ""
			r.settle()
		}
		if gs.CheckEnd() || r.reached(target, "main2") {
			return
		}
		r.endStep()
		if gs.CheckEnd() || r.reached(target, "end") {
			return
		}
		r.cleanup()
		if gs.CheckEnd() || r.reached(target, "turn") {
			return
		}
		r.advance()
	}
	r.gap("check point never reached")
}

func (r *runner) reached(target point, at string) bool {
	if target.turn < 0 {
		return false
	}
	now := point{r.rel, at}
	return !now.before(target)
}

// runMoves takes the scheduled moves of this turn and step, in order.
func (r *runner) runMoves(step string) {
	for _, m := range r.sched {
		if m.done || m.turn != r.rel || m.step != step {
			continue
		}
		if m.move.Do == "attack" || m.move.Do == "block" {
			continue
		}
		m.done = true
		r.execMove(m.move)
		r.settle()
		if r.gs.CheckEnd() {
			return
		}
	}
}

// settle runs state-based actions, the stack, and state-based actions
// again. A player who lost leaves the game in CheckEnd (CR 800.4a); the
// engine's next priority check runs state-based actions on the board
// without them (an Aura on their stolen creature goes to the graveyard),
// so the runner does the same before anything reads the board.
func (r *runner) settle() {
	gameengine.StateBasedActions(r.gs)
	gameengine.DrainStack(r.gs)
	gameengine.StateBasedActions(r.gs)
	if r.seatLeftUnsettled() && !r.gs.CheckEnd() {
		gameengine.StateBasedActions(r.gs)
		gameengine.DrainStack(r.gs)
	}
}

// seatLeftUnsettled reports a seat that has lost but not yet left.
func (r *runner) seatLeftUnsettled() bool {
	for _, s := range r.gs.Seats {
		if s != nil && s.Lost && !s.LeftGame {
			return true
		}
	}
	return false
}

// beginTurn advances into the next turn and runs untap, upkeep and draw.
// It returns true when the check point fell inside them.
func (r *runner) beginTurn(target point) bool {
	gs := r.gs
	active := gs.Active
	seat := gs.Seats[active]
	gs.SpellsCastByActiveLastTurn = gameengine.SpellsCastByActiveDuringCurrentTurn(gs)
	gameengine.EvaluateDayNightAtTurnStart(gs)
	gameengine.ResetTurnTallies(gs, active)

	gs.Phase, gs.Step = "beginning", "untap"
	gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
	gs.InvalidateCharacteristicsCache()
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.UntapAll(gs, active)
	gameengine.FireCardTrigger(gs, "untap_step", map[string]interface{}{"active_seat": active})
	gameengine.DrainAllPools(gs, "ending", "cleanup")
	tournament.SetLandsPlayedThisTurn(gs, active, 0)
	if seat.Flags == nil {
		seat.Flags = map[string]int{}
	}
	delete(seat.Flags, "extra_land_drops_oneshot")
	gs.PendingExtraCombats = nil
	gs.CurrentCombatRestriction = ""
	seat.Flags["life_at_turn_start"] = seat.Life

	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
	gs.Phase, gs.Step = "beginning", "upkeep"
	gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
	gs.InvalidateCharacteristicsCache()
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	gameengine.TickSuspendCounters(gs, active)
	gameengine.TickTimeFadeCounters(gs, active)
	r.settle()
	if gs.CheckEnd() {
		return true
	}
	if gameengine.HasInitiative(gs, active) {
		gameengine.VentureIntoDungeon(gs, active)
		r.settle()
	}
	for _, opp := range gs.Opponents(active) {
		gameengine.FireCardTrigger(gs, "upkeep_opponent", map[string]interface{}{"seat": opp})
	}
	r.settle()
	r.runMoves("upkeep")
	if gs.CheckEnd() || r.reached(target, "upkeep") {
		return true
	}

	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
	gs.Phase, gs.Step = "beginning", "draw"
	if gameengine.NecropotenceSkipsDraw(gs, active) {
		gs.LogEvent(gameengine.Event{Kind: "skip_draw", Seat: active, Source: "Necropotence"})
	} else {
		gameengine.DrawForTurn(gs, active)
	}
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	r.settle()
	r.runMoves("draw")
	if gs.CheckEnd() || r.reached(target, "draw") {
		return true
	}

	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
	gs.Phase, gs.Step = "main", "precombat_main"
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	r.settle()
	gameengine.ResolveParadigmCopies(gs, active)
	r.settle()
	return gs.CheckEnd()
}

// mainPhase takes the moves of a main phase. The first main phase of the
// board's own turn starts where the board stopped.
func (r *runner) mainPhase(n int) bool {
	gs := r.gs
	if n == 1 {
		gs.Phase, gs.Step = "main", "precombat_main"
		r.runMoves("main1")
		r.deciderMain(true)
		return gs.CheckEnd()
	}
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
	gs.Phase, gs.Step = "main", "postcombat_main"
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.FirePhaseTriggers(gs, "postcombat_main", "main")
	gameengine.FireCardTrigger(gs, "postcombat_main_controller", map[string]interface{}{"active_seat": gs.Active})
	r.settle()
	r.runMoves("main2")
	r.deciderMain(false)
	return gs.CheckEnd()
}

// deciderMain lets a decision board's deciding seat play its own main
// phase with its own player, the way the tournament runner does.
func (r *runner) deciderMain(precombat bool) {
	gs := r.gs
	d := r.board.Decides
	if d == nil || gs.Active != *d || gs.CheckEnd() {
		return
	}
	tournament.RunMainPhase(gs, *d, precombat)
	r.settle()
}

// combat runs the combat phase (and any additional ones) through the
// engine's CombatPhase, with the attack and block moves of this turn.
func (r *runner) combat() {
	gs := r.gs
	r.attack, r.blocks = nil, nil
	var attacks []*schedMove
	for _, m := range r.sched {
		if m.done || m.turn != r.rel {
			continue
		}
		switch m.move.Do {
		case "attack":
			attacks = append(attacks, m)
		case "block":
			r.blocks = append(r.blocks, m.move)
			m.done = true
		}
	}
	if len(attacks) > 0 {
		attacks[0].done = true
		r.attack = attacks[0].move
		r.cur, r.curTarget = r.attack, 0
	}
	gs.StepHook = func(g *gameengine.GameState) {
		switch g.Step {
		case "begin_of_combat":
			r.runMoves("combat_begin")
		case "declare_attackers":
			if m := r.attack; m != nil {
				if r.attackMade[m] == nil {
					r.attackMade[m] = map[string]bool{}
				}
				for _, a := range m.Attackers {
					if p := r.permFor(a.ID); p != nil && p.IsAttacking() {
						r.attackMade[m][a.ID] = true
					}
				}
			}
			r.runMoves("attackers")
		case "declare_blockers":
			for _, b := range r.blocks {
				for _, bl := range b.Blocks {
					if p := r.permFor(bl.Blocker); p != nil && p.IsBlocking() {
						r.blockMade[b] = true
					}
				}
			}
			r.runMoves("blockers")
		}
	}
	defer func() { gs.StepHook = nil }()

	run := func() {
		gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
		gs.Phase, gs.Step = "combat", "beginning_of_combat"
		gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
		if gs.CheckEnd() {
			return
		}
		gameengine.CombatPhase(gs)
		gameengine.StateBasedActions(gs)
		gs.Phase, gs.Step = "combat", "end_of_combat"
		gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
		r.settle()
	}
	run()
	for len(gs.PendingExtraCombats) > 0 && !gs.CheckEnd() {
		current := gs.PendingExtraCombats[0]
		gs.PendingExtraCombats = gs.PendingExtraCombats[1:]
		gs.CurrentCombatRestriction = current.Restriction
		if current.OnBegin != nil {
			current.OnBegin(gs)
		}
		// An additional combat takes the next attack move of this turn.
		r.attack = nil
		for _, m := range attacks {
			if !m.done {
				m.done = true
				r.attack = m.move
				break
			}
		}
		if r.attack == nil && len(attacks) > 0 {
			r.attack = attacks[0].move // same attackers again (Aggravated Assault)
		}
		run()
		gs.CurrentCombatRestriction = ""
	}
	for _, sm := range attacks {
		m := sm.move
		if !sm.done || r.attackChecked[m] {
			continue
		}
		r.attackChecked[m] = true
		made := 0
		for _, a := range m.Attackers {
			if r.attackMade[m][a.ID] {
				made++
			} else if !m.Refused {
				r.moveErrors = append(r.moveErrors, "attacker did not attack: "+a.ID)
			}
		}
		if m.Refused && made > 0 {
			r.moveErrors = append(r.moveErrors, "ALLOWED "+moveString(m))
		}
	}
	for _, b := range r.blocks {
		if b.Refused {
			if r.blockHappened(b) {
				r.moveErrors = append(r.moveErrors, "ALLOWED "+moveString(b))
			}
		}
	}
	r.attack = nil
}

// blockHappened reports whether a scripted block was made (read as the
// declare blockers step's priority window opened).
func (r *runner) blockHappened(m *Move) bool {
	return r.blockMade[m]
}

func (r *runner) endStep() {
	gs := r.gs
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
	gs.Phase, gs.Step = "ending", "end"
	gameengine.FireDelayedTriggers(gs, gs.Phase, gs.Step)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	gameengine.FireMonarchEndStep(gs)
	r.settle()
	r.runMoves("end")
}

func (r *runner) cleanup() {
	gs := r.gs
	active := gs.Active
	seat := gs.Seats[active]
	gameengine.DrainAllPools(gs, gs.Phase, gs.Step)
	for i := 0; i < 8; i++ {
		gs.Phase, gs.Step = "ending", "cleanup"
		pre := len(seat.Hand)
		gameengine.CleanupHandSize(gs, active, 7)
		gameengine.ScanExpiredDurations(gs, gs.Phase, gs.Step)
		gs.InvalidateCharacteristicsCache()
		changed := gameengine.StateBasedActions(gs)
		if !changed && len(seat.Hand) >= pre && len(gs.Stack) == 0 {
			break
		}
		gameengine.PriorityRound(gs)
		gameengine.DrainStack(gs)
		if gs.CheckEnd() {
			return
		}
	}
	gameengine.ResolveMadnessWindow(gs, -1)
	if seat.ControlledBy >= 0 {
		seat.ControlledBy = -1
	}
}

func (r *runner) advance() {
	gs := r.gs
	gameengine.StateBasedActions(gs)
	gameengine.AdvanceActiveSeat(gs)
	gs.Turn++
}

// -- moves ------------------------------------------------------------------

func (r *runner) execMove(m *Move) {
	if r.stopAt >= 0 && r.moveCount == r.stopAt {
		panic(stopHere{})
	}
	idx := r.moveCount
	r.moveCount++
	prevIdx := r.curIdx
	r.curIdx = idx
	defer func() { r.curIdx = prevIdx }()
	prev, prevT := r.cur, r.curTarget
	nested := r.cur != nil && r.cur != m && m.InResponseTo != ""
	r.cur, r.curTarget = m, 0
	var err error
	switch m.Do {
	case "cast":
		err = r.cast(m)
	case "activate":
		err = r.activate(m)
	case "play_land":
		err = r.playLand(m)
	case "turn_up":
		err = r.turnUp(m)
	}
	if g, ok := err.(*gapError); ok {
		r.gap("%s: %s", moveString(m), g.msg)
		err = nil
		if m.Refused {
			// cannot tell
		}
	} else if m.Refused {
		if err == nil {
			r.moveErrors = append(r.moveErrors, "ALLOWED "+moveString(m))
		}
	} else if err != nil {
		r.moveErrors = append(r.moveErrors, fmt.Sprintf("move failed: %s: %v", moveString(m), err))
	}
	if err == nil && !m.Refused && r.curTarget < len(m.Targets) && r.cur == m {
		r.notef("targets not asked for: %s (used %d of %d)", moveString(m), r.curTarget, len(m.Targets))
	}
	if nested {
		r.cur, r.curTarget = prev, prevT
	}
}

// findCard finds the card a move names in the seat's zone.
func (r *runner) findCard(seat *gameengine.Seat, m *Move) (*gameengine.Card, string) {
	zones := []string{"hand", "command", "graveyard", "exile", "library"}
	if m.From != "" {
		zones = []string{m.From}
	}
	for _, z := range zones {
		var cards []*gameengine.Card
		switch z {
		case "hand":
			cards = seat.Hand
		case "command":
			cards = seat.CommandZone
		case "graveyard":
			cards = seat.Graveyard
		case "exile":
			cards = seat.Exile
			for _, s := range r.game().Seats {
				if s != seat {
					cards = append(cards, s.Exile...)
				}
			}
		case "library":
			cards = seat.Library
		}
		for _, c := range cards {
			if c != nil && cardIs(c, m.Card) {
				return c, z
			}
		}
	}
	return nil, ""
}

func cardIs(c *gameengine.Card, name string) bool {
	if strings.EqualFold(c.DisplayName(), name) {
		return true
	}
	// CR 111.4: an unnamed token is named for its subtypes plus "Token";
	// the boards name it by its subtypes ("Clue", "Zombie").
	if strings.EqualFold(strings.TrimSuffix(c.DisplayName(), " Token"), name) {
		return true
	}
	n := strings.ToLower(c.DisplayName())
	if strings.Contains(n, " // ") {
		for _, f := range strings.Split(n, " // ") {
			if f == strings.ToLower(name) {
				return true
			}
		}
	}
	for _, f := range c.Faces {
		if strings.EqualFold(f.Name, name) {
			return true
		}
	}
	if c.AST != nil {
		for _, f := range c.AST.Faces {
			if f != nil && strings.EqualFold(f.Name, name) {
				return true
			}
		}
	}
	return false
}

// poolTotal returns the typed pool's colour counts.
// withReserved runs fund with the activation's source (reservePidx) held
// tapped so the funder doesn't spend it, then restores it.
func (r *runner) withReserved(g *gameengine.GameState, seatIdx int, fund func()) {
	var p *gameengine.Permanent
	if r.reservePidx >= 0 && seatIdx >= 0 && seatIdx < len(g.Seats) && r.reservePidx < len(g.Seats[seatIdx].Battlefield) {
		p = g.Seats[seatIdx].Battlefield[r.reservePidx]
	}
	if p == nil || p.Tapped {
		fund()
		return
	}
	p.Tapped = true
	fund()
	p.Tapped = false
}

func poolOf(s *gameengine.Seat) gameengine.ColoredManaPool {
	p := gameengine.EnsureTypedPool(s)
	return *p
}

// discoverCost plays action in a clone of the game with every mana source
// of the seat tapped, and returns how much mana the action took from the
// pool before marker fired.
func (r *runner) discoverCost(seatIdx int, card *gameengine.Card, action func(g *gameengine.GameState) error, marker func(ev *gameengine.Event) bool) (int, bool) {
	return r.probeAt(r.curIdx, seatIdx, card, action, marker)
}

// probeAt replays the board up to move idx (idx < 0: to the check point),
// taps every mana source of the seat (the action's coloured pips first),
// runs action on the replayed game and returns how much mana left the
// pool before marker fired. ok is false when the action fails.
func (r *runner) probeAt(idx, seatIdx int, card *gameengine.Card, action func(g *gameengine.GameState) error, marker func(ev *gameengine.Event) bool) (total int, ok bool) {
	pr := r.replayTo(idx)
	if pr == nil {
		return 0, false
	}
	g := pr.gs
	pr.cur, pr.curTarget = r.cur, 0
	saveT := r.curTarget
	r.inSubRun, r.sub, r.subIDs = true, g, pr.ids
	defer func() {
		r.inSubRun, r.sub, r.subIDs = false, nil, nil
		r.curTarget = saveT
		if recover() != nil {
			total, ok = 0, false
		}
	}()
	seat := g.Seats[seatIdx]
	cost := ""
	if card != nil {
		cost = card.ManaCostString
	}
	r.withReserved(g, seatIdx, func() { gameengine.FundManaForCost(g, seat, cost, 1<<20, card) }) // taps everything
	before := poolOf(seat)
	// The lowest the pool went before marker fired is what the action
	// took. A mana ability that costs mana (Cabal Coffers' {2}) refills the
	// pool before its own event, so the pool at the marker would read a
	// negative cost.
	low := before.Total()
	seen := false
	g.EventTap = func(_ *gameengine.GameState, ev *gameengine.Event) {
		if seen {
			return
		}
		if p := poolOf(seat); p.Total() < low {
			t := p.Total()
			low = t
		}
		if marker(ev) {
			seen = true
		}
	}
	if err := action(g); err != nil {
		return 0, false
	}
	if !seen {
		if p := poolOf(seat); p.Total() < low {
			t := p.Total()
			low = t
		}
	}
	return before.Total() - low, true
}

// fundFor funds move r.curIdx: a replay uses what the real run funded; the
// real run discovers the cost first.
func (r *runner) fundFor(seatIdx int, costStr string, card *gameengine.Card, fallback int,
	action func(g *gameengine.GameState) error, marker func(ev *gameengine.Event) bool) {
	if r.probe {
		if n, ok := r.funded[r.curIdx]; ok {
			r.fund(seatIdx, costStr, n, card)
		} else {
			r.withReserved(r.gs, seatIdx, func() { gameengine.FundManaForCost(r.gs, r.gs.Seats[seatIdx], costStr, 1<<20, card) })
		}
		return
	}
	total, ok := r.discoverCost(seatIdx, card, action, marker)
	if !ok {
		total = fallback
	}
	r.funded[r.curIdx] = total
	r.fund(seatIdx, costStr, total, card)
}

// fund taps the seat's sources for an action that costs total, with the
// coloured pips of cost.
func (r *runner) fund(seatIdx int, cost string, total int, card *gameengine.Card) {
	if total <= 0 {
		return
	}
	seat := r.gs.Seats[seatIdx]
	ok := false
	r.withReserved(r.gs, seatIdx, func() { ok = gameengine.FundManaForCost(r.gs, seat, cost, total, card) })
	if !ok {
		r.notef("could not fund %d (%s) for %s", total, cost, card.DisplayName())
	}
}

func (r *runner) cast(m *Move) error {
	gs := r.game()
	seat := gs.Seats[m.Seat]
	card, zone := r.findCard(seat, m)
	if card == nil {
		return fmt.Errorf("card %q not found in seat %d's %s", m.Card, m.Seat, orStr(m.From, "zones"))
	}
	how := strings.ToLower(m.How)
	name := card.DisplayName()

	var do func(g *gameengine.GameState) error
	costStr := card.ManaCostString
	switch {
	case zone == "command":
		do = func(g *gameengine.GameState) error {
			return gameengine.CastCommanderFromCommandZone(g, m.Seat, name, gameengine.ManaCostOf(findIn(g.Seats[m.Seat].CommandZone, name)))
		}
	case strings.Contains(how, "flashback"):
		do = func(g *gameengine.GameState) error {
			c := findIn(g.Seats[m.Seat].Graveyard, name)
			res, err := gameengine.CastFlashback(g, m.Seat, c, -1)
			if err == nil && res != nil {
				gameengine.FinishGraveyardCast(g, m.Seat, res.StackItem)
			}
			return err
		}
	case strings.Contains(how, "adventure"):
		do = func(g *gameengine.GameState) error {
			c := findIn(g.Seats[m.Seat].Hand, name)
			return gameengine.CastAdventureTargets(g, m.Seat, c, -1, r.scriptTargets(g, m))
		}
	case strings.Contains(how, "face down"):
		// CR 702.37c morph / 702.168a disguise: {3} instead of its cost.
		r.fund(m.Seat, "{3}", gameengine.MorphFaceDownCost, card)
		var err error
		if gameengine.HasDisguise(card) {
			_, err = gameengine.CastDisguiseFaceDown(gs, m.Seat, card)
		} else {
			_, err = gameengine.CastMorphFaceDown(gs, m.Seat, card)
		}
		if err == nil {
			r.settle()
		}
		return err
	case strings.Contains(how, "bestow"):
		do = func(g *gameengine.GameState) error {
			c := findIn(g.Seats[m.Seat].Hand, name)
			var tgt *gameengine.Permanent
			if len(m.Targets) > 0 {
				tgt = r.permFor(m.Targets[0])
			}
			return gameengine.CastWithBestow(g, m.Seat, c, tgt)
		}
	case strings.Contains(how, "escape"):
		do = func(g *gameengine.GameState) error {
			s := g.Seats[m.Seat]
			c := findIn(s.Graveyard, name)
			if c == nil {
				return fmt.Errorf("%s not in graveyard", name)
			}
			if !gameengine.HasEscape(c) {
				// Escape granted by another card (Underworld Breach) is a
				// permission to cast it from the graveyard.
				grant := gameengine.GetZoneCastGrant(g, c)
				if grant == nil {
					return fmt.Errorf("%s has no escape and no permission", name)
				}
				_, err := gameengine.CastFromZone(g, m.Seat, c, gameengine.ZoneGraveyard, grant, nil)
				return err
			}
			n := gameengine.EscapeExileCount(c)
			var exile []*gameengine.Card
			others := without(s.Graveyard, []*gameengine.Card{c})
			exile = append(exile, cardsNamed(others, m.Choices, n)...)
			for _, o := range others {
				if len(exile) >= n {
					break
				}
				if !findPtr(exile, o) {
					exile = append(exile, o)
				}
			}
			res, err := gameengine.CastWithEscape(g, m.Seat, c, -1, exile)
			if err == nil && res != nil {
				gameengine.FinishGraveyardCast(g, m.Seat, res.StackItem)
			}
			return err
		}
	case zone == "graveyard" || zone == "exile" || zone == "library":
		do = func(g *gameengine.GameState) error {
			var c *gameengine.Card
			s := g.Seats[m.Seat]
			switch zone {
			case "graveyard":
				c = findIn(s.Graveyard, name)
			case "exile":
				c = findIn(s.Exile, name)
				for _, o := range g.Seats {
					if c == nil {
						c = findIn(o.Exile, name)
					}
				}
			default:
				c = findIn(s.Library, name)
			}
			grant := gameengine.GetZoneCastGrant(g, c)
			if grant == nil {
				return fmt.Errorf("no permission to cast %s from %s", name, zone)
			}
			z := gameengine.ZoneExile
			switch zone {
			case "graveyard":
				z = gameengine.ZoneGraveyard
			case "library":
				z = "library"
			}
			_, err := gameengine.CastFromZone(g, m.Seat, c, z, grant, nil)
			return err
		}
	default:
		do = func(g *gameengine.GameState) error {
			c := findIn(g.Seats[m.Seat].Hand, name)
			if c == nil {
				return fmt.Errorf("%s not in hand", name)
			}
			err := gameengine.CastSpell(g, m.Seat, c, r.scriptTargets(g, m))
			if err == nil && findPtr(g.Seats[m.Seat].Hand, c) {
				return fmt.Errorf("cast did not leave the hand")
			}
			return err
		}
	}
	if r.inSubRun {
		return do(gs)
	}
	// When the replay cannot cast it either, fund what the printed cost
	// asks, so the engine's own refusal is what we see.
	r.fundFor(m.Seat, costStr, card, gameengine.CalculateTotalCost(r.gs, card, m.Seat), do, func(ev *gameengine.Event) bool {
		return ev.Kind == "cast" && ev.Seat == m.Seat && strings.EqualFold(ev.Source, name)
	})
	return do(r.gs)
}

func orStr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func findIn(cards []*gameengine.Card, name string) *gameengine.Card {
	for _, c := range cards {
		if c != nil && (c.DisplayName() == name || cardIs(c, name)) {
			return c
		}
	}
	return nil
}

// abilityIndex finds the activated ability whose text begins with prefix.
func abilityIndex(c *gameengine.Card, prefix string) int {
	if c == nil || c.AST == nil {
		return -1
	}
	want := strings.ToLower(strings.TrimSpace(prefix))
	first := -1
	for i, ab := range c.AST.Abilities {
		a, ok := ab.(*gameast.Activated)
		if !ok {
			continue
		}
		if first < 0 {
			first = i
		}
		raw := strings.ToLower(a.Raw)
		if want == "" || strings.HasPrefix(raw, want) || strings.HasPrefix(strings.ReplaceAll(raw, "~", strings.ToLower(c.DisplayName())), want) {
			return i
		}
	}
	if want == "" {
		return first
	}
	return -1
}

func (r *runner) activate(m *Move) error {
	gs := r.game()
	seat := gs.Seats[m.Seat]
	var perm *gameengine.Permanent
	for _, p := range seat.Battlefield {
		if p != nil && p.Card != nil && cardIs(p.Card, m.Card) {
			perm = p
			break
		}
	}
	lab := strings.ToLower(m.Ability)
	if perm == nil {
		// Abilities that work from the hand.
		card := findIn(seat.Hand, m.Card)
		if card == nil {
			return fmt.Errorf("%s not on seat %d's battlefield or in hand", m.Card, m.Seat)
		}
		return r.activateFromHand(m, card)
	}
	if strings.HasPrefix(lab, "equip") {
		var tgt *gameengine.Permanent
		if len(m.Targets) > 0 {
			tgt = r.permFor(m.Targets[0])
		}
		if tgt == nil {
			return gapf("equip without a target")
		}
		if parts, ok := gameengine.ParseEquipCost(perm.Card); ok && parts.Mana > 0 {
			r.fund(m.Seat, "", parts.Mana, perm.Card)
		}
		if !gameengine.ActivateEquip(gs, m.Seat, perm, tgt) {
			return fmt.Errorf("equip refused")
		}
		return nil
	}
	if strings.HasPrefix(lab, "crew") {
		var crew []*gameengine.Permanent
		for _, w := range m.Choices {
			lw := strings.ToLower(w)
			if !strings.HasPrefix(lw, "tap ") {
				continue
			}
			for _, p := range seat.Battlefield {
				if p != nil && p != perm && p.Card != nil && nameIn(p.Card.DisplayName(), lw) {
					crew = append(crew, p)
				}
			}
		}
		if len(crew) == 0 {
			return gapf("crew without naming the creatures")
		}
		return gameengine.CrewVehicle(gs, m.Seat, perm, crew)
	}
	if strings.HasPrefix(lab, "station") {
		for _, w := range m.Choices {
			lw := strings.ToLower(w)
			for _, p := range seat.Battlefield {
				if strings.HasPrefix(lw, "tap ") && p != nil && p != perm && p.Card != nil && nameIn(p.Card.DisplayName(), lw) {
					return gameengine.ActivateStation(gs, m.Seat, perm, p)
				}
			}
		}
		return gapf("station without naming the creature")
	}
	// Abilities it has from other objects ("has all activated abilities
	// of ...": Drana and Linvala, Necrotic Ooze) are read when someone is
	// about to activate, as the engine's own activation path does.
	gameengine.RefreshBorrowedActivated(gs, m.Seat)
	idx := abilityIndex(perm.Card, m.Ability)
	if idx < 0 && perm.IsToken() && !hasActivated(perm.Card) {
		idx = 0 // a predefined token (Clue, Food, Treasure...): the engine knows its ability
	}
	if idx < 0 && gameengine.HasActivatedHook != nil && gameengine.HasActivatedHook(perm.Card.DisplayName()) && !hasActivated(perm.Card) {
		idx = 0 // a per-card handler owns the card's activated ability
	}
	if idx < 0 {
		return gapf("no activated ability beginning %q on %s (engine has none)", m.Ability, m.Card)
	}
	name := perm.Card.DisplayName()
	seatIdx := m.Seat
	pidx := -1
	for i, p := range seat.Battlefield {
		if p == perm {
			pidx = i
		}
	}
	do := func(g *gameengine.GameState) error {
		s := g.Seats[seatIdx]
		if pidx < 0 || pidx >= len(s.Battlefield) {
			return fmt.Errorf("permanent gone")
		}
		err := gameengine.ActivateAbility(g, seatIdx, s.Battlefield[pidx], idx, r.scriptTargets(g, m))
		if err == nil {
			gameengine.StateBasedActions(g)
			gameengine.DrainStack(g)
		}
		return err
	}
	if r.inSubRun {
		return do(gs)
	}
	var ab *gameast.Activated
	if perm.Card.AST != nil && idx < len(perm.Card.AST.Abilities) {
		ab, _ = perm.Card.AST.Abilities[idx].(*gameast.Activated)
	}
	if ab == nil {
		ab = &gameast.Activated{}
	}
	costStr := ""
	if ab.Cost.Mana != nil {
		costStr = manaString(ab.Cost.Mana)
	} else if perm.IsToken() && strings.HasPrefix(m.Ability, "{") {
		// a predefined token's ability: the board names its cost
		if i := strings.Index(m.Ability, ":"); i > 0 {
			costStr = strings.TrimSpace(m.Ability[:i])
		} else {
			costStr = strings.TrimSpace(m.Ability)
		}
	}
	if costStr != "" {
		if ab.Cost.Tap {
			r.reservePidx = pidx
			defer func() { r.reservePidx = -1 }()
		}
		r.fundFor(seatIdx, costStr, &gameengine.Card{Name: name, ManaCostString: costStr}, gameengine.ManaCostOf(&gameengine.Card{ManaCostString: costStr}), do, func(ev *gameengine.Event) bool {
			return (ev.Kind == "activate_ability" || ev.Kind == "activated" || ev.Kind == "activate_mana_ability") &&
				ev.Seat == seatIdx && strings.EqualFold(ev.Source, name)
		})
	}
	return do(r.gs)
}

func manaString(mc *gameast.ManaCost) string {
	var b strings.Builder
	for _, s := range mc.Symbols {
		if s.Raw != "" {
			b.WriteString(s.Raw)
			continue
		}
		if s.Generic > 0 {
			fmt.Fprintf(&b, "{%d}", s.Generic)
		}
		for _, c := range s.Color {
			fmt.Fprintf(&b, "{%s}", c)
		}
	}
	return b.String()
}

func (r *runner) playLand(m *Move) error {
	gs := r.gs
	seat := gs.Seats[m.Seat]
	card, zone := r.findCard(seat, m)
	if card == nil {
		return fmt.Errorf("land %q not found", m.Card)
	}
	if zone != "hand" && zone != "graveyard" && zone != "library" {
		return gapf("playing a land from %s", zone)
	}
	if gs.Active != m.Seat || len(gs.Stack) > 0 || gs.Phase != "main" {
		return fmt.Errorf("not this seat's main phase")
	}
	if !tournament.PlayLandFromZone(gs, m.Seat, card, zone) {
		return fmt.Errorf("land play refused")
	}
	return nil
}

// turnUp turns a face-down permanent up: a manifested creature card for
// its mana cost (CR 701.40a), a disguised one for its disguise cost, a
// morph / megamorph one for its morph cost (CR 702.37e).
func (r *runner) turnUp(m *Move) error {
	gs := r.gs
	seat := gs.Seats[m.Seat]
	var perm *gameengine.Permanent
	for _, p := range seat.Battlefield {
		if p != nil && p.Card != nil && gameengine.IsFaceDown(p) && cardIs(p.Card, m.Card) {
			perm = p
			break
		}
	}
	if perm == nil {
		return fmt.Errorf("no face-down %s on seat %d's battlefield", m.Card, m.Seat)
	}
	if gameengine.HasDisguise(perm.Card) {
		cost := gameengine.DisguiseCost(perm.Card)
		r.fund(m.Seat, "", cost, perm.Card)
		if !gameengine.TurnFaceUpDisguise(gs, perm, cost) {
			return fmt.Errorf("could not turn %s face up", m.Card)
		}
		return nil
	}
	if gameengine.HasMorph(perm.Card) {
		if !gameengine.TurnFaceUpMorph(gs, perm) {
			return fmt.Errorf("could not turn %s face up for its morph cost", m.Card)
		}
		r.settle()
		return nil
	}
	if !gameengine.CardHasTypeExact(perm.Card, "creature") {
		return gapf("turning up a face-down non-creature")
	}
	cost := perm.Card.ManaCostString
	if !gameengine.FundAndPayManaCost(gs, seat, cost, "turn_face_up", perm.Card.DisplayName()) {
		return fmt.Errorf("could not pay %s to turn %s face up", cost, m.Card)
	}
	if !gameengine.TurnFaceUp(gs, perm, "manifest") {
		return fmt.Errorf("could not turn %s face up", m.Card)
	}
	return nil
}

// -- ids and targets ----------------------------------------------------------

// permFor resolves a board permanent reference: an id, "id:x" or "name:X".
func (r *runner) permFor(ref string) *gameengine.Permanent {
	gs := r.game()
	ref = strings.TrimPrefix(ref, "id:")
	if strings.HasPrefix(ref, "name:") {
		n := strings.TrimPrefix(ref, "name:")
		for _, s := range gs.Seats {
			for _, p := range s.Battlefield {
				if p != nil && p.Card != nil && cardIs(p.Card, n) {
					return p
				}
			}
		}
		return nil
	}
	if r.inSubRun {
		return r.subIDs[ref]
	}
	return r.ids[ref]
}

func (r *runner) targetMatches(t gameengine.Target, spec string) bool {
	switch {
	case strings.HasPrefix(spec, "seat:"):
		n, _ := strconv.Atoi(strings.TrimPrefix(spec, "seat:"))
		return t.Kind == gameengine.TargetKindSeat && t.Seat == n
	case strings.HasPrefix(spec, "spell:"):
		return t.Kind == gameengine.TargetKindStackItem && t.Stack != nil &&
			strings.EqualFold(stackItemName(t.Stack), strings.TrimPrefix(spec, "spell:"))
	case strings.HasPrefix(spec, "graveyard:"):
		parts := strings.SplitN(spec, ":", 3)
		if len(parts) != 3 || t.Kind != gameengine.TargetKindCard || t.Card == nil {
			return false
		}
		n, _ := strconv.Atoi(parts[1])
		return cardIs(t.Card, parts[2]) && t.Card.Owner == n
	}
	p := r.permFor(spec)
	return p != nil && t.Kind == gameengine.TargetKindPermanent && t.Permanent == p
}

// choiceWords is what the script says for the current move, then the
// board's own choices.
func (r *runner) choiceWords(seat int) []string {
	var out []string
	if r.cur != nil {
		out = append(out, r.cur.Choices...)
	}
	out = append(out, r.board.Choices...)
	return out
}

// phraseFor reports whether a choice phrase mentions the card and word.
func (r *runner) phraseFor(seat int, name, word string) bool {
	for _, w := range r.choiceWords(seat) {
		lw := strings.ToLower(w)
		if strings.Contains(lw, word) && nameIn(name, lw) {
			return true
		}
	}
	return false
}

// trackTokens counts every token that appears on a battlefield.
func (r *runner) trackTokens() {
	if r.inSubRun || r.probe {
		return
	}
	for i, s := range r.gs.Seats {
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || !p.IsToken() || r.seenTokens[p.Card] {
				continue
			}
			r.seenTokens[p.Card] = true
			if r.tokenInit {
				continue
			}
			if r.tokens[i] == nil {
				r.tokens[i] = map[string]int{}
			}
			r.tokens[i][p.Card.DisplayName()]++
		}
	}
}

// sortedKeys is used by reports.
func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func findPtr(cards []*gameengine.Card, c *gameengine.Card) bool {
	for _, x := range cards {
		if x == c {
			return true
		}
	}
	return false
}

func hasActivated(c *gameengine.Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return true
		}
	}
	return false
}

// activateFromHand takes the abilities a card has while in its owner's
// hand: channel, cycling (and landcycling), suspend, transmute, and
// "exile this card from your hand" abilities.
func (r *runner) activateFromHand(m *Move, card *gameengine.Card) error {
	gs := r.gs
	lab := strings.ToLower(m.Ability)
	seat := gs.Seats[m.Seat]
	switch {
	case strings.HasPrefix(lab, "channel"):
		cost, costStr := keywordCost(card, "channel")
		if c, n, ok := gameengine.ChannelManaCost(gs, m.Seat, card); ok {
			cost, costStr = n, c
		}
		r.fundFor(m.Seat, costStr, &gameengine.Card{Name: card.DisplayName(), ManaCostString: costStr}, cost, func(g *gameengine.GameState) error {
			return gameengine.ActivateChannel(g, m.Seat, findIn(g.Seats[m.Seat].Hand, card.DisplayName()), cost)
		}, func(ev *gameengine.Event) bool { return ev.Kind == "channel_activate" })
		err := gameengine.ActivateChannel(gs, m.Seat, card, cost)
		if err == nil {
			r.settle()
		}
		return err
	case strings.Contains(lab, "cycling"):
		_, costStr := keywordCost(card, "cycling")
		r.fundFor(m.Seat, costStr, &gameengine.Card{Name: card.DisplayName(), ManaCostString: costStr}, gameengine.ManaCostOf(&gameengine.Card{ManaCostString: costStr}), func(g *gameengine.GameState) error {
			return gameengine.ActivateCyclingX(g, m.Seat, findIn(g.Seats[m.Seat].Hand, card.DisplayName()), cycleX(m))
		}, func(ev *gameengine.Event) bool { return strings.Contains(ev.Kind, "cycl") })
		err := gameengine.ActivateCyclingX(gs, m.Seat, card, cycleX(m))
		if err == nil {
			r.settle()
		}
		return err
	case strings.HasPrefix(lab, "suspend"):
		n, cost, ok := gameengine.SuspendParams(card)
		if !ok {
			return fmt.Errorf("%s has no suspend", card.DisplayName())
		}
		_, costStr := keywordCost(card, "suspend")
		r.fund(m.Seat, costStr, cost, card)
		if !gameengine.PayGenericCost(gs, seat, cost, "suspend", "suspend", card.DisplayName()) {
			return fmt.Errorf("could not pay suspend")
		}
		gameengine.SuspendCard(gs, m.Seat, card, n)
		return nil
	case strings.HasPrefix(lab, "transmute"):
		err := gameengine.ActivateTransmute(gs, m.Seat, card)
		if err == nil {
			r.settle()
		}
		return err
	case gameengine.HasHandExileAbility(card):
		err := gameengine.ActivateHandExileAbility(gs, m.Seat, card)
		if err == nil {
			r.settle()
		}
		return err
	}
	return gapf("activating %q from hand", m.Ability)
}

// keywordCost finds a keyword's mana cost on a card ("channel", "cycling",
// "suspend"...): the cost's mana value and its string.
// cycleX is the X a cycling move names (-1: the largest affordable).
func cycleX(m *Move) int {
	if m.X != nil && *m.X >= 0 {
		return *m.X
	}
	return -1
}

func keywordCost(c *gameengine.Card, kw string) (int, string) {
	if c == nil || c.AST == nil {
		return 0, ""
	}
	for _, ab := range c.AST.Abilities {
		k, ok := ab.(*gameast.Keyword)
		if !ok || !(strings.EqualFold(k.Name, kw) || kw == "cycling" && strings.HasSuffix(strings.ToLower(k.Name), "cycling")) {
			continue
		}
		for _, a := range k.Args {
			if str, ok := a.(string); ok && strings.Contains(str, "{") {
				return gameengine.ManaCostOf(&gameengine.Card{ManaCostString: str}), str
			}
		}
	}
	return 0, ""
}

func names(cards []*gameengine.Card) []string {
	var out []string
	for _, c := range cards {
		if c != nil {
			out = append(out, c.DisplayName())
		}
	}
	return out
}

func newRunner(b *Board, src *CardSource) *runner {
	return &runner{reservePidx: -1, board: b, src: src, ids: map[string]*gameengine.Permanent{},
		tokens: map[int]map[string]int{}, seenTokens: map[*gameengine.Card]bool{},
		blockMade: map[*Move]bool{}, attackMade: map[*Move]map[string]bool{}, attackChecked: map[*Move]bool{}, stopAt: -1, funded: map[int]int{}}
}

type stopHere struct{}

// replayTo replays the board in a fresh runner and stops it just before
// move idx (idx < 0: plays to the check point). It returns nil when the
// replay never got there.
func (r *runner) replayTo(idx int) (pr *runner) {
	pr = newRunner(r.board, r.src)
	pr.probe, pr.stopAt = true, idx
	for k, v := range r.funded {
		pr.funded[k] = v
	}
	if pr.setupGame() != nil || pr.schedule() != nil {
		return nil
	}
	target, err := pr.checkPoint()
	if err != nil {
		return nil
	}
	stopped := false
	func() {
		defer func() {
			if x := recover(); x != nil {
				if _, ok := x.(stopHere); ok {
					stopped = true
					return
				}
				pr = nil
			}
		}()
		pr.play(target)
	}()
	if pr == nil || (idx >= 0 && !stopped) {
		return nil
	}
	return pr
}

// scriptTargets turns a move's targets into engine targets, or nil (the
// engine then asks the hat) when one of them can't be found.
func (r *runner) scriptTargets(g *gameengine.GameState, m *Move) []gameengine.Target {
	if len(m.Targets) == 0 {
		return nil
	}
	var out []gameengine.Target
	for _, spec := range m.Targets {
		t, ok := r.targetFor(g, spec)
		if !ok {
			return nil
		}
		out = append(out, t)
	}
	r.curTarget = len(m.Targets)
	return out
}

func (r *runner) targetFor(g *gameengine.GameState, spec string) (gameengine.Target, bool) {
	switch {
	case strings.HasPrefix(spec, "seat:"):
		n, err := strconv.Atoi(strings.TrimPrefix(spec, "seat:"))
		return gameengine.Target{Kind: gameengine.TargetKindSeat, Seat: n}, err == nil
	case strings.HasPrefix(spec, "spell:"):
		for i := len(g.Stack) - 1; i >= 0; i-- {
			if it := g.Stack[i]; it != nil && strings.EqualFold(stackItemName(it), strings.TrimPrefix(spec, "spell:")) {
				return gameengine.Target{Kind: gameengine.TargetKindStackItem, Stack: it, Seat: -1}, true
			}
		}
		return gameengine.Target{}, false
	case strings.HasPrefix(spec, "graveyard:"):
		parts := strings.SplitN(spec, ":", 3)
		if len(parts) != 3 {
			return gameengine.Target{}, false
		}
		n, _ := strconv.Atoi(parts[1])
		if n < 0 || n >= len(g.Seats) {
			return gameengine.Target{}, false
		}
		if c := findIn(g.Seats[n].Graveyard, parts[2]); c != nil {
			return gameengine.Target{Kind: gameengine.TargetKindCard, Card: c, Zone: "graveyard", Seat: n}, true
		}
		return gameengine.Target{}, false
	}
	if p := r.permFor(spec); p != nil {
		return gameengine.Target{Kind: gameengine.TargetKindPermanent, Permanent: p, Seat: p.Controller}, true
	}
	return gameengine.Target{}, false
}
