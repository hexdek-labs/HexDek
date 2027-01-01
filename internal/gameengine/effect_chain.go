package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// effect_chain.go — #1290: amounts that refer back to an earlier part of
// the same resolution.
//
//	Feed the Swarm      "Destroy target creature … You lose life equal to
//	                     that permanent's mana value."
//	Gray Merchant       "… each opponent loses X life … You gain life equal
//	                     to the life lost this way."
//	Too Greedily, Too Deep "Put target creature card … onto the battlefield
//	                     … That creature deals damage equal to its power …"
//	Kaya's −5 / Varina  "… you gain that much life."
//
// astload rewrites the exporter's "var" for these into ScalingAmounts
// (object_stat, life_lost_this_way, damage_dealt_this_way, that_much). They
// are evaluated against a small record kept on the resolving stack item:
// the object the previous effect acted on (as it last existed — CR 608.2h
// uses last known information for an object that left), and running
// totals of life lost and damage dealt. The record lives exactly as long
// as one resolution, so nothing leaks into the next spell or ability.

type chainObject struct {
	power, toughness, manaValue int
	perm                        *Permanent
	card                        *Card
}

type effectChain struct {
	objects       []chainObject // most recent last
	sacrificed    []chainObject
	lifeLost      int
	damageDealt   int
	lastAmount    int
	hasLastAmount bool
	// chosenAmount is the number a player chose for "any number" / "any
	// amount" earlier in this resolution (amount_choice.go), read by a
	// following "var" amount or "for each ... this way".
	chosenAmount    int
	hasChosenAmount bool
	// lookRest are the cards a "look at that many cards ... put one of
	// those cards into your hand" left on top of the library, for a
	// following "exile the rest".
	lookRest []*Card
	// counteredSeat is seat+1 of the controller of the spell this
	// resolution countered ("Its controller creates two Treasure tokens"),
	// 0 when nothing was countered.
	counteredSeat int
	// counterTargetSeat is seat+1 of the controller of the spell a
	// counterspell in this resolution targeted, countered or not ("deals X
	// damage to that spell's controller"); unlessPaid is 1 when that
	// controller paid the "unless" cost, 2 when they didn't, 0 when there
	// was no unless cost (counter_unless_riders.go).
	counterTargetSeat int
	unlessPaid        int
	// createdTokens are the tokens the most recent create-token effect
	// of this resolution made ("… Sacrifice it at the beginning of the
	// next end step"; delayed_rider.go).
	createdTokens []*Permanent
	// returned are the permanents this resolution's Reanimate put onto
	// the battlefield ("Exile those creatures at the beginning of your
	// next upkeep"; reanimate_those.go).
	returned []*Permanent
}

// chainRecordCountered notes the controller of a spell this resolution
// countered.
func chainRecordCountered(gs *GameState, seat int) {
	if ch := currentChain(gs); ch != nil && seat >= 0 {
		ch.counteredSeat = seat + 1
	}
}

// currentChain returns the chain record of the innermost resolving stack
// item, or nil outside a resolution.
func currentChain(gs *GameState) *effectChain {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return nil
	}
	if it.chain == nil {
		it.chain = &effectChain{}
	}
	return it.chain
}

func snapshotPerm(p *Permanent) chainObject {
	return chainObject{power: p.Power(), toughness: p.Toughness(), manaValue: p.ManaValue(), perm: p, card: p.Card}
}

func snapshotCard(c *Card) chainObject {
	return chainObject{power: c.BasePower, toughness: c.BaseToughness, manaValue: c.EffectiveCMC(), card: c}
}

// chainRecordPerms notes the permanents an effect is about to act on.
// Call BEFORE the permanents move, so the snapshot is last known info.
func chainRecordPerms(gs *GameState, perms []*Permanent) {
	ch := currentChain(gs)
	if ch == nil {
		return
	}
	for _, p := range perms {
		if p != nil && p.Card != nil {
			ch.objects = append(ch.objects, snapshotPerm(p))
		}
	}
}

