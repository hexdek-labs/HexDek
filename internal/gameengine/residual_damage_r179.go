package gameengine

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// residual_damage_r179.go — runtime resolution for the DAMAGE family of
// raw-text AST Modification kinds (parsed_effect_residual, parsed_tail,
// untyped_effect, if_intervening_tail) that reach resolveResidualByText
// and currently match nothing, so the card's entire damage clause is
// inert in live games.
//
// Scope split with mod_tail_deal_damage_count.go: that file owns the
// "~ deals damage to <target> equal to <count>" shape for the narrow set
// of count bases parseSelfCalcCount knows. This file owns
//
//   1. literal damage           "~ deals 3 damage to each opponent"
//   2. count-scaled damage      with a WIDER basis vocabulary, including
//                               PER-TARGET-SEAT bases ("...to each player
//                               equal to the number of lands they control")
//   3. divided damage           "deals 5 damage divided as you choose among
//                               any number of target creatures"
//   4. self-damage              "each creature deals damage to itself equal
//                               to its power"
//   5. creature-subject damage  "target creature an opponent controls deals
//                               damage equal to its power to that player"
//
// DESIGN RULE (the reason this file exists): every arm either MUTATES or
// returns false. There is no log-and-claim path here. A wording we
// recognize but cannot execute faithfully — an unresolved pronoun
// antecedent ("that much damage", a bare "that creature" target), a
// replacement effect ("...instead"), a compound clause whose second half
// we would silently drop — returns false so the clause stays visible on
// the residual-coverage census rather than looking resolved.
//
// All damage is dealt through applyDamage (the canonical §614 replacement
// → §615 prevention → MarkedDamage → damage-trigger path), never by
// writing Life or MarkedDamage directly, so lifelink, deathtouch,
// damage-dealt triggers and damage replacement all observe it.

// ---------------------------------------------------------------------------
// Entry point
// ---------------------------------------------------------------------------

var (
	// Subjects that denote the ability's own source.
	reDmgSelfSubject = regexp.MustCompile(`(?i)^(?:~|this creature|this permanent|this enchantment|this artifact|this land|it) deals `)

	// "<subject> deals N damage to <target>"
	reDmgLiteral = regexp.MustCompile(`(?i)^(\d+) damage to (.+)$`)

	// "<subject> deals damage to <target> equal to <count>"
	reDmgToEqual = regexp.MustCompile(`(?i)^damage to (.+?) equal to (.+)$`)

	// "<subject> deals damage equal to <count> to <target>"
	reDmgEqualTo = regexp.MustCompile(`(?i)^damage equal to (.+?) to (.+)$`)

	// "<subject> deals N damage divided as you choose among <spec>"
	reDmgDivided = regexp.MustCompile(`(?i)^(\d+) damage divided as you choose among (.+)$`)

	// Self-damage shapes (independent subjects).
	reDmgEachSelfPower   = regexp.MustCompile(`(?i)^each creature deals damage to itself equal to its power$`)
	reDmgTargetSelfPower = regexp.MustCompile(`(?i)^target creature deals damage to itself equal to its power$`)
	reDmgTargetSelfN     = regexp.MustCompile(`(?i)^target creature deals (\d+) damage to itself$`)

	// Opponent-creature-subject shapes.
	reDmgOppCreatureToPlayer = regexp.MustCompile(`(?i)^target creature an opponent controls deals damage equal to its power to that player$`)
	reDmgOppCreatureToOther  = regexp.MustCompile(`(?i)^target creature an opponent controls deals damage equal to its power to another target creature that player controls$`)

	// "them" as a bare object pronoun has no antecedent here.
	reDmgBareThem = regexp.MustCompile(`(?i)\bdamage to them\b`)
)

