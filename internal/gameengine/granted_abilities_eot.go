package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_abilities_eot.go — "<subject> gets +N/+M and gains <keywords>
// and \"<ability>\" until end of turn": Feign Death ("Until end of turn,
// target creature gains 'When this creature dies, return it to the
// battlefield tapped under its owner's control with a +1/+1 counter on
// it.'"), Showstopper, Driven // Despair, Lightning Volley, Hunter's
// Prowess, Psychic Trance and ~60 more.
//
// The exporter compiles the sentence into one grant_abilities node:
//
//	args[0] subject filter, args[1] duration ("until_end_of_turn"),
//	args[2] / args[3] power / toughness delta, args[4] keywords,
//	args[5] the quoted triggered / activated abilities, parsed like any
//	printed ability, args[6] their texts.
//
// The subject is picked once. Each object gets the P/T delta and the
// keywords the way every until-end-of-turn pump does (Modifications,
// GrantedAbilities), and the quoted abilities become its own abilities
// for the rest of the turn (CR 613.1f, layer 6): they are kept in
// Permanent.TempAbilities and put on the permanent's own AST after its
// printed abilities, the same per-permanent AST borrowed abilities use
// (borrowed_activated.go). Everything that fires a trigger, offers an
// activation or resolves an ability then reads a granted ability exactly
// as a printed one, with the permanent as its source ("this creature").
// They go in the cleanup step (CR 514.2) and when the permanent leaves
// the battlefield (it becomes a new object, CR 400.7); a "when this
// creature dies" ability still triggers, since leaves-the-battlefield
// abilities look back at the permanent as it last existed (CR 603.10a).

const grantAbilitiesKind = "grant_abilities"

func resolveGrantAbilities(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || e == nil || len(e.Args) < 6 {
		return false
	}
	var f gameast.Filter
	switch v := e.Args[0].(type) {
	case *gameast.Filter:
		if v == nil {
			return false
		}
		f = *v
	case gameast.Filter:
		f = v
	default:
		return false
	}
	if d, _ := e.Args[1].(string); d != "until_end_of_turn" {
		return false
	}
	pow, _ := e.Args[2].(int)
	tough, _ := e.Args[3].(int)
	var kws []string
	if l, ok := e.Args[4].([]interface{}); ok {
		for _, x := range l {
			if s, ok := x.(string); ok && s != "" {
				kws = append(kws, strings.ToLower(s))
			}
		}
	}
	var abilities []gameast.Ability
	if l, ok := e.Args[5].([]interface{}); ok {
		for _, x := range l {
			switch a := x.(type) {
			case *gameast.Triggered, *gameast.Activated:
				abilities = append(abilities, a.(gameast.Ability))
			}
		}
	}
	if len(abilities) == 0 {
		return false
	}
	seat := controllerSeat(src)
	for _, t := range grantAbilitiesSubjects(gs, src, f) {
		p := t.Permanent
		if t.Kind != TargetKindPermanent || p == nil || p.Card == nil || p.PhasedOut || !permanentOnBattlefield(gs, p) {
			continue
		}
		if pow != 0 || tough != 0 {
			p.Modifications = append(p.Modifications, Modification{
				Power: pow, Toughness: tough, Duration: "until_end_of_turn", Timestamp: gs.NextTimestamp(),
			})
		}
		p.GrantedAbilities = append(p.GrantedAbilities, kws...)
		GrantTempAbilities(gs, p, abilities)
		gs.LogEvent(Event{
			Kind: "grant_ability", Seat: seat, Source: sourceName(src),
			Details: map[string]interface{}{
				"target_card": p.Card.DisplayName(),
				"power":       pow,
				"toughness":   tough,
				"keywords":    kws,
				"abilities":   len(abilities),
				"duration":    "until_end_of_turn",
				"rule":        "613.1f",
			},
		})
	}
	gs.InvalidateCharacteristicsCache()
	return true
}

// grantAbilitiesSubjects picks the objects a grant_abilities node names.
// A spell's "that creature" after "Choose target creature" (Malakir
// Rebirth) has no earlier sentence that acted on the creature, so the
// pronoun finds nothing (or the spell itself, which is not on the
// battlefield); it then means the creature the spell targets.
func grantAbilitiesSubjects(gs *GameState, src *Permanent, f gameast.Filter) []Target {
	ts := PickTarget(gs, src, f)
	if f.Base != "that_creature" && f.Base != "that creature" {
		return ts
	}
	if src != nil && IsEffectivelyOnBattlefield(gs, src) {
		return ts
	}
	for _, t := range ts {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src && permanentOnBattlefield(gs, t.Permanent) {
			return ts
		}
	}
	return PickTarget(gs, src, gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true})
}

// GrantTempAbilities gives p the abilities until end of turn.
func GrantTempAbilities(gs *GameState, p *Permanent, abilities []gameast.Ability) {
	if gs == nil || p == nil || p.Card == nil || len(abilities) == 0 {
		return
	}
	if p.Card.AST == nil {
		p.Card.AST = &gameast.CardAST{Name: p.Card.Name, GrantShell: true}
	}
	p.TempAbilities = append(p.TempAbilities, abilities...)
	refreshBorrowedActivated(gs, p)
}

// expireTempAbilities removes p's until-end-of-turn abilities (CR 514.2).
func expireTempAbilities(gs *GameState, p *Permanent) {
	if p == nil || len(p.TempAbilities) == 0 {
		return
	}
	p.TempAbilities = nil
	refreshBorrowedActivated(gs, p)
	dropGrantShell(p)
}

// dropGrantShell gives an object the engine lent an empty AST its "no
// AST" back once nothing rides on it.
func dropGrantShell(p *Permanent) {
	if p != nil && p.Card != nil && p.Card.AST != nil && p.Card.AST.GrantShell && len(p.Card.AST.Abilities) == 0 {
		p.Card.AST = nil
	}
}
