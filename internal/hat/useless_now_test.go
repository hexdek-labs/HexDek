package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Spells that do nothing if cast now were cast anyway (MAS full games:
// x_zero, Walking Ballista for X = 0, 26 times; extra_combat, Relentless
// Assault with no creatures, then no attack, 32 times). Siblings off the
// benchmark: Hangarback Walker, Seize the Day. Four seats.
func uselessGame(t *testing.T, lands int) *gameengine.GameState {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "main", "precombat_main", 10
	for i := 0; i < lands; i++ {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Wastes", Owner: 0, Types: []string{"land", "basic"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	return gs
}

func TestUselessNow_ZeroXCreature(t *testing.T) {
	for _, name := range []string{"Walking Ballista", "Hangarback Walker"} {
		c := &gameengine.Card{Name: name, Owner: 0, Types: []string{"artifact", "creature"}, ManaCostString: "{X}{X}", BaseToughness: 0}
		if !uselessNow(uselessGame(t, 0), 0, c) {
			t.Fatalf("%s with no spare mana is X = 0 and dies as it enters", name)
		}
		if uselessNow(uselessGame(t, 2), 0, c) {
			t.Fatalf("%s with two spare mana is X = 1", name)
		}
	}
	// The Hat leaves it out of its cast pool.
	gs := uselessGame(t, 0)
	b := &gameengine.Card{Name: "Walking Ballista", Owner: 0, Types: []string{"artifact", "creature"}, ManaCostString: "{X}{X}"}
	gs.Seats[0].Hand = []*gameengine.Card{b}
	if got := NewYggdrasilHatWithNoise(nil, 50, 0).ChooseCastFromHand(gs, 0, []*gameengine.Card{b}); got != nil {
		t.Fatal("Walking Ballista for X = 0 is not cast")
	}
}

func TestUselessNow_ExtraCombatWithoutAttackers(t *testing.T) {
	for _, name := range []string{"Relentless Assault", "Seize the Day"} {
		c := &gameengine.Card{Name: name, Owner: 0, Types: []string{"sorcery"}, CMC: 4,
			AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Static{Raw: "untap all creatures that attacked this turn. after this main phase, there is an additional combat phase followed by an additional main phase"}}}}
		gs := uselessGame(t, 4)
		if !uselessNow(gs, 0, c) {
			t.Fatalf("%s with no creature to attack with does nothing", name)
		}
		bear := &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
		// In the first main phase, before any attack, it waits for the
		// second main phase so the creature attacks twice.
		if !uselessNow(gs, 0, c) {
			t.Fatalf("%s before the first attack waits for the second main phase", name)
		}
		bear.Flags["_attacked_turn"] = gs.Turn + 1 // markAttackedThisTurn's stamp
		if uselessNow(gs, 0, c) {
			t.Fatalf("%s after a creature attacked gives another attack", name)
		}
		gs.Step = "postcombat_main"
		bear.Flags["_attacked_turn"] = 0
		if uselessNow(gs, 0, c) {
			t.Fatalf("%s in the second main phase with an untapped creature gives it an attack", name)
		}
		// The usual case: the creature attacked and is tapped; the spell
		// untaps it (MAS decision board new-second-combat). The engine
		// stamps the attack as gs.Turn+1 (AttackedThisTurn).
		bear.Tapped = true
		bear.Flags["_attacked_turn"] = gs.Turn + 1
		if uselessNow(gs, 0, c) {
			t.Fatalf("%s after the tapped creature attacked gives it another attack", name)
		}
	}
}

// A fixed "you lose N life" at least the caster's life: Vampiric Tutor at
// 2 life, Deadpool, Trading Card at 3 (MAS full games, self_kill: the
// caster lost to its own card). Sibling off the benchmark: Sign in Blood.
func TestUselessNow_SelfLethalLifeLoss(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		life      int
		lethal    bool
	}{
		{"Vampiric Tutor", "search your library for a card, then shuffle and put that card on top. you lose 2 life", 2, true},
		{"Vampiric Tutor", "search your library for a card, then shuffle and put that card on top. you lose 2 life", 3, false},
		{"Deadpool, Trading Card", "at the beginning of your upkeep, you lose 3 life", 3, true},
		{"Sign in Blood", "target player draws two cards and loses 2 life", 2, false},
		{"Night's Whisper", "you draw two cards and you lose two life", 2, true},
	} {
		gs := uselessGame(t, 4)
		gs.Seats[0].Life = tc.life
		c := &gameengine.Card{Name: tc.name, Owner: 0, Types: []string{"sorcery"},
			AST: &gameast.CardAST{Name: tc.name, Abilities: []gameast.Ability{&gameast.Static{Raw: tc.raw}}}}
		if got := uselessNow(gs, 0, c); got != tc.lethal {
			t.Fatalf("%s at %d life: self-lethal %v, want %v", tc.name, tc.life, got, tc.lethal)
		}
	}
}