// resolveDamageResidual recognizes and RESOLVES damage clauses that
// arrive as raw residual text. Returns true only when the clause was
// executed end to end (targets resolved and the damage delivered through
// the canonical damage API). Returns false for every wording it cannot
// execute faithfully, including ones it can clearly read.
func resolveDamageResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	body, ok := normalizeDamageResidual(raw)
	if !ok {
		return false
	}

	// Independent-subject shapes first (their subject is not the source).
	if reDmgEachSelfPower.MatchString(body) {
		return damageEachCreatureSelfPower(gs)
	}
	if reDmgTargetSelfPower.MatchString(body) {
		victim := highestPowerOpponentCreature(gs, src.Controller)
		if victim == nil {
			return false
		}
		pow := gs.PowerOf(victim)
		if pow <= 0 {
			return false
		}
		dealResidualDamage(gs, victim, Target{Kind: TargetKindPermanent, Permanent: victim, Seat: victim.Controller}, pow)
		StateBasedActions(gs)
		return true
	}
	if m := reDmgTargetSelfN.FindStringSubmatch(body); m != nil {
		victim := highestPowerOpponentCreature(gs, src.Controller)
		if victim == nil {
			return false
		}
		n, _ := strconv.Atoi(m[1])
		if n <= 0 {
			return false
		}
		dealResidualDamage(gs, victim, Target{Kind: TargetKindPermanent, Permanent: victim, Seat: victim.Controller}, n)
		StateBasedActions(gs)
		return true
	}
	if reDmgOppCreatureToPlayer.MatchString(body) {
		c := highestPowerOpponentCreature(gs, src.Controller)
		if c == nil {
			return false
		}
		pow := gs.PowerOf(c)
		if pow <= 0 {
			return false
		}
		dealResidualDamage(gs, c, Target{Kind: TargetKindSeat, Seat: c.Controller}, pow)
		return true
	}
	if reDmgOppCreatureToOther.MatchString(body) {
		return damageOppCreatureFightsSibling(gs, src)
	}

	// Source-subject shapes.
	loc := reDmgSelfSubject.FindStringIndex(body)
	if loc == nil {
		return false
	}
	rest := body[loc[1]:]

	if m := reDmgDivided.FindStringSubmatch(rest); m != nil {
		n, _ := strconv.Atoi(m[1])
		return damageDivided(gs, src, n, m[2])
	}
	if m := reDmgLiteral.FindStringSubmatch(rest); m != nil {
		n, _ := strconv.Atoi(m[1])
		if n <= 0 {
			return false
		}
		return damageFixed(gs, src, n, m[2])
	}
	if m := reDmgToEqual.FindStringSubmatch(rest); m != nil {
		return damageByCount(gs, src, m[1], m[2])
	}
	if m := reDmgEqualTo.FindStringSubmatch(rest); m != nil {
		return damageByCount(gs, src, m[2], m[1])
	}
	return false
}

