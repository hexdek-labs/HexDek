package masgames

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/tournament"
)

// Recorder writes one game in the benchmark's recording format
// (docs/games.md of github.com/wylieconlon/mas-benchmark). Fields HexDek
// cannot say are left out, never guessed: could_respond is not recorded,
// nor equip entries of main_end. The recorder only reads the game.
type Recorder struct {
	lines []map[string]interface{}
	casts int
	notes []string

	nextID  int
	permID  map[*gameengine.Permanent]int
	permOf  map[int]*gameengine.Permanent
	spellID map[*gameengine.Card]int
	live    map[*gameengine.Permanent]bool

	// combat
	combatState   []map[string]interface{}
	couldAttack   []map[string]interface{}
	attackPending bool
	pendingCast   map[string]interface{}
	pendingWhy    map[string]leaveWhy // by card name
	lastHit       map[int]leaveWhy    // last damage / life loss to a seat
	Probe         map[string]map[string]int
	steps         map[string]int
}

type leaveWhy struct {
	why    string
	byName string
	bySeat int
}

func NewRecorder() *Recorder {
	return &Recorder{permID: map[*gameengine.Permanent]int{}, permOf: map[int]*gameengine.Permanent{},
		spellID: map[*gameengine.Card]int{}, live: map[*gameengine.Permanent]bool{}, pendingWhy: map[string]leaveWhy{}, lastHit: map[int]leaveWhy{},
		Probe: map[string]map[string]int{}, steps: map[string]int{}}
}

func (r *Recorder) Note(s string) { r.notes = append(r.notes, s) }

func (r *Recorder) add(m map[string]interface{}) { r.lines = append(r.lines, m) }

func (r *Recorder) id(p *gameengine.Permanent) int {
	if p == nil {
		return 0
	}
	if v, ok := r.permID[p]; ok {
		return v
	}
	r.nextID++
	r.permID[p] = r.nextID
	r.permOf[r.nextID] = p
	r.live[p] = true
	return r.nextID
}

func frontName(n string) string {
	if i := strings.Index(n, " // "); i > 0 {
		return n[:i]
	}
	return n
}

func cardName(c *gameengine.Card) string {
	if c == nil {
		return ""
	}
	return frontName(c.DisplayName())
}

var stateKeywords = []string{"flying", "reach", "menace", "trample", "deathtouch", "indestructible", "hexproof", "double strike", "infect"}

func (r *Recorder) board(gs *gameengine.GameState, seat int) []map[string]interface{} {
	out := []map[string]interface{}{}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut {
			continue
		}
		e := map[string]interface{}{"id": r.id(p), "name": cardName(p.Card), "tapped": p.Tapped}
		if gs.IsCreatureOf(p) {
			e["power"], e["toughness"] = gs.PowerOf(p), gs.ToughnessOf(p)
		}
		var kws []string
		for _, k := range stateKeywords {
			if gs.HasKeywordOf(p, k) {
				kws = append(kws, k)
			}
		}
		if gs.HasKeywordOf(p, "unblockable") {
			kws = append(kws, "can't be blocked")
		}
		if len(kws) > 0 {
			e["keywords"] = kws
		}
		out = append(out, e)
	}
	return out
}

func (r *Recorder) state(gs *gameengine.GameState) []map[string]interface{} {
	out := []map[string]interface{}{}
	for i, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		hand := []string{}
		for _, c := range s.Hand {
			if c != nil {
				hand = append(hand, cardName(c))
			}
		}
		out = append(out, map[string]interface{}{"seat": i, "life": s.Life, "hand": hand, "library": len(s.Library), "board": r.board(gs, i)})
	}
	return out
}

// Start writes the game line.
func (r *Recorder) Start(gs *gameengine.GameState, table string, seed int64, opt Options, commanders [][]string) {
	players := []map[string]interface{}{}
	for i, c := range commanders {
		names := []string{}
		for _, n := range c {
			names = append(names, frontName(n))
		}
		players = append(players, map[string]interface{}{"seat": i, "commanders": names})
	}
	r.add(map[string]interface{}{"e": "game", "engine": "hexdek", "setting": opt.Setting, "version": opt.Version,
		"table": table, "seed": seed, "players": players})
	gs.StepHook = r.combatStep
}

// TurnStart writes a turn line.
func (r *Recorder) TurnStart(gs *gameengine.GameState, n int, extra bool) {
	r.add(map[string]interface{}{"e": "turn", "n": n, "seat": gs.Active, "extra": extra, "state": r.state(gs)})
}

