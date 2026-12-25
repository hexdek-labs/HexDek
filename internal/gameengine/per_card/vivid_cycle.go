package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// vivid_cycle.go — the Vivid cards whose ability exports as a bare
// parsed_tail static. "Vivid — <trigger>, ..., where X is the number of
// colors among permanents you control" defeats the parser's trigger
// grammar, so none of these ever triggered (Prismatic Undercurrents and
// Luminollusk have their own files). Each handler computes X as its
// ability resolves and hands an ordinary effect node to the engine's
// resolver, so targeting, damage and token doublers behave as usual.
//
//	Shinestriker          ETB: draw X cards.
//	Explosive Prodigy     ETB: X damage to target creature an opponent controls.
//	Shimmercreep          ETB: each opponent loses X life, you gain X life.
//	Kithkeeper            ETB: create X 1/1 green and white Kithkin.
//	Prismabasher          ETB: up to X target creatures you control get +X/+X.
//	Aurora Awakener       ETB: reveal until X permanent cards, put them onto
//	                      the battlefield, the rest on the bottom at random.
//	Glister Bairn         Beginning of combat on your turn: another target
//	                      creature you control gets +X/+X.
//	Elemental Spectacle   Sorcery: X 5/5 red and green Elementals, then gain
//	                      life equal to the number of creatures you control.
//
// Not covered: Sanar, Innovative First-Year (reveal / exile by color /
// cast) and Squawkroaster's power-defining ability.
func init() {
	registerVividCycle(Global())
	AddResetHook(registerVividCycle)
}

func registerVividCycle(r *Registry) {
	for name, h := range map[string]ETBHandler{
		"Shinestriker":      vividShinestrikerETB,
		"Explosive Prodigy": vividExplosiveProdigyETB,
		"Shimmercreep":      vividShimmercreepETB,
		"Kithkeeper":        vividKithkeeperETB,
		"Prismabasher":      vividPrismabasherETB,
		"Aurora Awakener":   vividAuroraAwakenerETB,
	} {
		r.OnETB(name, h)
		r.OwnsETBTrigger(name)
	}
	r.OnTrigger("Glister Bairn", "combat_begin", vividGlisterBairnCombat)
	r.OnResolve("Elemental Spectacle", vividElementalSpectacleResolve)
}

func vividX(gs *gameengine.GameState, seat int) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	return prismaticUndercurrentsColors(gs, seat)
}

func vividEmit(gs *gameengine.GameState, name string, seat, x int) {
	emit(gs, "vivid", name, map[string]interface{}{"seat": seat, "x": x})
}

func vividSelf() gameast.Filter { return gameast.Filter{Base: "self", Quantifier: "one"} }

func vividShinestrikerETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	x := vividX(gs, perm.Controller)
	if x > 0 {
		gameengine.DrawN(gs, perm.Controller, x, perm)
	}
	vividEmit(gs, "Shinestriker", perm.Controller, x)
}

func vividExplosiveProdigyETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	x := vividX(gs, perm.Controller)
	if x > 0 {
		gameengine.ResolveEffect(gs, perm, &gameast.Damage{
			Amount: *gameast.NumInt(x),
			Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, OpponentControls: true},
		})
	}
	vividEmit(gs, "Explosive Prodigy", perm.Controller, x)
}

func vividShimmercreepETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	x := vividX(gs, seat)
	if x > 0 {
		for _, opp := range gs.LivingOpponents(seat) {
			gameengine.LoseLife(gs, opp, x, "Shimmercreep")
		}
		gameengine.GainLife(gs, seat, x, "Shimmercreep")
	}
	vividEmit(gs, "Shimmercreep", seat, x)
}

func vividKithkeeperETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	x := vividX(gs, perm.Controller)
	if x > 0 {
		pt := [2]int{1, 1}
		gameengine.ResolveEffect(gs, perm, &gameast.CreateToken{
			Count: *gameast.NumInt(x),
			PT:    &pt,
			Types: []string{"creature", "kithkin"},
			Color: []string{"G", "W"},
		})
	}
	vividEmit(gs, "Kithkeeper", perm.Controller, x)
}

func vividPrismabasherETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	x := vividX(gs, perm.Controller)
	if x > 0 {
		gameengine.ResolveEffect(gs, perm, &gameast.Buff{
			Power: x, Toughness: x, Duration: "until_end_of_turn",
			Target: gameast.Filter{Base: "creature", Quantifier: "up_to_n", Count: gameast.NumInt(x), Targeted: true, YouControl: true},
		})
	}
	vividEmit(gs, "Prismabasher", perm.Controller, x)
}

func vividAuroraAwakenerETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	x := vividX(gs, seat)
	s := gs.Seats[seat]
	var hits, rest []*gameengine.Card
	for i := 0; i < len(s.Library) && len(hits) < x; i++ {
		c := s.Library[i]
		if c == nil {
			continue
		}
		if cardIsPermanentCard(c) {
			hits = append(hits, c)
		} else {
			rest = append(rest, c)
		}
	}
	for _, c := range hits {
		gameengine.MoveCard(gs, c, seat, "library", "battlefield", "aurora_awakener_vivid")
	}
	// The rest go to the bottom in a random order.
	if gs.Rng != nil {
		gs.Rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	}
	for _, c := range rest {
		gameengine.MoveCard(gs, c, seat, "library", "library_bottom", "aurora_awakener_vivid")
	}
	vividEmit(gs, "Aurora Awakener", seat, x)
}

func cardIsPermanentCard(c *gameengine.Card) bool {
	for _, t := range []string{"creature", "artifact", "enchantment", "land", "planeswalker", "battle"} {
		if cardHasType(c, t) {
			return true
		}
	}
	return false
}

func vividGlisterBairnCombat(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	if active, ok := ctx["active_seat"].(int); ok && active != perm.Controller {
		return
	}
	if gs.Active != perm.Controller {
		return
	}
	x := vividX(gs, perm.Controller)
	if x > 0 {
		gameengine.ResolveEffect(gs, perm, &gameast.Buff{
			Power: x, Toughness: x, Duration: "until_end_of_turn",
			Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, YouControl: true, Extra: []string{"another"}},
		})
	}
	vividEmit(gs, "Glister Bairn", perm.Controller, x)
}

func vividElementalSpectacleResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	src := &gameengine.Permanent{Card: item.Card, Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
	x := vividX(gs, seat)
	if x > 0 {
		pt := [2]int{5, 5}
		gameengine.ResolveEffect(gs, src, &gameast.CreateToken{
			Count: *gameast.NumInt(x),
			PT:    &pt,
			Types: []string{"creature", "elemental"},
			Color: []string{"R", "G"},
		})
	}
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && !p.PhasedOut && p.IsCreature() {
			n++
		}
	}
	if n > 0 {
		gameengine.GainLife(gs, seat, n, "Elemental Spectacle")
	}
	vividEmit(gs, "Elemental Spectacle", seat, x)
}
