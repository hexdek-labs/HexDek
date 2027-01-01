package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// must_attack.go — "target creature attacks this turn if able" (Boiling
// Blood, Into the Fray, Courtly Provocateur, Heckling Fiends; exported as
// must_attack ["eot"]) and "<this creature> attacks each combat if able"
// (attacks_each_combat). Both wrote flags nothing read: the attack
// requirement (CR 508.1d) only knew goad. The requirement now reads them:
// must_attack_turn holds the turn (+1) the requirement applies to;
// must_attack is the standing "each combat" requirement.

const mustAttackTurnFlag = "must_attack_turn"

// requireAttackThisTurn makes p attack this turn if able.
func requireAttackThisTurn(gs *GameState, p *Permanent) {
	if gs == nil || p == nil {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[mustAttackTurnFlag] = gs.Turn + 1
	gs.LogEvent(Event{Kind: "must_attack", Seat: p.Controller, Source: p.Card.DisplayName(),
		Details: map[string]interface{}{"rule": "508.1d", "duration": "this_turn"}})
}

// hasFlagAttackRequirement: p must attack this combat if able because of
// an "attacks this turn / each combat if able" effect.
func hasFlagAttackRequirement(gs *GameState, p *Permanent) bool {
	if p == nil {
		return false
	}
	if p.Flags != nil && (p.Flags["must_attack"] > 0 || (gs != nil && p.Flags[mustAttackTurnFlag] == gs.Turn+1)) {
		return true
	}
	// "This creature attacks each combat if able" printed as a static
	// (Bloodrock Cyclops, Juggernaut's kin).
	if p.Card != nil && p.Card.AST != nil && (gs == nil || !gs.HasLostAllAbilities(p)) {
		for _, ab := range p.Card.AST.Abilities {
			if st, ok := ab.(*gameast.Static); ok && st.Condition == nil && st.Modification != nil &&
				st.Modification.ModKind == "attacks_each_combat" {
				return true
			}
		}
	}
	return false
}

// resolveMustAttackTarget: the announced target creature (else none).
func resolveMustAttackTarget(gs *GameState, src *Permanent) bool {
	for _, t := range gs.announcedTargets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) && gs.IsCreatureOf(t.Permanent) {
			requireAttackThisTurn(gs, t.Permanent)
			return true
		}
	}
	return false
}
