package gameengine

// combat_lifelink_batch.go — one life-gain event per lifelink source per
// combat damage step.
//
// CR 510.2: all combat damage in a step is dealt simultaneously.
// CR 119.9: "whenever [a player] gains life" means "whenever a SOURCE
// causes [a player] to gain life". CR 702.15e: multiple lifelink sources
// dealing damage at the same time cause SEPARATE life-gain events.
// Together: a single lifelink creature that tramples over a blocker or is
// double-blocked causes ONE life-gain event for the total it dealt.
//
// The combat damage helpers used to call GainLife once per damage
// recipient, so every "whenever you gain life" payoff (Ajani's
// Pridemate, Archangel of Thune, Field-Tested Frying Pan, …) triggered
// once per recipient. DealCombatDamageStep now opens a batch; the
// helpers accumulate per source, and the batch flushes one GainLife per
// source, in first-damage order, when the step's damage is all dealt.
// Outside a batch (direct helper callers) gains are applied immediately,
// exactly as before.

type combatLifelinkEntry struct {
	src    *Permanent
	seat   int
	name   string
	amount int
}

type combatLifelinkBatch struct {
	entries []*combatLifelinkEntry
}

func beginCombatLifelinkBatch(gs *GameState) *combatLifelinkBatch {
	prev := gs.combatLifelink
	gs.combatLifelink = &combatLifelinkBatch{}
	return prev
}

func endCombatLifelinkBatch(gs *GameState, prev *combatLifelinkBatch) {
	b := gs.combatLifelink
	gs.combatLifelink = prev
	if b == nil {
		return
	}
	for _, e := range b.entries {
		GainLife(gs, e.seat, e.amount, e.name)
	}
}

// gainCombatLifelink records (or, outside a batch, applies) the life
// gained from `amount` combat damage dealt by lifelink source `src`.
// The controller is captured at damage time (CR 702.15b).
func gainCombatLifelink(gs *GameState, src *Permanent, amount int) {
	if gs == nil || src == nil || src.Card == nil || amount <= 0 {
		return
	}
	b := gs.combatLifelink
	if b == nil {
		GainLife(gs, src.Controller, amount, src.Card.DisplayName())
		return
	}
	for _, e := range b.entries {
		if e.src == src && e.seat == src.Controller {
			e.amount += amount
			return
		}
	}
	b.entries = append(b.entries, &combatLifelinkEntry{
		src: src, seat: src.Controller, name: src.Card.DisplayName(), amount: amount,
	})
}
