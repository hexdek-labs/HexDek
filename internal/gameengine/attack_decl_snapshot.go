package gameengine

// attack_decl_snapshot.go — a permanent that enters after attackers are
// declared never sees that declaration.
//
// Tape r18 g1703 #1442-#1456: Sin's attack trigger (a per_card handler,
// dispatched synchronously inside fireAttackTriggers) created a Horizon
// Explorer token; the "whenever you attack" pass ran afterwards over the
// live battlefield, so the token fired "you_attack attackers=6" and made a
// Lander. An attack trigger triggers on the declaration (CR 508.1m; 603.2):
// only objects already on the battlefield then can see it. The observer
// passes now skip permanents that were not there at the declaration.
//
// Every permanent on the battlefield is stamped with a fresh epoch; the
// stamp lives on the permanent (a map on the GameState would keep dead
// permanents reachable, the r73 shape).

// snapshotAttackDeclaration stamps every permanent now on the battlefield
// and returns a restore func for defer.
func snapshotAttackDeclaration(gs *GameState) func() {
	prev := gs.attackDeclEpoch
	gs.attackDeclSeq++
	epoch := gs.attackDeclSeq
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil {
				p.attackDeclStamp = epoch
			}
		}
	}
	gs.attackDeclEpoch = epoch
	return func() { gs.attackDeclEpoch = prev }
}

// presentAtAttackDeclaration reports whether p was on the battlefield when
// attackers were declared (always true outside the attack dispatch).
func presentAtAttackDeclaration(gs *GameState, p *Permanent) bool {
	if gs == nil || gs.attackDeclEpoch == 0 || p == nil {
		return true
	}
	return p.attackDeclStamp == gs.attackDeclEpoch
}
