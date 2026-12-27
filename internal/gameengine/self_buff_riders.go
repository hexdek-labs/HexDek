package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// self_buff_riders.go — "this creature gets +X/+Y <rider>".
//
// The exporter files "this creature gets +2/+2 for each Aura attached to
// it" (Kor Spiritdancer) and "this creature gets +1/+1 as long as you
// control a Swamp" (Sedge Sliver) as a self_buff node whose args carry only
// the per-step P/T, with the rider left in the raw text and no Condition.
// registerSelfBuffStatic therefore applied the bonus flat and always on:
// Kor Spiritdancer dealt 2 combat damage wearing no Aura (tape r18 g1702)
// and only +2 wearing two (tape r19 g1802), Knight of the Reliquary was a
// flat +1/+1 whatever its controller's graveyard held, Unchained Berserker
// had +2/+0 when not attacking. 169 self_buff nodes in the prod export; 120
// carry a rider.
//
// parsePTRider is the reusable part: it reads a "for each <count>" or
// "as long as <condition>" rider into a live multiplier or condition, read
// on every layer pass so the bonus follows the board. A rider it does not
// understand returns ok=false and the caller keeps its old behaviour, so
// this only ever changes cards whose rider it can answer.
//
// Counts and conditions read printed card data (types, subtypes, colours,
// counters, attachments), never layer-computed characteristics: they run
// inside layer evaluation, and asking the layer system from there would
// recurse (same convention as anthem_riders.go).

// ptRider is a parsed rider. Exactly one of mult, cond, gate is set.
type ptRider struct {
	mult func(gs *GameState, src *Permanent) int
	cond func(gs *GameState, src *Permanent) bool
	// gate is a structured condition the r178 static gate answers.
	gate *gameast.Condition
}

var selfBuffHeadRE = regexp.MustCompile(`^(?:this creature|this permanent|~) gets [+-]\d+/[+-]\d+ (.+)$`)

