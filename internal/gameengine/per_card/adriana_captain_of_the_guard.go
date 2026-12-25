package per_card

// registerAdrianaCaptainOfTheGuard — Adriana, Captain of the Guard.
//
// Oracle text:
//
//	{3}{R}{W}
//	Legendary Creature — Human Knight
//	Melee (Whenever this creature attacks, it gets +1/+1 until end of
//	turn for each opponent you attacked this combat.)
//	Other creatures you control have melee.
//
// No per_card handler: the engine runs melee for every attacker that has
// it (ApplyMelee, keywords_combat.go) and the "other creatures you control
// have melee" static grants it (keyword_grant, #1408). The handler that
// used to live here pumped EVERY attacking creature once per attacking
// creature, on top of the engine's melee (its "active_seat" gate read a
// key the attack event doesn't carry, so it fired for seat 0's attacks),
// and put an empty trigger on the stack for each other attacker (#1465).
func registerAdrianaCaptainOfTheGuard(r *Registry) {}