// Step runs at each turn-step boundary (tournament.TakeTurnWithHook).
func (r *Recorder) Step(gs *gameengine.GameState) {
	switch gs.Phase + "/" + gs.Step {
	case "combat/end_of_combat":
		r.flushAttack(gs)
	case "main/postcombat_main":
		playable := []map[string]interface{}{}
		for _, p := range tournament.PlayableNow(gs, gs.Active) {
			e := map[string]interface{}{"name": p.Name, "kind": p.Kind}
			if p.X {
				e["x"] = true
			}
			if p.From != "" {
				e["from"] = p.From
			}
			playable = append(playable, e)
		}
		r.add(map[string]interface{}{"e": "main_end", "seat": gs.Active, "playable": playable})
	}
}

// combatStep is gs.StepHook: begin of combat, after attackers, after
// blockers.
func (r *Recorder) combatStep(gs *gameengine.GameState) {
	switch gs.Step {
	case "begin_of_combat":
		r.flushAttack(gs)
		r.combatState = r.state(gs)
		r.couldAttack = nil
		opps := gs.LivingOpponents(gs.Active)
		for _, p := range gameengine.LegalAttackerPool(gs, gs.Active) {
			r.couldAttack = append(r.couldAttack, map[string]interface{}{"id": r.id(p), "to": opps})
		}
		r.attackPending = true
	case "declare_attackers":
		r.emitAttack(gs)
	case "declare_blockers":
		r.emitBlocks(gs)
	}
}

func (r *Recorder) attackers(gs *gameengine.GameState) []map[string]interface{} {
	out := []map[string]interface{}{}
	for _, p := range gs.Seats[gs.Active].Battlefield {
		if p == nil || !p.IsAttacking() {
			continue
		}
		e := map[string]interface{}{"id": r.id(p), "name": cardName(p.Card), "power": gs.PowerOf(p), "toughness": gs.ToughnessOf(p)}
		if d, ok := gameengine.AttackerDefender(p); ok {
			e["to"] = d
		}
		out = append(out, e)
	}
	return out
}

func (r *Recorder) emitAttack(gs *gameengine.GameState) {
	if !r.attackPending {
		return
	}
	r.attackPending = false
	ca := r.couldAttack
	if ca == nil {
		ca = []map[string]interface{}{}
	}
	r.add(map[string]interface{}{"e": "attack", "seat": gs.Active, "attackers": r.attackers(gs), "could_attack": ca, "state": r.combatState})
}

// flushAttack writes the attack line of a combat in which nothing
// attacked.
func (r *Recorder) flushAttack(gs *gameengine.GameState) {
	if r.attackPending {
		r.emitAttack(gs)
	}
}

func (r *Recorder) emitBlocks(gs *gameengine.GameState) {
	bySeat := map[int][]*gameengine.Permanent{}
	for _, p := range gs.Seats[gs.Active].Battlefield {
		if p != nil && p.IsAttacking() {
			if d, ok := gameengine.AttackerDefender(p); ok {
				bySeat[d] = append(bySeat[d], p)
			}
		}
	}
	seats := make([]int, 0, len(bySeat))
	for s := range bySeat {
		seats = append(seats, s)
	}
	sort.Ints(seats)
	for _, d := range seats {
		atks := bySeat[d]
		blocks := []map[string]interface{}{}
		for _, a := range atks {
			for _, bp := range gs.CombatBlocks {
				if bp.Attacker == a {
					blocks = append(blocks, map[string]interface{}{"blocker": r.id(bp.Blocker), "attacker": r.id(a)})
				}
			}
		}
		could := []map[string]interface{}{}
		if d >= 0 && d < len(gs.Seats) && gs.Seats[d] != nil {
			for _, b := range gs.Seats[d].Battlefield {
				if b == nil || b.PhasedOut || !gs.IsCreatureOf(b) || (b.Tapped && !b.IsBlocking()) {
					continue
				}
				var can []int
				for _, a := range atks {
					if gameengine.CanBlockGS(gs, a, b) {
						can = append(can, r.id(a))
					}
				}
				if len(can) > 0 {
					could = append(could, map[string]interface{}{"id": r.id(b), "name": cardName(b.Card),
						"power": gs.PowerOf(b), "toughness": gs.ToughnessOf(b), "attackers": can})
				}
			}
		}
		r.add(map[string]interface{}{"e": "block", "seat": d, "blocks": blocks, "could_block": could})
	}
}