// normalizeDamageResidual lowercases and trims the clause, and REJECTS
// every shape this file must not claim. Returns ok=false to reject.
func normalizeDamageResidual(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.Trim(s, `"`)
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "."))
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || !strings.Contains(s, "damage") {
		return "", false
	}
	// Compound clause — resolving only the damage half would silently drop
	// the rest ("...then create a number of Treasure tokens", "...and
	// destroy that creature", "...you draw a card").
	if strings.Contains(s, ". ") || strings.Contains(s, ", then ") ||
		strings.Contains(s, " then ") || strings.Contains(s, " unless ") ||
		strings.Contains(s, `"`) {
		return "", false
	}
	// Replacement effects ("...instead") need registration in the §614
	// chain plus an antecedent we do not have here.
	if strings.Contains(s, "instead") || strings.Contains(s, "each time ") ||
		strings.Contains(s, "would deal") {
		return "", false
	}
	// Static / recurring wrappers are not one-shot resolutions.
	if strings.HasPrefix(s, "each turn") || strings.Contains(s, "whenever ") ||
		strings.Contains(s, "at the beginning of") || strings.Contains(s, "gets an emblem") {
		return "", false
	}
	// NOTE: "that creature" / "that player" are NOT blanket-rejected here.
	// In this family they usually refer to the clause's own explicit target
	// ("deals damage to target player equal to the number of cards in that
	// player's hand"), which IS resolvable. Unresolvable uses are rejected
	// instead by the target-phrase whitelist in
	// resolveDamageTargetPhrase and the basis whitelist in
	// parseDamageCountBasis, both of which fail closed.
	for _, bad := range []string{
		"that much damage", "that damage", "double that", "triple that",
		"that card", "that artifact", "that spell", "that source",
		"those creatures", "that result", "this way", "it's attacking",
		"defending player", "equipped creature", "enchanted creature",
	} {
		if strings.Contains(s, bad) {
			return "", false
		}
	}
	if reDmgBareThem.MatchString(s) {
		return "", false
	}
	// Variable amounts we cannot evaluate from text alone.
	if strings.Contains(s, "where x is") || strings.Contains(s, " x damage") ||
		strings.Contains(s, " x plus ") || strings.Contains(s, "of your choice") {
		return "", false
	}
	return s, true
}

// ---------------------------------------------------------------------------
// Damage delivery
// ---------------------------------------------------------------------------

// dealResidualDamage deals `n` damage from `src` to one target, with the
// source's deathtouch and lifelink (dealDamageWithKeywords).
func dealResidualDamage(gs *GameState, src *Permanent, t Target, n int) int {
	return dealDamageWithKeywords(gs, src, t, n)
}

// dealDamageWithKeywords deals `n` damage from `src` to one target through
// the canonical applyDamage path (§614 replacement → §615 prevention →
// MarkedDamage / life → damage triggers) and applies the source's
// deathtouch and lifelink to what ACTUALLY landed, mirroring
// dealFightDamage. Deathtouch and lifelink apply to ANY damage the source
// deals, not only combat damage (CR 702.2b, 702.15b): a Walking Ballista
// wearing Basilisk Collar kills with one ping and gains its controller a
// life. The generic Damage resolver used bare applyDamage and dropped
// both. Returns the amount dealt.
func dealDamageWithKeywords(gs *GameState, src *Permanent, t Target, n int) int {
	if gs == nil || n <= 0 {
		return 0
	}
	dealt := applyDamage(gs, src, t, n)
	if dealt <= 0 {
		return 0
	}
	if t.Kind == TargetKindPermanent && t.Permanent != nil && keywordActive(gs, src, "deathtouch") {
		if t.Permanent.Flags == nil {
			t.Permanent.Flags = map[string]int{}
		}
		t.Permanent.Flags["deathtouch_damaged"] = 1
	}
	if src != nil && keywordActive(gs, src, "lifelink") {
		GainLife(gs, src.Controller, dealt, sourceName(src))
	}
	return dealt
}

// ---------------------------------------------------------------------------
// Target phrase resolution
// ---------------------------------------------------------------------------

// damageTargets is a resolved target set: player seats and/or permanents.
type damageTargets struct {
	seats []int
	perms []*Permanent
}

func (d damageTargets) empty() bool { return len(d.seats) == 0 && len(d.perms) == 0 }

