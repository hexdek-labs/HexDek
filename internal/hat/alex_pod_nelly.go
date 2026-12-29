package hat

import (
	"slices"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// nellyPlan pilots Nelly Borca, Impulsive Accuser: make the others fight each
// other and draw from it, keep the finishers in hand, strike when one opponent
// is left.
type nellyPlan struct {
	NoPlan
	palmTurn   int
	palmTarget *pperm
	safeTurn   int // turn in which damage to us is prevented to our benefit
}

const nellyName = "Nelly Borca, Impulsive Accuser"

// Cast only in combat, by CombatStep.
var nellyInstants = map[string]bool{
	"Selfless Squire": true, "Deflecting Palm": true, "Ancient Stone Idol": true,
	"Comeuppance": true, "Take the Bait": true, "Gideon's Sacrifice": true,
}

// killersOf lists the untapped blockers that could kill a, alone or in a pair.
func killersOf(gs *pgs, a *pperm, blockers []*pperm) (alone []*pperm, pair bool) {
	top, second := 0, 0
	for _, b := range blockers {
		if !gameengine.CanBlockGS(gs, a, b) {
			continue
		}
		if dies, _ := simulateBlockerTrade(gs, a, b); dies {
			alone = append(alone, b)
		}
		if n := gs.PowerOf(b); n > top {
			top, second = n, top
		} else if n > second {
			second = n
		}
	}
	return alone, second > 0 && top+second >= gs.ToughnessOf(a)-a.MarkedDamage
}

func strongest(gs *pgs, ps []*pperm) (best *pperm) {
	for _, p := range ps {
		if best == nil || gs.PowerOf(p) > gs.PowerOf(best) {
			best = p
		}
	}
	return
}

func without(ps []*pperm, x *pperm) (out []*pperm) {
	for _, p := range ps {
		if p != x {
			out = append(out, p)
		}
	}
	return
}

func survivesBlocks(gs *pgs, a *pperm, blockers []*pperm) bool {
	alone, pair := killersOf(gs, a, blockers)
	return len(alone) == 0 && !pair
}

// AttackWith: Nelly attacks where she survives once she has suspected the
// worst blocker (suspected creatures can't block), and nowhere else.
func (*nellyPlan) AttackWith(gs *pgs, _ int, p *pperm, defender int) Advice {
	if p.Card.DisplayName() != nellyName {
		return NoAdvice
	}
	blockers := podUntapped(gs, defender)
	if survivesBlocks(gs, p, blockers) || survivesBlocks(gs, p, without(blockers, nellyBlocker(gs, p, blockers))) {
		return Do
	}
	return Dont
}

// nellyBlocker is the blocker whose absence helps Nelly most.
func nellyBlocker(gs *pgs, nelly *pperm, blockers []*pperm) *pperm {
	var able []*pperm
	for _, b := range blockers {
		if gameengine.CanBlockGS(gs, nelly, b) {
			able = append(able, b)
		}
	}
	return strongest(gs, able)
}

func (*nellyPlan) AbilityTarget(gs *pgs, _ int, nelly *pperm, candidates []*pperm) *pperm {
	if nelly.Card.DisplayName() != nellyName {
		return nil
	}
	if d, ok := gameengine.AttackerDefender(nelly); ok && d >= 0 && d < len(gs.Seats) {
		if bs := podUntapped(gs, d); !survivesBlocks(gs, nelly, bs) {
			if b := nellyBlocker(gs, nelly, bs); b != nil && slices.Contains(candidates, b) {
				return b
			}
		}
	}
	var fresh []*pperm
	for _, p := range candidates {
		if !gameengine.IsSuspected(p) {
			fresh = append(fresh, p)
		}
	}
	return strongest(gs, fresh)
}

func goads(c *gameengine.Card) bool { return strings.Contains(gameengine.OracleTextLower(c), "goad") }

func (*nellyPlan) HoldCard(gs *pgs, seat int, c *gameengine.Card) bool {
	last := len(gs.LivingOpponents(seat)) <= 1
	if c.DisplayName() == "Ancient Stone Idol" {
		return !last
	}
	// A goaded creature of the only opponent has to attack us.
	return nellyInstants[c.DisplayName()] || last && c.DisplayName() == "Disrupt Decorum"
}

// FirstCard: goad before anything else while others can fight each other.
func (*nellyPlan) FirstCard(gs *pgs, seat int, castable []*gameengine.Card) *gameengine.Card {
	opps := gs.LivingOpponents(seat)
	if len(opps) < 2 {
		return nil
	}
	n, power := 0, 0
	for _, o := range opps {
		for _, p := range podCreatures(gs, o, nil) {
			n++
			power += gs.PowerOf(p)
		}
	}
	if n < 2 || power < 5 {
		return nil
	}
	var best *gameengine.Card
	for _, c := range castable {
		if goads(c) && (best == nil || gameengine.ManaCostOf(c) > gameengine.ManaCostOf(best)) {
			best = c
		}
	}
	return best
}

// HoldAbility keeps Rogue's Passage for the finish: the last opponent, or an
// allowed knockout by the biggest creature.
func (*nellyPlan) HoldAbility(gs *pgs, seat int, a gameengine.Activation) bool {
	if a.Permanent == nil || a.Permanent.Card.DisplayName() != "Rogue's Passage" || a.Ability == 0 {
		return false
	}
	big := strongest(gs, podCreatures(gs, seat, func(p *pperm) bool {
		return !p.Tapped && (!p.SummoningSick || gs.HasKeywordOf(p, "haste"))
	}))
	if gs.Active != seat || gs.Step != "precombat_main" || big == nil || gs.PowerOf(big) < 3 {
		return true
	}
	opps := gs.LivingOpponents(seat)
	if len(opps) == 1 {
		return false
	}
	h, _ := gs.Seats[seat].Hat.(*YggdrasilHat)
	if h == nil || !h.mayKnockOut(gs, seat) {
		return true
	}
	for _, o := range opps {
		if podHit(gs, big) >= gs.Seats[o].Life {
			return false
		}
	}
	return true
}

// FirstActivation: the main phase would otherwise tap Rogue's Passage for mana.
func (n *nellyPlan) FirstActivation(gs *pgs, seat int) *gameengine.Activation {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card.DisplayName() == "Rogue's Passage" && !p.Tapped {
			if a := (gameengine.Activation{Permanent: p, Ability: 1}); !n.HoldAbility(gs, seat, a) {
				return &a
			}
		}
	}
	return nil
}

