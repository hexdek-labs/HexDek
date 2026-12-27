package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

// nthSpellThisTurnTrigger is the trigger condition for "whenever you cast
// your second spell each turn" (opponentsOnly=false) and "whenever an
// opponent casts their first spell each turn" (opponentsOnly=true). With
// a non-nil kind it counts only spells of that kind ("their first
// noncreature spell", "your first instant or sorcery spell"), and the
// spell just cast must be of that kind.
//
// It is checked when the spell is cast. Checking at resolution put a
// trigger on the stack for every other spell that then did nothing (tape
// r13 g1202: Esper Sentinel triggered for S2's second and third
// noncreature spells), dropped a real trigger when another spell was cast
// in response, and handlers that counted their own trigger resolutions
// missed spells cast before the permanent entered. The cast is recorded
// (IncrementCastCount, RecordCast) before the cast triggers fire, so the
// just-cast spell is already counted.
func nthSpellThisTurnTrigger(n int, opponentsOnly bool, kind func(types []string) bool) TriggerCondition {
	return func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
		if gs == nil || perm == nil || ctx == nil {
			return false
		}
		caster, ok := ctx["caster_seat"].(int)
		if !ok || caster < 0 || caster >= len(gs.Seats) || gs.Seats[caster] == nil {
			return false
		}
		if opponentsOnly == (caster == perm.Controller) {
			return false
		}
		seat := gs.Seats[caster]
		if kind == nil {
			return seat.SpellsCastThisTurn == n
		}
		// The event itself (noncreature_spell_cast, instant_or_sorcery_cast)
		// already names the spell's kind when the ctx carries no card.
		if spell, _ := ctx["card"].(*gameengine.Card); spell != nil && !kind(spell.Types) {
			return false
		}
		count := 0
		for _, rec := range seat.Turn.Casts {
			if kind(rec.Types) {
				count++
			}
		}
		return count == n
	}
}

func typesHave(types []string, want string) bool {
	for _, t := range types {
		if t == want {
			return true
		}
	}
	return false
}

func noncreatureSpellKind(types []string) bool { return !typesHave(types, "creature") }

func instantOrSorcerySpellKind(types []string) bool {
	return typesHave(types, "instant") || typesHave(types, "sorcery")
}