// resolveDamageTargetPhrase maps an EXPLICIT target phrase to a target
// set. Returns ok=false for any phrase it does not recognize, and for a
// recognized phrase with no legal target (the clause then fizzles rather
// than claiming a resolution).
func resolveDamageTargetPhrase(gs *GameState, src *Permanent, phrase string) (damageTargets, bool) {
	p := strings.TrimSpace(phrase)
	p = strings.TrimPrefix(p, "to ")
	var out damageTargets
	seat := src.Controller

	switch p {
	case "you":
		if s := gs.Seats[seat]; s != nil && !s.Lost {
			out.seats = append(out.seats, seat)
		}
		return out, !out.empty()

	case "each opponent", "each other player", "each foe":
		out.seats = liveOpponentSeats(gs, seat)
		return out, !out.empty()

	case "that creature's controller", "its controller":
		// "Destroy target creature. ... deals 3 damage to that creature's
		// controller" (Unlicensed Disintegration): the controller of the
		// creature the earlier sentence acted on, as it last existed.
		if s, ok := chainReferentController(gs); ok && gs.Seats[s] != nil && !gs.Seats[s].Lost {
			out.seats = append(out.seats, s)
			return out, true
		}
		return out, false

	case "each player":
		for i, s := range gs.Seats {
			if s != nil && !s.Lost {
				out.seats = append(out.seats, i)
			}
		}
		return out, !out.empty()

	case "any target", "target player", "target opponent", "target foe",
		"target player or planeswalker", "target opponent or planeswalker",
		"target creature, player or planeswalker",
		"target creature, player, or planeswalker":
		if t := highestLifeOpponent(gs, seat); t >= 0 {
			out.seats = append(out.seats, t)
			return out, true
		}
		return out, false

	case "each creature":
		out.perms = allCreatures(gs, func(*Permanent) bool { return true })
		return out, !out.empty()

	case "each creature your opponents control", "each creature an opponent controls":
		out.perms = opponentCreatures(gs, seat, nil)
		return out, !out.empty()

	case "each creature and each player":
		out.perms = allCreatures(gs, func(*Permanent) bool { return true })
		for i, s := range gs.Seats {
			if s != nil && !s.Lost {
				out.seats = append(out.seats, i)
			}
		}
		return out, !out.empty()

	case "target creature", "target creature or planeswalker",
		"target creature an opponent controls",
		"target creature or planeswalker an opponent controls",
		"up to one target creature or planeswalker":
		if v := highestPowerOpponentCreature(gs, seat); v != nil {
			out.perms = append(out.perms, v)
			return out, true
		}
		return out, false

	case "target attacking creature":
		if v := pickOpponentCreatureFiltered(gs, seat, func(p *Permanent) bool { return p.IsAttacking() }); v != nil {
			out.perms = append(out.perms, v)
			return out, true
		}
		return out, false

	case "target blocking creature":
		if v := pickOpponentCreatureFiltered(gs, seat, func(p *Permanent) bool { return p.IsBlocking() }); v != nil {
			out.perms = append(out.perms, v)
			return out, true
		}
		return out, false

	case "target attacking or blocking creature":
		if v := pickOpponentCreatureFiltered(gs, seat, func(p *Permanent) bool { return p.IsAttacking() || p.IsBlocking() }); v != nil {
			out.perms = append(out.perms, v)
			return out, true
		}
		return out, false
	}
	return out, false
}

func liveOpponentSeats(gs *GameState, seat int) []int {
	var out []int
	for _, o := range gs.Opponents(seat) {
		if s := gs.Seats[o]; s != nil && !s.Lost {
			out = append(out, o)
		}
	}
	return out
}

func highestLifeOpponent(gs *GameState, seat int) int {
	best, bestLife := -1, -1
	for _, o := range liveOpponentSeats(gs, seat) {
		if l := gs.Seats[o].Life; l > bestLife {
			best, bestLife = o, l
		}
	}
	return best
}

func allCreatures(gs *GameState, pred func(*Permanent) bool) []*Permanent {
	var out []*Permanent
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && gs.IsCreatureOf(p) && !p.PhasedOut && (pred == nil || pred(p)) {
				out = append(out, p)
			}
		}
	}
	return out
}

func opponentCreatures(gs *GameState, seat int, pred func(*Permanent) bool) []*Permanent {
	var out []*Permanent
	for _, o := range liveOpponentSeats(gs, seat) {
		for _, p := range gs.Seats[o].Battlefield {
			if p != nil && gs.IsCreatureOf(p) && !p.PhasedOut && (pred == nil || pred(p)) {
				out = append(out, p)
			}
		}
	}
	return out
}

