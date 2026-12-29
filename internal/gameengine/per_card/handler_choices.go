package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// handler_choices.go: what several handlers need to say one sentence of card
// text: register it, choose what its controller would want, carry it out.

// ownETB registers an enters handler that replaces the parsed trigger.
func ownETB(r *Registry, name string, f ETBHandler) {
	r.OnETB(name, f)
	r.OwnsETBTrigger(name)
}

// onDeath registers f for the card's own death.
func onDeath(r *Registry, name string, f TriggerHandler) {
	r.OnTriggerIf(name, "creature_dies", f, eventIsOwn)
}

var activationHandlers = map[string]map[int]TriggerHandler{}

// onActivation registers f for one activated ability of the card, replacing
// the parsed effect. useful (nil: always) tells the turn driver whether using
// it now would do anything worthwhile. The registry drops a second handler
// built from the same literal, so a card's abilities share one.
func onActivation(r *Registry, name string, idx int, useful func(*gameengine.GameState, *gameengine.Permanent) bool, f TriggerHandler) {
	if activationHandlers[name] == nil {
		activationHandlers[name] = map[int]TriggerHandler{}
		r.OnActivated(name, func(gs *gameengine.GameState, src *gameengine.Permanent, i int, ctx map[string]interface{}) {
			if h := activationHandlers[name][i]; h != nil {
				h(gs, src, ctx)
			}
		})
	}
	activationHandlers[name][idx] = f
	r.OwnsActivatedEffect(name, idx)
	if useful == nil {
		return
	}
	prev := gameengine.ActivationUseful[name]
	gameengine.ActivationUseful[name] = func(gs *gameengine.GameState, p *gameengine.Permanent, i int) bool {
		if i == idx {
			return useful(gs, p)
		}
		return prev == nil || prev(gs, p, i)
	}
}

// castUseful tells the turn driver when casting the card would do something
// worthwhile.
func castUseful(name string, f func(gs *gameengine.GameState, seat int, c *gameengine.Card) bool) {
	gameengine.CastUseful[name] = f
}

// notOnItsOwn is for cards that only make sense in response to something.
func notOnItsOwn(*gameengine.GameState, int, *gameengine.Card) bool { return false }

func opponentHasCreature(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
	return bestCreatureOf(gs, seat, gs.LivingOpponents(seat), nil) != nil
}

func hasCreatureType(gs *gameengine.GameState, p *gameengine.Permanent, t string) bool {
	return p != nil && p.Card != nil && (gs.HasTypeOf(p, t) || cardHasKeyword(p.Card, "changeling"))
}

func canBeTargetedBy(gs *gameengine.GameState, p *gameengine.Permanent, bySeat int) bool {
	if p == nil || p.Card == nil || p.PhasedOut || gs.HasKeywordOf(p, "shroud") {
		return false
	}
	return p.Controller == bySeat || !gs.HasKeywordOf(p, "hexproof")
}

func creatureWorth(gs *gameengine.GameState, p *gameengine.Permanent) int {
	return 3*gs.PowerOf(p) + gs.ToughnessOf(p) + 2*cardCMC(p.Card)
}

// bestCreatureOf returns the most valuable creature on the given seats that
// bySeat can target and keep accepts (nil keep = any).
func bestCreatureOf(gs *gameengine.GameState, bySeat int, seats []int, keep func(*gameengine.Permanent) bool) *gameengine.Permanent {
	var best *gameengine.Permanent
	for _, i := range seats {
		if gs.Seats[i] == nil {
			continue
		}
		for _, p := range gs.Seats[i].Battlefield {
			if p == nil || !p.IsCreature() || !canBeTargetedBy(gs, p, bySeat) || keep != nil && !keep(p) {
				continue
			}
			if best == nil || creatureWorth(gs, p) > creatureWorth(gs, best) {
				best = p
			}
		}
	}
	return best
}

// announcedCreatureOrBest is the spell's announced creature target, else the best
// opposing one.
func announcedCreatureOrBest(gs *gameengine.GameState, item *gameengine.StackItem, keep func(*gameengine.Permanent) bool) *gameengine.Permanent {
	for _, t := range item.Targets {
		if p := t.Permanent; p != nil && p.Controller != item.Controller && p.IsCreature() && (keep == nil || keep(p)) {
			return p
		}
	}
	return bestCreatureOf(gs, item.Controller, gs.LivingOpponents(item.Controller), keep)
}

func spellAsSource(item *gameengine.StackItem) *gameengine.Permanent {
	return &gameengine.Permanent{Card: item.Card, Controller: item.Controller, Owner: item.Controller, Flags: map[string]int{}}
}

// castForFree casts card from zone without paying its mana cost. Instants and
// sorceries are exiled afterwards when exile is set.
func castForFree(gs *gameengine.GameState, seat int, card *gameengine.Card, zone, source string, exile bool) bool {
	if card == nil || gameengine.CardHasCounterSpell(card) && len(gs.Stack) == 0 {
		return false
	}
	if blocked, _ := gameengine.SpellCapBlocksCast(gs, seat, card); blocked {
		return false
	}
	g := gameengine.NewFreeCastFromExilePermission(seat, source)
	g.Zone, g.ExileOnResolve = zone, exile
	gameengine.RegisterZoneCastGrant(gs, card, g)
	if _, err := gameengine.CastFromZone(gs, seat, card, zone, g, nil); err != nil {
		gameengine.RemoveZoneCastGrant(gs, card)
		return false
	}
	return true
}