func chainRecordSacrificed(gs *GameState, p *Permanent) {
	ch := currentChain(gs)
	if ch == nil || p == nil || p.Card == nil {
		return
	}
	o := snapshotPerm(p)
	ch.sacrificed = append(ch.sacrificed, o)
	ch.objects = append(ch.objects, o)
}

func chainRecordCard(gs *GameState, c *Card) {
	ch := currentChain(gs)
	if ch == nil || c == nil {
		return
	}
	ch.objects = append(ch.objects, snapshotCard(c))
}

func chainAddLifeLost(gs *GameState, n int) {
	if ch := currentChain(gs); ch != nil && n > 0 {
		ch.lifeLost += n
	}
}

func chainAddDamage(gs *GameState, n int) {
	if ch := currentChain(gs); ch != nil && n > 0 {
		ch.damageDealt += n
	}
}

// chainSetAmount records what an effect actually did, for a following
// "that much".
func chainSetAmount(gs *GameState, n int) {
	if ch := currentChain(gs); ch != nil {
		ch.lastAmount = n
		ch.hasLastAmount = true
	}
}

// chainSetChosenAmount records the number a player chose for an "any
// number" / "any amount" clause; a following "that much" reads it too.
func chainSetChosenAmount(gs *GameState, n int) {
	if ch := currentChain(gs); ch != nil {
		ch.lastAmount, ch.hasLastAmount = n, true
		ch.chosenAmount, ch.hasChosenAmount = n, true
	}
}

// chainChosenAmount is the number chosen for an "any number" clause
// earlier in this resolution.
func chainChosenAmount(gs *GameState) (int, bool) {
	if ch := currentChain(gs); ch != nil && ch.hasChosenAmount {
		return ch.chosenAmount, true
	}
	// ... or the number paid for an "any number" additional cost as the
	// resolving spell was cast (any_number_additional_cost.go).
	if gs != nil && len(gs.resolvingItems) > 0 {
		if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil && it.CostMeta != nil {
			if n, ok := it.CostMeta[costMetaAnyNumberPaid].(int); ok {
				return n, true
			}
		}
	}
	return 0, false
}

// evalChainScaling evaluates the #1290 scaling kinds. ok=false means the
// kind is not one of them.
func evalChainScaling(gs *GameState, src *Permanent, sa *gameast.ScalingAmount) (int, bool) {
	switch sa.ScalingKind {
	case "die_result":
		// "draw cards equal to the result", "put X counters ..., where X
		// is the result" (astload var_amounts.go): the most recent die
		// roll, which the rolling sentence of the same ability made.
		if gs == nil {
			return 0, true
		}
		return gs.lastDieRoll, true
	case "life_lost_this_way":
		if ch := currentChain(gs); ch != nil {
			return ch.lifeLost, true
		}
		return 0, true
	case "chosen_amount":
		// "you gain 2 life for each permanent sacrificed this way": per ×
		// the number chosen for the "any number" clause before it
		// (amount_choice.go; astload var_amounts.go).
		n, _ := chainChosenAmount(gs)
		per := 1
		if len(sa.Args) > 0 {
			switch v := sa.Args[0].(type) {
			case int:
				per = v
			case float64:
				per = int(v)
			}
		}
		return n * per, true
	case "damage_dealt_this_way":
		if ch := currentChain(gs); ch != nil {
			return ch.damageDealt, true
		}
		return 0, true
	case "that_much":
		// A triggered ability's own event amount ("whenever this creature
		// deals damage, you gain that much life") — innermost item only,
		// so an outer frame's event never answers for an inner ability.
		if n := len(gs.resolvingItems); n > 0 {
			if it := gs.resolvingItems[n-1]; it != nil && it.HasEventCtx {
				return it.EventAmount, true
			}
		}
		if ch := currentChain(gs); ch != nil && ch.hasLastAmount {
			return ch.lastAmount, true
		}
		return 0, true
	case "object_stat":
		stat, whose := "", ""
		if len(sa.Args) > 0 {
			stat, _ = sa.Args[0].(string)
		}
		if len(sa.Args) > 1 {
			whose, _ = sa.Args[1].(string)
		}
		o, ok := chainStatObject(gs, src, whose)
		if !ok {
			return 0, true
		}
		switch stat {
		case "power":
			return o.power, true
		case "toughness":
			return o.toughness, true
		case "mana_value":
			return o.manaValue, true
		}
		return 0, true
	}
	return 0, false
}