// pickOpponentCreatureFiltered returns the highest-power opponent creature
// matching pred, or nil.
func pickOpponentCreatureFiltered(gs *GameState, seat int, pred func(*Permanent) bool) *Permanent {
	var best *Permanent
	bestPow := -1
	for _, p := range opponentCreatures(gs, seat, pred) {
		if pw := gs.PowerOf(p); pw > bestPow {
			best, bestPow = p, pw
		}
	}
	return best
}

// ---------------------------------------------------------------------------
// Arm 1 — literal damage
// ---------------------------------------------------------------------------

func damageFixed(gs *GameState, src *Permanent, n int, targetPhrase string) bool {
	tg, ok := resolveDamageTargetPhrase(gs, src, targetPhrase)
	if !ok || tg.empty() {
		return false
	}
	deliverDamage(gs, src, tg, func(int) int { return n })
	return true
}

// deliverDamage applies amountFor(seat) to every resolved target. For
// permanents the amount is computed against the permanent's controller so
// per-seat count bases ("...equal to the number of lands they control")
// work for creature sweeps too.
func deliverDamage(gs *GameState, src *Permanent, tg damageTargets, amountFor func(seat int) int) {
	touchedPerm := false
	for _, s := range tg.seats {
		if n := amountFor(s); n > 0 {
			dealResidualDamage(gs, src, Target{Kind: TargetKindSeat, Seat: s}, n)
		}
	}
	for _, p := range tg.perms {
		if p == nil {
			continue
		}
		if n := amountFor(p.Controller); n > 0 {
			dealResidualDamage(gs, src, Target{Kind: TargetKindPermanent, Permanent: p, Seat: p.Controller}, n)
			touchedPerm = true
		}
	}
	if touchedPerm {
		StateBasedActions(gs)
	}
}

// ---------------------------------------------------------------------------
// Arm 2 — count-scaled damage
// ---------------------------------------------------------------------------

func damageByCount(gs *GameState, src *Permanent, targetPhrase, countPhrase string) bool {
	countFn, ok := parseDamageCountBasis(countPhrase)
	if !ok {
		return false
	}
	tg, ok := resolveDamageTargetPhrase(gs, src, targetPhrase)
	if !ok || tg.empty() {
		return false
	}
	deliverDamage(gs, src, tg, func(seat int) int {
		n := countFn(gs, src, seat)
		if n < 0 {
			n = 0
		}
		return n
	})
	return true
}