// castBestForFree tries the matching cards from the most expensive down.
func castBestForFree(gs *gameengine.GameState, seat int, cards []*gameengine.Card, zone, source string, exile bool, keep func(*gameengine.Card) bool) *gameengine.Card {
	tried := map[*gameengine.Card]bool{}
	for {
		c := bestCardBy(cards, func(c *gameengine.Card) bool { return !tried[c] && !cardHasType(c, "land") && keep(c) })
		if c == nil {
			return nil
		}
		tried[c] = true
		if castForFree(gs, seat, c, zone, source, exile) {
			return c
		}
	}
}

func allGraveyardCards(gs *gameengine.GameState) (out []*gameengine.Card) {
	for _, s := range gs.Seats {
		if s != nil && !s.LeftGame {
			out = append(out, s.Graveyard...)
		}
	}
	return
}

func attachEquipment(gs *gameengine.GameState, eq, target *gameengine.Permanent) {
	if eq == nil || target == nil || eq == target || eq.AttachedTo == target {
		return
	}
	eq.AttachedTo = target
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(gameengine.Event{Kind: "attach", Seat: target.Controller, Source: eq.Card.DisplayName(),
		Details: map[string]interface{}{"attached_to": target.Card.DisplayName()}})
}

func putCounters(gs *gameengine.GameState, p *gameengine.Permanent, kind string, n int) {
	if p == nil || n <= 0 {
		return
	}
	if m, cancelled := gameengine.FirePutCounterEvent(gs, p, kind, n, p); !cancelled && m > 0 {
		p.AddCounter(kind, m)
	}
	gs.InvalidateCharacteristicsCache()
}

// takeControl gives seat control of p: until end of turn (untapped, hasty), or
// for as long as source stays on the battlefield.
func takeControl(gs *gameengine.GameState, p *gameengine.Permanent, seat int, source *gameengine.Permanent) bool {
	if p == nil {
		return false
	}
	prev := p.Controller
	if !gameengine.ApplyControlChange(gs, p, seat) {
		return false
	}
	if source != nil {
		gameengine.RegisterSourceControlGrant(gs, p, prev, source.Timestamp)
	} else {
		gameengine.RegisterTempControlGrant(gs, p, prev)
		gameengine.UntapPermanent(gs, p, "gain control")
		grantKeywordUntilEOT(gs, p, "haste")
	}
	gs.LogEvent(gameengine.Event{Kind: "gain_control", Seat: seat, Source: p.Card.DisplayName(),
		Details: map[string]interface{}{"from": prev}})
	return true
}

// damagePlayer deals damage from a named source to a player.
func damagePlayer(gs *gameengine.GameState, seat, n int, source string) {
	if n > 0 {
		gameengine.DealDamage(gs, seat, n, source)
	}
}

// sacrificeAtNextEndStep sacrifices p at the beginning of the next end step.
func sacrificeAtNextEndStep(gs *gameengine.GameState, p *gameengine.Permanent, name string) {
	gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
		TriggerAt: "next_end_step", ControllerSeat: p.Controller, SourceCardName: name, OneShot: true,
		EffectFn: func(gs *gameengine.GameState) {
			if gameengine.IsEffectivelyOnBattlefield(gs, p) {
				gameengine.SacrificePermanent(gs, p, name)
			}
		},
	})
}

// biggestOpponent is the living opponent with the most life and power on board.
func biggestOpponent(gs *gameengine.GameState, seat int) int {
	best := -1
	score := func(i int) int {
		n := gs.Seats[i].Life
		for _, p := range gs.Seats[i].Battlefield {
			if p != nil && p.IsCreature() && !p.PhasedOut {
				n += 2 * gs.PowerOf(p)
			}
		}
		return n
	}
	for _, o := range gs.LivingOpponents(seat) {
		if best < 0 || score(o) > score(best) {
			best = o
		}
	}
	return best
}

func mintCardCopy(gs *gameengine.GameState, card *gameengine.Card, seat int) *gameengine.Permanent {
	toks := mintTokens(gs, seat, 1, nil, false, func() *gameengine.Card {
		return gameengine.MintTokenAsCopyOf(gs, card, seat, "")
	})
	if len(toks) == 0 {
		return nil
	}
	return toks[0]
}

func eventIsOwn(_ *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	return ctx["perm"] == perm
}

func isOwnTurn(gs *gameengine.GameState, perm *gameengine.Permanent, _ map[string]interface{}) bool {
	return gs.Active == perm.Controller
}

// exileSelfForGraveyardCard is "you may exile it. If you do, <move another card
// from your graveyard>" on a creature that just died.
func exileSelfForGraveyardCard(gs *gameengine.GameState, p *gameengine.Permanent, dest string) {
	seat := p.Controller
	best := bestCardBy(gs.Seats[seat].Graveyard, func(c *gameengine.Card) bool { return c != p.Card })
	if best == nil || !cardInZone(gs.Seats[p.Card.Owner].Graveyard, p.Card) {
		return
	}
	gameengine.MoveCard(gs, p.Card, p.Card.Owner, "graveyard", "exile", p.Card.DisplayName())
	gameengine.MoveCard(gs, best, seat, "graveyard", dest, p.Card.DisplayName())
}

func bestDeadCreature(gs *gameengine.GameState, seats []int) *gameengine.Card {
	var all []*gameengine.Card
	for _, i := range seats {
		all = append(all, gs.Seats[i].Graveyard...)
	}
	return bestCardBy(all, func(c *gameengine.Card) bool { return cardHasType(c, "creature") })
}

func tapByEffect(gs *gameengine.GameState, p *gameengine.Permanent, source string) {
	if p == nil || p.Tapped {
		return
	}
	p.Tapped = true
	gs.LogEvent(gameengine.Event{Kind: "tap", Seat: p.Controller, Source: source, Details: map[string]interface{}{"target_card": p.Card.DisplayName()}})
}