// findPerm finds a live permanent by name on a seat's battlefield (the
// most recent one).
func findPerm(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	bf := gs.Seats[seat].Battlefield
	for i := len(bf) - 1; i >= 0; i-- {
		if p := bf[i]; p != nil && p.Card != nil && (p.Card.DisplayName() == name || cardName(p.Card) == name) {
			return p
		}
	}
	return nil
}

func targetsOf(r *Recorder, gs *gameengine.GameState, ts []gameengine.Target) []map[string]interface{} {
	out := []map[string]interface{}{}
	for _, t := range ts {
		switch t.Kind {
		case gameengine.TargetKindSeat:
			out = append(out, map[string]interface{}{"player": t.Seat})
		case gameengine.TargetKindPermanent:
			if t.Permanent != nil && t.Permanent.Card != nil {
				out = append(out, map[string]interface{}{"id": r.id(t.Permanent), "name": cardName(t.Permanent.Card), "seat": t.Permanent.Controller})
			}
		case gameengine.TargetKindStackItem:
			if t.Stack != nil && t.Stack.Card != nil {
				out = append(out, map[string]interface{}{"id": r.spell(t.Stack.Card), "name": cardName(t.Stack.Card), "seat": t.Stack.Controller})
			}
		}
	}
	return out
}

func (r *Recorder) spell(c *gameengine.Card) int {
	if v, ok := r.spellID[c]; ok {
		return v
	}
	r.nextID++
	r.spellID[c] = r.nextID
	return r.nextID
}

var fromZone = map[string]string{"hand": "hand", "command_zone": "command", "command": "command", "graveyard": "graveyard", "exile": "exile", "library": "library"}