// parseDamageCountBasis maps a count phrase to a counter function of
// (gs, source, TARGET seat). The target-seat parameter is what lets
// "each player ... equal to the number of lands they control" resolve
// per player instead of collapsing to one number.
//
// Returns ok=false for any basis it does not recognize.
func parseDamageCountBasis(phrase string) (func(gs *GameState, src *Permanent, targetSeat int) int, bool) {
	p := strings.TrimSpace(strings.ToLower(phrase))
	p = strings.TrimPrefix(p, "the ")

	mult := 1
	switch {
	case strings.HasPrefix(p, "twice "):
		mult, p = 2, strings.TrimPrefix(p, "twice ")
	case strings.HasPrefix(p, "three times "):
		mult, p = 3, strings.TrimPrefix(p, "three times ")
	}
	p = strings.TrimPrefix(p, "the ")

	scale := func(f func(gs *GameState, src *Permanent, targetSeat int) int) (func(gs *GameState, src *Permanent, targetSeat int) int, bool) {
		return func(gs *GameState, src *Permanent, seat int) int { return mult * f(gs, src, seat) }, true
	}

	switch p {
	case "its power", "this creature's power", "~'s power":
		return scale(func(gs *GameState, src *Permanent, _ int) int { return gs.PowerOf(src) })
	case "number of +1/+1 counters on this creature", "number of +1/+1 counters on ~":
		return scale(func(_ *GameState, src *Permanent, _ int) int {
			if src == nil || src.Counters == nil {
				return 0
			}
			return src.Counters["+1/+1"]
		})
	case "number of cards in your hand":
		return scale(func(gs *GameState, src *Permanent, _ int) int { return handSize(gs, src.Controller) })
	case "number of cards in their hand", "number of cards in that player's hand":
		return scale(func(gs *GameState, _ *Permanent, seat int) int { return handSize(gs, seat) })
	case "number of attacking creatures":
		return scale(func(gs *GameState, _ *Permanent, _ int) int {
			return len(allCreatures(gs, func(p *Permanent) bool { return p.IsAttacking() }))
		})
	case "number of attacking creatures you control":
		return scale(func(gs *GameState, src *Permanent, _ int) int {
			return countSeatPermanents(gs, src.Controller, func(p *Permanent) bool {
				return gs.IsCreatureOf(p) && p.IsAttacking()
			})
		})
	case "number of cards in your graveyard":
		return scale(func(gs *GameState, src *Permanent, _ int) int { return graveSize(gs, src.Controller) })
	case "number of instant and sorcery cards in your graveyard":
		return scale(func(gs *GameState, src *Permanent, _ int) int {
			return countGraveyardMatching(gs, src.Controller, func(c *Card) bool {
				return cardHasType(c, "instant") || cardHasType(c, "sorcery")
			})
		})
	}

	// "number of <noun> {you|they|that player} control(s)" — the dominant
	// battlefield-count shape. The possessive decides whose battlefield.
	if rest, ok := strings.CutPrefix(p, "number of "); ok {
		for _, suf := range []struct {
			tail    string
			perSeat bool
		}{
			{" you control", false},
			{" they control", true},
			{" that player controls", true},
			{" their controller controls", true},
			{" that creature's controller controls", true},
		} {
			noun, found := strings.CutSuffix(rest, suf.tail)
			if !found {
				continue
			}
			pred, ok := damageNounPredicate(noun)
			if !ok {
				return nil, false
			}
			if suf.perSeat {
				return scale(func(gs *GameState, _ *Permanent, seat int) int {
					return countSeatPermanents(gs, seat, pred)
				})
			}
			return scale(func(gs *GameState, src *Permanent, _ int) int {
				return countSeatPermanents(gs, src.Controller, pred)
			})
		}
	}
	return nil, false
}

// damageNounPredicate resolves a (plural) battlefield noun to a predicate.
// It defers to the existing nounToPermPredicate vocabulary and extends it
// with the nouns this family needs, plus the "nonbasic " qualifier.
func damageNounPredicate(noun string) (func(*Permanent) bool, bool) {
	n := strings.TrimSpace(noun)
	if rest, ok := strings.CutPrefix(n, "nonbasic "); ok {
		inner, ok := damageNounPredicate(rest)
		if !ok {
			return nil, false
		}
		return func(p *Permanent) bool { return inner(p) && !permIsBasic(p) }, true
	}
	switch strings.TrimSuffix(n, "s") {
	case "equipment":
		return func(p *Permanent) bool { return permHasSubtypeLoose(p, "equipment") }, true
	case "human":
		return func(p *Permanent) bool { return permHasSubtypeLoose(p, "human") }, true
	}
	return nounToPermPredicate(n)
}

// permHasSubtypeLoose checks a subtype against the type line AND the
// interleaved Card.Types slice. permanentHasSubtype reads only TypeLine,
// which tokens and engine-constructed permanents may leave empty.
func permHasSubtypeLoose(p *Permanent, sub string) bool {
	if p == nil || p.Card == nil {
		return false
	}
	if permanentHasSubtype(p, sub) {
		return true
	}
	for _, t := range p.Card.Types {
		if strings.EqualFold(t, sub) {
			return true
		}
	}
	return false
}

