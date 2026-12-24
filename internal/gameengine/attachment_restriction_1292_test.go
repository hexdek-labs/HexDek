package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attachment_restriction_1292_test.go — #1292. aura_restriction /
// equip_restriction statics were log-only: Pacifism didn't stop its
// creature attacking or blocking, and Whispersilk Cloak granted neither
// unblockable nor shroud (tape g7 #2012-#2018).

func arPerm(gs *GameState, seat int, name string, types []string, abs ...gameast.Ability) *Permanent {
	c := &Card{Name: name, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2}
	if len(abs) > 0 {
		c.AST = &gameast.CardAST{Name: name, Abilities: abs}
	}
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func arStatic(kind, text, raw string) gameast.Ability {
	return &gameast.Static{Modification: &gameast.Modification{ModKind: kind, Args: []interface{}{text}}, Raw: raw}
}

func TestPacifism_StopsAttackAndBlock(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(29)), nil)
	bear := arPerm(gs, 1, "Bear", []string{"creature"})
	attacker := arPerm(gs, 0, "Attacker", []string{"creature"})
	if !canAttackGS(gs, bear) || !canBlockGS(gs, attacker, bear) {
		t.Fatal("setup: the bear should be able to attack and block")
	}
	paci := arPerm(gs, 0, "Pacifism", []string{"enchantment", "aura"},
		arStatic("aura_restriction", "attack or block", "enchanted creature can't attack or block"))
	paci.AttachedTo = bear
	if canAttackGS(gs, bear) {
		t.Fatal("a Pacified creature could attack")
	}
	if canBlockGS(gs, attacker, bear) {
		t.Fatal("a Pacified creature could block")
	}
}

func TestWhispersilkCloak_UnblockableAndShroud(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(29)), nil)
	bear := arPerm(gs, 0, "Bear", []string{"creature"})
	cloak := arPerm(gs, 0, "Whispersilk Cloak", []string{"artifact", "equipment"},
		arStatic("equip_restriction", "be blocked and has shroud", "equipped creature can't be blocked and has shroud"))
	RegisterContinuousEffectsForPermanent(gs, cloak)
	cloak.AttachedTo = bear
	gs.InvalidateCharacteristicsCache()
	if !keywordActive(gs, bear, "unblockable") {
		t.Fatal("equipped creature should be unblockable")
	}
	if !keywordActive(gs, bear, "shroud") {
		t.Fatal("equipped creature should have shroud")
	}
	cloak.AttachedTo = nil
	gs.InvalidateCharacteristicsCache()
	if keywordActive(gs, bear, "unblockable") {
		t.Fatal("grant should end when the Cloak is unattached")
	}
}