// OnEvent is gs.EventTap.
func (r *Recorder) OnEvent(gs *gameengine.GameState, ev *gameengine.Event) {
	if ev == nil {
		return
	}
	d := ev.Details
	str := func(k string) string { s, _ := d[k].(string); return s }
	switch ev.Kind {
	case "play_land":
		e := map[string]interface{}{"e": "land", "seat": ev.Seat, "name": frontName(ev.Source)}
		if p := findPerm(gs, ev.Seat, ev.Source); p != nil {
			e["id"] = r.id(p)
		}
		r.add(e)
	case "cast":
		r.casts++
		r.pendingCast = map[string]interface{}{"e": "cast", "seat": ev.Seat, "name": frontName(ev.Source)}
		if z := fromZone[str("from_zone")]; z != "" {
			r.pendingCast["from"] = z
		} else {
			r.pendingCast["from"] = "hand"
		}
		if x, ok := d["chosen_x"].(int); ok {
			r.pendingCast["_x"] = x
		}
	case "stack_push":
		if len(gs.Stack) == 0 {
			return
		}
		it := gs.Stack[len(gs.Stack)-1]
		if r.pendingCast != nil && it.Card != nil && it.Kind != "triggered" && it.Kind != "activated" && it.Source == nil &&
			frontName(it.Card.DisplayName()) == r.pendingCast["name"] {
			e := r.pendingCast
			r.pendingCast = nil
			e["id"] = r.spell(it.Card)
			if x, ok := e["_x"].(int); ok && strings.Contains(strings.ToUpper(it.Card.ManaCostString), "{X}") {
				e["x"] = x
			}
			delete(e, "_x")
			e["targets"] = targetsOf(r, gs, it.Targets)
			r.add(e)
		} else if it.Kind == "activated" && it.Source != nil && it.Source.Card != nil {
			e := map[string]interface{}{"e": "activate", "seat": it.Controller, "id": r.id(it.Source), "name": cardName(it.Source.Card),
				"targets": targetsOf(r, gs, it.Targets)}
			if isEquip(it) {
				e["equip"] = true
			}
			r.add(e)
		}
	case "stack_resolve":
		if c, _ := d["countered"].(bool); c && len(gs.Stack) > 0 {
			it := gs.Stack[len(gs.Stack)-1]
			if it.Card != nil && it.Source == nil {
				r.add(map[string]interface{}{"e": "countered", "id": r.spell(it.Card), "name": cardName(it.Card)})
			}
		}
	case "damage":
		e := map[string]interface{}{"e": "damage", "seat": ev.Seat, "name": frontName(ev.Source), "amount": ev.Amount}
		if p := findPerm(gs, ev.Seat, ev.Source); p != nil {
			e["id"] = r.id(p)
		}
		comb, _ := d["combat"].(bool)
		e["combat"] = comb
		if tc := str("target_card"); tc != "" {
			to := map[string]interface{}{"name": frontName(tc)}
			if ev.Target >= 0 {
				to["seat"] = ev.Target
				if p := findPerm(gs, ev.Target, tc); p != nil {
					to["id"] = r.id(p)
				}
			}
			e["to"] = to
		} else if ev.Target >= 0 {
			e["to"] = map[string]interface{}{"player": ev.Target}
			r.lastHit[ev.Target] = leaveWhy{byName: frontName(ev.Source), bySeat: ev.Seat}
		}
		r.add(e)
	case "lose_life":
		if ev.Target >= 0 && ev.Amount > 0 {
			r.add(map[string]interface{}{"e": "life", "seat": ev.Target, "amount": -ev.Amount, "name": frontName(ev.Source), "by_seat": ev.Seat})
			r.lastHit[ev.Target] = leaveWhy{byName: frontName(ev.Source), bySeat: ev.Seat}
		}
	case "gain_life":
		seat := ev.Target
		if seat < 0 {
			seat = ev.Seat
		}
		if ev.Amount > 0 {
			r.add(map[string]interface{}{"e": "life", "seat": seat, "amount": ev.Amount, "name": frontName(ev.Source), "by_seat": ev.Seat})
		}
	case "destroy":
		r.pendingWhy[str("target_card")] = leaveWhy{why: whyOf(str("reason")), byName: frontName(ev.Source), bySeat: ev.Seat}
	case "sacrifice":
		r.pendingWhy[str("target_card")] = leaveWhy{why: "sacrifice", byName: frontName(ev.Source), bySeat: ev.Seat}
	case "exile":
		r.pendingWhy[str("target_card")] = leaveWhy{why: "exile", byName: frontName(ev.Source), bySeat: ev.Seat}
	case "bounce":
		r.pendingWhy[str("target_card")] = leaveWhy{why: "bounce", byName: frontName(ev.Source), bySeat: ev.Seat}
	case "sba_704_5g":
		r.pendingWhy[str("card")] = leaveWhy{why: "damage", bySeat: -1}
	case "sba_704_5f":
		r.pendingWhy[str("card")] = leaveWhy{why: "toughness", bySeat: -1}
	case "zone_change":
		if str("from_zone") != "battlefield" {
			return
		}
		ctrl := ev.Seat
		if c, ok := d["controller"].(int); ok {
			ctrl = c
		}
		e := map[string]interface{}{"e": "leave", "name": frontName(ev.Source), "seat": ctrl, "to": str("to_zone")}
		// the permanent that just left: a live one of that name no
		// longer on the battlefield
		if p := r.goneLive(gs, ev.Source, ctrl, true); p != nil {
			e["id"] = r.permID[p]
			e["token"] = p.IsToken()
			delete(r.live, p)
		} else if p := r.goneLive(gs, ev.Source, ctrl, false); p != nil {
			// its controller changed since it was seen
			e["id"] = r.permID[p]
			e["token"] = p.IsToken()
			delete(r.live, p)
		}
		if w, ok := r.pendingWhy[ev.Source]; ok {
			e["why"] = w.why
			if w.byName != "" {
				e["by_name"] = w.byName
			}
			if w.bySeat >= 0 {
				e["by_seat"] = w.bySeat
			}
			delete(r.pendingWhy, ev.Source)
		} else {
			e["why"] = "other"
		}
		r.add(e)
	case "sba_cycle_complete":
		r.reconcileLeaves(gs)
	case "discard":
		why := "effect"
		switch rs := str("reason"); {
		case strings.Contains(rs, "hand_size") || strings.Contains(rs, "cleanup"):
			why = "hand size"
		case strings.Contains(rs, "cost"):
			why = "cost"
		}
		r.add(map[string]interface{}{"e": "discard", "seat": ev.Seat, "name": frontName(ev.Source), "why": why})
	case "seat_eliminated":
		why := "card"
		switch lc := str("loss_category"); {
		case strings.Contains(lc, "life"):
			why = "life"
		case strings.Contains(lc, "commander"):
			why = "commander damage"
		case strings.Contains(lc, "poison"):
			why = "poison"
		case strings.Contains(lc, "library") || strings.Contains(lc, "draw"):
			why = "library"
		}
		e := map[string]interface{}{"e": "lose", "seat": ev.Seat, "why": why}
		if ev.Seat >= 0 && ev.Seat < len(gs.Seats) && gs.Seats[ev.Seat] != nil {
			e["life"] = gs.Seats[ev.Seat].Life
		}
		if n := str("loss_source_card"); n != "" {
			e["by_name"] = frontName(n)
			for si := range gs.Seats {
				if p := findPerm(gs, si, n); p != nil {
					e["by_seat"] = p.Controller
					break
				}
			}
		} else if why == "life" {
			// the last damage or life loss dealt to this player
			if h, ok := r.lastHit[ev.Seat]; ok {
				e["by_name"] = h.byName
				if h.bySeat >= 0 {
					e["by_seat"] = h.bySeat
				}
			}
		}
		r.add(e)
	}
}

