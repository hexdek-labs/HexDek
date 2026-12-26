package gameengine

import "sync"

// percard_activation_policy.go — legality and X choice for activated
// abilities whose effect a per_card handler owns, where the target lives
// somewhere the AST doesn't describe.
//
// Gelatinous Cube's Dissolve ("{X}{B}: Put target creature card with mana
// value X exiled with this creature into its owner's graveyard") was
// activated with nothing exiled with the Cube, so there was no legal
// target (CR 602.2b), and with X = the most the pool afforded, which
// almost never equals the exiled card's mana value (tape r3 g201 #771,
// r6 g501 #753-756: mana spent, per_card_failed every time). A per_card
// file registers a policy here: TargetsAvailable gates the AI's option
// builder and ActivateAbility; ChooseX picks X (given the largest X the
// pool affords), ok=false when no X gives a legal target.

// ActivationPolicy is one activated ability's legality / X policy.
type ActivationPolicy struct {
	TargetsAvailable func(gs *GameState, seatIdx int, perm *Permanent) bool
	ChooseX          func(gs *GameState, perm *Permanent, maxX int) (int, bool)
}

var (
	activationPoliciesMu sync.RWMutex
	activationPolicies   = map[string]map[int]ActivationPolicy{}
)

// RegisterActivationPolicy sets the policy for cardName's activated
// ability at abilityIdx (its index in Card.AST.Abilities).
func RegisterActivationPolicy(cardName string, abilityIdx int, p ActivationPolicy) {
	activationPoliciesMu.Lock()
	defer activationPoliciesMu.Unlock()
	m := activationPolicies[cardName]
	if m == nil {
		m = map[int]ActivationPolicy{}
		activationPolicies[cardName] = m
	}
	m[abilityIdx] = p
}

func activationPolicyFor(perm *Permanent, abilityIdx int) (ActivationPolicy, bool) {
	if perm == nil || perm.Card == nil {
		return ActivationPolicy{}, false
	}
	activationPoliciesMu.RLock()
	defer activationPoliciesMu.RUnlock()
	p, ok := activationPolicies[perm.Card.DisplayName()][abilityIdx]
	return p, ok
}

// activationPolicyTargets: (available, known). known=false when no policy
// says anything about targets.
func activationPolicyTargets(gs *GameState, seatIdx int, perm *Permanent, abilityIdx int) (bool, bool) {
	p, ok := activationPolicyFor(perm, abilityIdx)
	if !ok || p.TargetsAvailable == nil {
		return true, false
	}
	return p.TargetsAvailable(gs, seatIdx, perm), true
}