// Unblocked: Squire grows and Comeuppance strikes back only on damage that
// would reach us, and Palm waits for its chosen attacker.
func (n *nellyPlan) Unblocked(gs *pgs, a *pperm) bool {
	return n.safeTurn == gs.Turn || n.palmTurn == gs.Turn && a == n.palmTarget
}

func (n *nellyPlan) CombatStep(_ *YggdrasilHat, gs *pgs, seat int) {
	if gs.Step != "declare_attackers" {
		return
	}
	s := gs.Seats[seat]
	card := func(name string) *gameengine.Card {
		for _, c := range s.Hand {
			if c.DisplayName() == name {
				return c
			}
		}
		return nil
	}
	cast := func(name string) bool {
		c := card(name)
		if c == nil || !gameengine.CastInstantNow(gs, seat, c, nil) {
			return false
		}
		if name == "Selfless Squire" || name == "Comeuppance" {
			n.safeTurn = gs.Turn
		}
		return true
	}
	opps := gs.LivingOpponents(seat)
	last := len(opps) == 1

	// The Idol costs less per attacker, so any combat will do.
	if last && cast("Ancient Stone Idol") {
		return
	}
	if gs.Active == seat {
		return
	}
	var in []*pperm
	total := 0
	for _, p := range podCreatures(gs, gs.Active, nil) {
		if d, ok := gameengine.AttackerDefender(p); ok && p.IsAttacking() && d == seat {
			in = append(in, p)
			total += podHit(gs, p)
		}
	}
	if len(in) == 0 {
		return
	}
	home := podUntapped(gs, seat)
	big := strongest(gs, in)
	foe := gs.Seats[gs.Active]
	palm := func() bool {
		n.palmTurn, n.palmTarget = gs.Turn, big
		if cast("Deflecting Palm") {
			return true
		}
		n.palmTurn = 0
		return false
	}
	h, _ := s.Hat.(*YggdrasilHat)
	if (h == nil || h.mayKnockOut(gs, seat)) && gs.PowerOf(big) >= foe.Life && palm() {
		return
	}
	if podKills(gs, in, seat, home) {
		if cast("Comeuppance") || !last && cast("Take the Bait") {
			return
		}
		if !podKills(gs, without(in, big), seat, home) && palm() {
			return
		}
		if cast("Selfless Squire") {
			return
		}
		if len(home) > 0 {
			cast("Gideon's Sacrifice")
		}
		return
	}
	// Comeuppance answers a dangerous attacker by its own power.
	if gs.PowerOf(big) >= 5 && gs.PowerOf(big) >= gs.ToughnessOf(big) && !gs.HasKeywordOf(big, "indestructible") && cast("Comeuppance") {
		return
	}
	if !last && len(in) >= 2 && total >= 6 && cast("Take the Bait") {
		return
	}
	if last && gs.PowerOf(big) >= 6 && palm() {
		return
	}
	if last && total >= 6 {
		cast("Selfless Squire")
	}
}