func whyOf(reason string) string {
	switch {
	case strings.Contains(reason, "lethal") || strings.Contains(reason, "damage"):
		return "damage"
	case strings.Contains(reason, "toughness"):
		return "toughness"
	}
	return "destroy"
}

func isEquip(it *gameengine.StackItem) bool {
	if it.Source == nil || it.Source.Card == nil || it.Source.Card.AST == nil {
		return false
	}
	abs := it.Source.Card.AST.Abilities
	if it.AbilityIdx < 0 || it.AbilityIdx >= len(abs) {
		return false
	}
	if a, ok := abs[it.AbilityIdx].(*gameast.Activated); ok {
		return strings.HasPrefix(strings.ToLower(strings.TrimSpace(a.Raw)), "equip")
	}
	return false
}

// goneLive is a seen permanent named name that is no longer on the
// battlefield, controlled by ctrl when sameCtrl; the lowest id wins.
func (r *Recorder) goneLive(gs *gameengine.GameState, name string, ctrl int, sameCtrl bool) *gameengine.Permanent {
	var best *gameengine.Permanent
	for p := range r.live {
		if p.Card == nil || p.Card.DisplayName() != name || (sameCtrl && p.Controller != ctrl) || onBattlefield(gs, p) {
			continue
		}
		if best == nil || r.permID[p] < r.permID[best] {
			best = p
		}
	}
	return best
}

// reconcileLeaves records a leave for each seen permanent that is gone
// without one. A token that dies emits no zone_change (it ceases to
// exist), so without this the scorer saw a 1/1 token block and kill a
// creature and survive, and counted the attack as lost for nothing.
func (r *Recorder) reconcileLeaves(gs *gameengine.GameState) {
	var gone []*gameengine.Permanent
	for p := range r.live {
		if !onBattlefield(gs, p) {
			gone = append(gone, p)
		}
	}
	sort.Slice(gone, func(i, j int) bool { return r.permID[gone[i]] < r.permID[gone[j]] })
	for _, p := range gone {
		name := ""
		if p.Card != nil {
			name = p.Card.DisplayName()
		}
		e := map[string]interface{}{"e": "leave", "name": frontName(name), "seat": p.Controller, "id": r.permID[p], "token": p.IsToken(), "to": "graveyard", "why": "other"}
		if w, ok := r.pendingWhy[name]; ok {
			e["why"] = w.why
			switch w.why {
			case "exile":
				e["to"] = "exile"
			case "bounce":
				e["to"] = "hand"
			}
			if w.byName != "" {
				e["by_name"] = w.byName
			}
			if w.bySeat >= 0 {
				e["by_seat"] = w.bySeat
			}
			delete(r.pendingWhy, name)
		}
		delete(r.live, p)
		r.add(e)
	}
}

func onBattlefield(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

// Finish writes the end line.
func (r *Recorder) Finish(gs *gameengine.GameState, res Result) {
	r.flushAttack(gs)
	var w interface{}
	if res.Winner >= 0 {
		w = res.Winner
	}
	r.add(map[string]interface{}{"e": "end", "end": res.End, "winner": w})
}

// Write writes the recording as JSON lines.
func (r *Recorder) Write(w io.Writer) error {
	enc := json.NewEncoder(w)
	for _, l := range r.lines {
		if err := enc.Encode(l); err != nil {
			return err
		}
	}
	return nil
}

// ProbeReport is kept for the --probe flag.
func (r *Recorder) ProbeReport() string {
	return fmt.Sprintf("%d lines, notes: %v\n", len(r.lines), r.notes)
}

// Notes are the recorder's notes (deck errors, crashes).
func (r *Recorder) Notes() []string { return r.notes }
