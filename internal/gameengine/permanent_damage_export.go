package gameengine

// permanent_damage_export.go — exported forms of two engine helpers for
// per_card spells whose text is "<creature> deals damage equal to its
// power to <creature>" (Signature Slam).

// DealDamageByPermanent: source deals amount noncombat damage to target
// through the fight/bite path (replacement, prevention, deathtouch,
// lifelink, deals-damage triggers).
func DealDamageByPermanent(gs *GameState, source, target *Permanent, amount int) {
	dealFightDamage(gs, source, target, amount)
}

// PermanentIsModified: p has a counter, an Equipment, or an Aura its
// controller controls attached (the "modified" reminder text).
func PermanentIsModified(gs *GameState, p *Permanent) bool {
	return permanentIsModified(gs, p)
}