// selfBuffRiderText returns the rider of a self_buff raw sentence, or "".
func selfBuffRiderText(raw string) string {
	r := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if m := selfBuffHeadRE.FindStringSubmatch(r); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// parsePTRider reads a "for each ..." or "as long as ..." rider for a
// static on src. ok=false means the rider is not understood (or is a
// one-shot "until end of turn" shape a static must not model).
func parsePTRider(gs *GameState, src *Permanent, rider string) (ptRider, bool) {
	rider = strings.TrimSpace(rider)
	if strings.Contains(rider, "until end of turn") || strings.Contains(rider, " and has ") ||
		strings.Contains(rider, " and gains ") {
		return ptRider{}, false
	}
	if clause, ok := strings.CutPrefix(rider, "for each "); ok {
		if mult := ptRiderCount(gs, src, clause); mult != nil {
			return ptRider{mult: mult}, true
		}
		return ptRider{}, false
	}
	if clause, ok := strings.CutPrefix(rider, "as long as "); ok {
		if cond := ptRiderCond(clause); cond != nil {
			return ptRider{cond: cond}, true
		}
		// "another" must exclude the source; the structured you_control
		// arm counts it, so never hand an "another" clause to it.
		if strings.Contains(clause, "another") {
			return ptRider{}, false
		}
		if gate := reparseRawCondition(&gameast.Condition{Kind: "if", Args: []interface{}{clause}}); gate != nil {
			if gate.Kind == "card_count_zone" {
				// Parses the count as 0 for "four or more creature cards";
				// a gate that always passes is no gate.
				return ptRider{}, false
			}
			return ptRider{gate: gate}, true
		}
	}
	return ptRider{}, false
}

var ptNumberWords = map[string]int{
	"no": 0, "zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6,
	"seven": 7, "eight": 8, "nine": 9, "ten": 10, "twenty": 20,
}

func ptNumber(w string) (int, bool) {
	if n, ok := ptNumberWords[w]; ok {
		return n, true
	}
	n, err := strconv.Atoi(w)
	return n, err == nil
}

// ptTypeMatch reports whether p has the card type or subtype word (a
// changeling creature has every creature type). Phased-out permanents are
// treated as though they don't exist.
func ptTypeMatch(p *Permanent, word string) bool {
	if p == nil || p.Card == nil || p.PhasedOut {
		return false
	}
	word = singularType(word)
	if permHasSubtypeLoose(p, word) {
		return true
	}
	return isCreatureTypeWord(word) && p.IsCreature() && permIsChangeling(p)
}

func ptCountSeats(gs *GameState, seats []int, pred func(*Permanent) bool) int {
	n := 0
	for _, s := range seats {
		if s < 0 || s >= len(gs.Seats) || gs.Seats[s] == nil {
			continue
		}
		for _, p := range gs.Seats[s].Battlefield {
			if p != nil && !p.PhasedOut && pred(p) {
				n++
			}
		}
	}
	return n
}

func ptAllSeats(gs *GameState) []int {
	out := make([]int, len(gs.Seats))
	for i := range gs.Seats {
		out[i] = i
	}
	return out
}

var (
	ptAttachedRE    = regexp.MustCompile(`^(aura|equipment|aura and equipment) attached to (?:it|this creature|~)$`)
	ptOtherYoursRE  = regexp.MustCompile(`^other ([a-z]+) you control$`)
	ptOnBattleRE    = regexp.MustCompile(`^(other )?([a-z]+) on the battlefield$`)
	ptOppControlRE  = regexp.MustCompile(`^([a-z]+) your opponents control$`)
	ptAndOrYoursRE  = regexp.MustCompile(`^([a-z]+) and/or ([a-z]+) you control$`)
	ptNamedSelfRE   = regexp.MustCompile(`^other creature (?:on the battlefield named ~|named ~ you control|you control named ~)$`)
	ptOppGYTypeRE   = regexp.MustCompile(`^([a-z]+) card in your opponents' graveyards$`)
	ptHandRE        = regexp.MustCompile(`^card in your hand$`)
	ptLostPlayersRE = regexp.MustCompile(`^player who has lost the game$`)
)

// ptRiderCount returns the multiplier for "for each <clause>", or nil.
func ptRiderCount(gs *GameState, src *Permanent, clause string) func(*GameState, *Permanent) int {
	clause = strings.TrimSpace(clause)
	if m := ptAttachedRE.FindStringSubmatch(clause); m != nil {
		aura, equip := m[1] != "equipment", m[1] != "aura"
		return func(gs *GameState, src *Permanent) int {
			n := 0
			for _, s := range gs.Seats {
				if s == nil {
					continue
				}
				for _, p := range s.Battlefield {
					if p == nil || p.AttachedTo != src || p.PhasedOut {
						continue
					}
					if (aura && permHasSubtypeLoose(p, "aura")) || (equip && permHasSubtypeLoose(p, "equipment")) {
						n++
					}
				}
			}
			return n
		}
	}
	if m := ptOtherYoursRE.FindStringSubmatch(clause); m != nil {
		w := m[1]
		return func(gs *GameState, src *Permanent) int {
			return ptCountSeats(gs, []int{src.Controller}, func(p *Permanent) bool { return p != src && ptTypeMatch(p, w) })
		}
	}
	if m := ptOnBattleRE.FindStringSubmatch(clause); m != nil {
		other, w := m[1] != "", m[2]
		return func(gs *GameState, src *Permanent) int {
			return ptCountSeats(gs, ptAllSeats(gs), func(p *Permanent) bool { return !(other && p == src) && ptTypeMatch(p, w) })
		}
	}
	if m := ptOppControlRE.FindStringSubmatch(clause); m != nil {
		w := m[1]
		return func(gs *GameState, src *Permanent) int {
			return ptCountSeats(gs, gs.OpponentsOf(src.Controller), func(p *Permanent) bool { return ptTypeMatch(p, w) })
		}
	}
	if m := ptAndOrYoursRE.FindStringSubmatch(clause); m != nil {
		a, b := m[1], m[2]
		return func(gs *GameState, src *Permanent) int {
			return ptCountSeats(gs, []int{src.Controller}, func(p *Permanent) bool { return ptTypeMatch(p, a) || ptTypeMatch(p, b) })
		}
	}
	if ptNamedSelfRE.MatchString(clause) {
		onBattlefield := strings.Contains(clause, "on the battlefield")
		return func(gs *GameState, src *Permanent) int {
			seats := []int{src.Controller}
			if onBattlefield {
				seats = ptAllSeats(gs)
			}
			return ptCountSeats(gs, seats, func(p *Permanent) bool {
				return p != src && p.IsCreature() && p.Card.DisplayName() == src.Card.DisplayName()
			})
		}
	}
	if m := ptOppGYTypeRE.FindStringSubmatch(clause); m != nil {
		w := m[1]
		return func(gs *GameState, src *Permanent) int {
			n := 0
			for _, o := range gs.OpponentsOf(src.Controller) {
				n += forEachCountGraveyard(gs, o, w)
			}
			return n
		}
	}
	if ptHandRE.MatchString(clause) {
		return func(gs *GameState, src *Permanent) int { return handSize(gs, src.Controller) }
	}
	if ptLostPlayersRE.MatchString(clause) {
		return func(gs *GameState, _ *Permanent) int {
			n := 0
			for _, s := range gs.Seats {
				if s != nil && s.Lost {
					n++
				}
			}
			return n
		}
	}
	// Counters on the source, "<type> card(s) in your graveyard", "<type>
	// you control": the shared for-each counter. Probe it once here — its
	// ok flag depends only on the clause shape.
	if _, ok := forEachIterationCount(gs, src, clause); ok {
		return func(gs *GameState, src *Permanent) int {
			n, _ := forEachIterationCount(gs, src, clause)
			return n
		}
	}
	return nil
}

var (
	ptHasCountersRE  = regexp.MustCompile(`^it has ([a-z0-9]+) or more ([a-z0-9+/\-]+) counters on it$`)
	ptPlayerCtrlRE   = regexp.MustCompile(`^(an opponent|no opponent|any player) controls (?:a|an) (.+)$`)
	ptAnotherRE      = regexp.MustCompile(`^you control another (.+)$`)
	ptGYThereIsRE    = regexp.MustCompile(`^there(?:'s| is) an? ([a-z]+) card in your graveyard$`)
	ptGYThereAreRE   = regexp.MustCompile(`^there are ([a-z0-9]+) or more ([a-z]+) cards in your graveyard$`)
	ptOppGYCountRE   = regexp.MustCompile(`^an opponent has ([a-z0-9]+) or more cards in their graveyard$`)
	ptOppLifeRE      = regexp.MustCompile(`^an opponent has ([a-z0-9]+) or less life$`)
	ptHandFewerRE    = regexp.MustCompile(`^you have ([a-z0-9]+) or fewer cards in hand$`)
	ptDrawnRE        = regexp.MustCompile(`^you've drawn ([a-z0-9]+) or more cards this turn$`)
	ptLibraryFewerRE = regexp.MustCompile(`^a library has ([a-z0-9]+) or fewer cards in it$`)
)

// ptRiderCond returns a live condition for "as long as <clause>", or nil.
func ptRiderCond(clause string) func(*GameState, *Permanent) bool {
	clause = strings.TrimSpace(clause)
	switch clause {
	case "it's untapped":
		return func(_ *GameState, src *Permanent) bool { return !src.Tapped }
	case "it's tapped":
		return func(_ *GameState, src *Permanent) bool { return src.Tapped }
	case "it's attacking":
		return func(_ *GameState, src *Permanent) bool { return src.IsAttacking() }
	case "it's blocking":
		return func(_ *GameState, src *Permanent) bool { return src.IsBlocking() }
	case "it isn't attacking or blocking", "it's not attacking or blocking":
		return func(_ *GameState, src *Permanent) bool { return !src.IsAttacking() && !src.IsBlocking() }
	case "there are no cards in your graveyard":
		return func(gs *GameState, src *Permanent) bool { return graveSize(gs, src.Controller) == 0 }
	case "an opponent has no cards in hand":
		return func(gs *GameState, src *Permanent) bool {
			for _, o := range gs.OpponentsOf(src.Controller) {
				if gs.Seats[o] != nil && !gs.Seats[o].Lost && len(gs.Seats[o].Hand) == 0 {
					return true
				}
			}
			return false
		}
	case "you control no untapped lands":
		return func(gs *GameState, src *Permanent) bool {
			return ptCountSeats(gs, []int{src.Controller}, func(p *Permanent) bool { return p.IsLand() && !p.Tapped }) == 0
		}
	case "you have the city's blessing":
		return func(gs *GameState, src *Permanent) bool { return HasCitysBlessing(gs, src.Controller) }
	}
	if m := ptHasCountersRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		kind := m[2]
		return func(_ *GameState, src *Permanent) bool { return forEachCounterTotal(src, kind) >= n }
	}
	if m := ptAnotherRE.FindStringSubmatch(clause); m != nil {
		match, ok := parseControlMatcher(m[1])
		if !ok {
			return nil
		}
		return func(gs *GameState, src *Permanent) bool {
			return ptCountSeats(gs, []int{src.Controller}, func(p *Permanent) bool { return p != src && match(gs, p) }) > 0
		}
	}
	if m := ptPlayerCtrlRE.FindStringSubmatch(clause); m != nil {
		match, ok := parseControlMatcher(m[2])
		if !ok || strings.Contains(m[2], "nontoken") || strings.Contains(m[2], "nonbasic") {
			return nil
		}
		who := m[1]
		return func(gs *GameState, src *Permanent) bool {
			seats := gs.OpponentsOf(src.Controller)
			if who == "any player" {
				seats = ptAllSeats(gs)
			}
			n := ptCountSeats(gs, seats, func(p *Permanent) bool { return match(gs, p) })
			if who == "no opponent" {
				return n == 0
			}
			return n > 0
		}
	}
	if m := ptGYThereIsRE.FindStringSubmatch(clause); m != nil {
		w := m[1]
		return func(gs *GameState, src *Permanent) bool { return forEachCountGraveyard(gs, src.Controller, w) > 0 }
	}
	if m := ptGYThereAreRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		w := singularType(m[2])
		return func(gs *GameState, src *Permanent) bool { return forEachCountGraveyard(gs, src.Controller, w) >= n }
	}
	if m := ptOppGYCountRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		return func(gs *GameState, src *Permanent) bool {
			for _, o := range gs.OpponentsOf(src.Controller) {
				if graveSize(gs, o) >= n {
					return true
				}
			}
			return false
		}
	}
	if m := ptOppLifeRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		return func(gs *GameState, src *Permanent) bool {
			for _, o := range gs.OpponentsOf(src.Controller) {
				if gs.Seats[o] != nil && !gs.Seats[o].Lost && gs.Seats[o].Life <= n {
					return true
				}
			}
			return false
		}
	}
	if m := ptHandFewerRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		return func(gs *GameState, src *Permanent) bool { return handSize(gs, src.Controller) <= n }
	}
	if m := ptDrawnRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		return func(gs *GameState, src *Permanent) bool {
			s := riderSeat(gs, src)
			return s != nil && s.Flags != nil && s.Flags["cards_drawn_this_turn"] >= n
		}
	}
	if m := ptLibraryFewerRE.FindStringSubmatch(clause); m != nil {
		n, ok := ptNumber(m[1])
		if !ok {
			return nil
		}
		return func(gs *GameState, _ *Permanent) bool {
			for _, s := range gs.Seats {
				if s != nil && len(s.Library) <= n {
					return true
				}
			}
			return false
		}
	}
	return nil
}

// registerSelfBuffRider registers a self_buff whose raw text carries an
// understood rider. Returns false (nothing registered) otherwise.
func registerSelfBuffRider(gs *GameState, p *Permanent, pow, tough int, raw string) bool {
	rider := selfBuffRiderText(raw)
	if rider == "" {
		return false
	}
	r, ok := parsePTRider(gs, p, rider)
	if !ok {
		return false
	}
	src := p
	pred := func(gs *GameState, t *Permanent) bool {
		return t == src && (r.cond == nil || r.cond(gs, src))
	}
	if r.gate != nil {
		prev := gs.pendingStaticCondition
		gs.pendingStaticCondition = r.gate
		defer func() { gs.pendingStaticCondition = prev }()
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey("ast-self-buff-rider", src),
		Predicate:      pred,
		ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
			if !charsHaveType(chars.Types, "creature") {
				return
			}
			n := 1
			if r.mult != nil {
				n = r.mult(gs, src)
			}
			chars.Power += pow * n
			chars.Toughness += tough * n
		},
	})
	return true
}