func countSeatPermanents(gs *GameState, seat int, pred func(*Permanent) bool) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && !p.PhasedOut && pred(p) {
			n++
		}
	}
	return n
}

func handSize(gs *GameState, seat int) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	return len(gs.Seats[seat].Hand)
}

func graveSize(gs *GameState, seat int) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	return len(gs.Seats[seat].Graveyard)
}

func countGraveyardMatching(gs *GameState, seat int, pred func(*Card) bool) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, c := range gs.Seats[seat].Graveyard {
		if c != nil && pred(c) {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// Arm 3 — divided damage
// ---------------------------------------------------------------------------

// damageDivided honours "N damage divided as you choose among <spec>" by
// actually dividing N: lethal-first across legal creature targets within
// the allowed target count, with any remainder going to a player's face
// when the spec permits a player target, otherwise onto the last creature.
// The full N is always dealt. Returns false when the spec is unparseable
// or no legal target exists (rather than dumping N on one target).
func damageDivided(gs *GameState, src *Permanent, total int, spec string) bool {
	if total <= 0 {
		return false
	}
	maxTargets, ok := parseDividedTargetCount(spec)
	if !ok {
		return false
	}
	if maxTargets <= 0 || maxTargets > total {
		maxTargets = total // can't give a target less than 1 damage
	}
	creatureOnly := strings.Contains(spec, "creature")

	// Candidate creatures are always the opponents' — a "divided as you
	// choose" burn clause is never pointed at our own board by choice, and
	// the "your opponents control" restricted specs are satisfied by that
	// same pool.
	pool := opponentCreatures(gs, src.Controller, nil)
	// Lethal-first: cheapest kills before the leftovers.
	sort.SliceStable(pool, func(i, j int) bool {
		return remainingToughness(gs, pool[i]) < remainingToughness(gs, pool[j])
	})

	face := -1
	if !creatureOnly {
		face = highestLifeOpponent(gs, src.Controller)
	}
	if len(pool) == 0 && face < 0 {
		return false
	}

	type assignment struct {
		perm *Permanent
		n    int
	}
	var picks []assignment
	budget, slots := total, maxTargets
	for _, p := range pool {
		if slots == 0 || budget == 0 {
			break
		}
		need := remainingToughness(gs, p)
		if need <= 0 {
			need = 1
		}
		give := need
		if give > budget {
			give = budget
		}
		picks = append(picks, assignment{p, give})
		budget -= give
		slots--
	}
	faceAmount := 0
	if budget > 0 && face >= 0 && slots > 0 {
		faceAmount, budget = budget, 0
		slots--
	}
	if budget > 0 {
		// No slot left for a face target — pile the rest onto the last
		// creature we already chose (a legal division).
		if len(picks) == 0 {
			return false
		}
		picks[len(picks)-1].n += budget
		budget = 0
	}
	if len(picks) == 0 && faceAmount == 0 {
		return false
	}

	for _, a := range picks {
		dealResidualDamage(gs, src, Target{Kind: TargetKindPermanent, Permanent: a.perm, Seat: a.perm.Controller}, a.n)
	}
	if faceAmount > 0 {
		dealResidualDamage(gs, src, Target{Kind: TargetKindSeat, Seat: face}, faceAmount)
	}
	if len(picks) > 0 {
		StateBasedActions(gs)
	}
	gs.LogEvent(Event{
		Kind:   "damage_divided",
		Seat:   src.Controller,
		Source: sourceName(src),
		Amount: total,
		Details: map[string]interface{}{
			"creature_targets": len(picks),
			"to_player":        faceAmount,
			"max_targets":      maxTargets,
		},
	})
	return true
}

var reDividedUpTo = regexp.MustCompile(`(?i)\bup to (\d+|one|two|three|four|five|six|seven|eight|nine|ten)\b`)

// parseDividedTargetCount reads the maximum number of targets the division
// clause allows. Returns ok=false for specs it cannot read (e.g. "up to X").
func parseDividedTargetCount(spec string) (int, bool) {
	s := strings.ToLower(spec)
	if strings.Contains(s, "any number of") {
		return 0, true // 0 = unbounded, caller caps at `total`
	}
	if m := reDividedUpTo.FindStringSubmatch(s); m != nil {
		if n, ok := smallNumberWord(m[1]); ok {
			return n, true
		}
		return 0, false
	}
	switch {
	case strings.Contains(s, "one, two, or three"), strings.Contains(s, "one, two or three"):
		return 3, true
	case strings.Contains(s, "one or two"):
		return 2, true
	}
	return 0, false
}

func smallNumberWord(w string) (int, bool) {
	switch w {
	case "one":
		return 1, true
	case "two":
		return 2, true
	case "three":
		return 3, true
	case "four":
		return 4, true
	case "five":
		return 5, true
	case "six":
		return 6, true
	case "seven":
		return 7, true
	case "eight":
		return 8, true
	case "nine":
		return 9, true
	case "ten":
		return 10, true
	}
	if n, err := strconv.Atoi(w); err == nil {
		return n, true
	}
	return 0, false
}

func remainingToughness(gs *GameState, p *Permanent) int {
	if p == nil {
		return 0
	}
	return gs.ToughnessOf(p) - p.MarkedDamage
}

// ---------------------------------------------------------------------------
// Arms 4/5 — creature-subject damage
// ---------------------------------------------------------------------------

// damageEachCreatureSelfPower resolves "each creature deals damage to
// itself equal to its power". Powers are captured BEFORE any damage so an
// early death cannot change a later creature's amount.
func damageEachCreatureSelfPower(gs *GameState) bool {
	victims := allCreatures(gs, nil)
	if len(victims) == 0 {
		return false
	}
	type shot struct {
		p   *Permanent
		pow int
	}
	shots := make([]shot, 0, len(victims))
	for _, p := range victims {
		shots = append(shots, shot{p, gs.PowerOf(p)})
	}
	dealtAny := false
	for _, s := range shots {
		if s.pow <= 0 {
			continue
		}
		dealResidualDamage(gs, s.p, Target{Kind: TargetKindPermanent, Permanent: s.p, Seat: s.p.Controller}, s.pow)
		dealtAny = true
	}
	if !dealtAny {
		return false
	}
	StateBasedActions(gs)
	return true
}

// damageOppCreatureFightsSibling resolves "target creature an opponent
// controls deals damage equal to its power to another target creature that
// player controls" — both targets must be controlled by the same opponent.
func damageOppCreatureFightsSibling(gs *GameState, src *Permanent) bool {
	for _, opp := range liveOpponentSeats(gs, src.Controller) {
		var mine []*Permanent
		for _, p := range gs.Seats[opp].Battlefield {
			if p != nil && gs.IsCreatureOf(p) && !p.PhasedOut {
				mine = append(mine, p)
			}
		}
		if len(mine) < 2 {
			continue
		}
		// Biggest hitter, aimed at the fattest sibling it can kill.
		sort.SliceStable(mine, func(i, j int) bool { return gs.PowerOf(mine[i]) > gs.PowerOf(mine[j]) })
		attacker := mine[0]
		pow := gs.PowerOf(attacker)
		if pow <= 0 {
			continue
		}
		var victim *Permanent
		for _, p := range mine[1:] {
			if victim == nil || remainingToughness(gs, p) > remainingToughness(gs, victim) {
				if remainingToughness(gs, p) <= pow {
					victim = p
				}
			}
		}
		if victim == nil {
			victim = mine[1]
		}
		dealResidualDamage(gs, attacker, Target{Kind: TargetKindPermanent, Permanent: victim, Seat: victim.Controller}, pow)
		StateBasedActions(gs)
		return true
	}
	return false
}