func chainStatObject(gs *GameState, src *Permanent, whose string) (chainObject, bool) {
	selfObj := func() (chainObject, bool) {
		if src == nil || src.Card == nil || !isRealPermanentSource(gs, src) {
			return chainObject{}, false
		}
		return snapshotPerm(src), true
	}
	ch := currentChain(gs)
	switch whose {
	case "self":
		return selfObj()
	case "sacrificed":
		if ch != nil && len(ch.sacrificed) > 0 {
			return ch.sacrificed[len(ch.sacrificed)-1], true
		}
		if p := costSacrificedPerm(gs); p != nil {
			return snapshotPerm(p), true
		}
		return chainObject{}, false
	case "target":
		return announcedTargetObject(gs)
	}
	// referent / referent_or_self
	if ch != nil && len(ch.objects) > 0 {
		return ch.objects[len(ch.objects)-1], true
	}
	// The trigger's event object: "whenever another creature you control
	// dies, you gain life equal to its toughness" — the creature that died
	// (its last known information, CR 608.2h), not the observer.
	if p := resolvingTriggerEventObject(gs); p != nil && p.Card != nil {
		return snapshotPerm(p), true
	}
	if p := costSacrificedPerm(gs); p != nil {
		return snapshotPerm(p), true
	}
	if o, ok := announcedTargetObject(gs); ok {
		return o, true
	}
	if whose == "referent_or_self" {
		return selfObj()
	}
	return chainObject{}, false
}

// isRealPermanentSource: src is a permanent (or the last known state of
// one), not the transient stand-in ResolveStackTop builds for a spell.
func isRealPermanentSource(gs *GameState, src *Permanent) bool {
	if n := len(gs.resolvingItems); n > 0 {
		if it := gs.resolvingItems[n-1]; it != nil && it.Source == nil && it.Card != nil && it.Card == src.Card {
			return isPermanentSpell(it.Card)
		}
	}
	return true
}

// costSacrificedPerm is the permanent sacrificed to pay the resolving
// ability's cost ("{1}, Sacrifice another creature: You gain life equal to
// the sacrificed creature's toughness").
func costSacrificedPerm(gs *GameState) *Permanent {
	if n := len(gs.resolvingItems); n > 0 {
		if it := gs.resolvingItems[n-1]; it != nil && it.CostMeta != nil {
			if p, ok := it.CostMeta["sacrificed_perm"].(*Permanent); ok && p != nil && p.Card != nil {
				return p
			}
		}
	}
	return nil
}

// announcedTargetObject: the first permanent / card / spell target the
// resolving item announced.
func announcedTargetObject(gs *GameState) (chainObject, bool) {
	for _, t := range gs.announcedTargets {
		switch {
		case t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent.Card != nil:
			return snapshotPerm(t.Permanent), true
		case t.Stack != nil && t.Stack.Card != nil:
			return snapshotCard(t.Stack.Card), true
		case t.Card != nil:
			return snapshotCard(t.Card), true
		}
	}
	return chainObject{}, false
}

// chainReferentPermanent is the most recent object of the resolution if it
// is a permanent still on the battlefield.
// chainReferentController is the controller of the object the current
// resolution last acted on, by last known information (it may have left
// the battlefield).
func chainReferentController(gs *GameState) (int, bool) {
	ch := currentChain(gs)
	if ch == nil || len(ch.objects) == 0 {
		return -1, false
	}
	p := ch.objects[len(ch.objects)-1].perm
	if p == nil || p.Controller < 0 || p.Controller >= len(gs.Seats) {
		return -1, false
	}
	return p.Controller, true
}

func chainReferentPermanent(gs *GameState) *Permanent {
	ch := currentChain(gs)
	if ch == nil || len(ch.objects) == 0 {
		return nil
	}
	p := ch.objects[len(ch.objects)-1].perm
	if p == nil || !permanentOnBattlefield(gs, p) {
		return nil
	}
	return p
}
