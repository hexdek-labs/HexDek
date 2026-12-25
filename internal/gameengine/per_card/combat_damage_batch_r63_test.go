package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// combat_damage_batch_r63_test.go — firing-cardinality regressions for the
// BATCHED "whenever one or more creatures you control deal combat damage
// to a player" templating. These handlers run off the combat damage
// step's player hits (combat_damage_players_step), so three of your
// creatures hitting one player in a step fires the ability ONCE.

func countTreasuresOnBattlefield(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && cardHasType(p.Card, "treasure") {
			n++
		}
	}
	return n
}

// addCombatSource adds a trigger-bearing permanent with real P/T so it
// survives state-based actions (a 0/0 would be put into the graveyard the
// instant the first trigger resolves, masking the dedupe behaviour under
// test).
func addCombatSource(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	p := addPerm(gs, seat, name, "creature")
	p.Card.BasePower, p.Card.BaseToughness = 2, 4
	return p
}

// fireCombatDamageStep fires one combat damage step's player hits, as
// combat.go does once all of the step's damage is dealt.
func fireCombatDamageStep(gs *gameengine.GameState, hits ...gameengine.CombatPlayerHit) {
	defer gameengine.EndTriggerBatch(gs, gameengine.BeginTriggerBatch(gs))
	gameengine.FireCardTrigger(gs, "combat_damage_players_step", map[string]interface{}{"hits": hits})
}

// cdHit is one creature controlled by sourceSeat dealing 2 combat damage
// to defenderSeat.
func cdHit(sourceSeat, defenderSeat int) gameengine.CombatPlayerHit {
	return gameengine.CombatPlayerHit{SourceSeat: sourceSeat, DefenderSeat: defenderSeat, Amount: 2}
}

// -----------------------------------------------------------------------------
// Rev, Tithe Extractor — create a Treasure + impulse-exile the defender's
// top card, ONCE per damaged player per combat.
// -----------------------------------------------------------------------------

func TestRevTitheExtractor_ThreeCreaturesOnePlayer_FiresOnce(t *testing.T) {
	gs := newGame(t, 2)
	addCombatSource(gs, 0, "Rev, Tithe Extractor")
	gs.Seats[1].Library = []*gameengine.Card{
		{Name: "Opp Top", Owner: 1},
		{Name: "Opp Second", Owner: 1},
		{Name: "Opp Third", Owner: 1},
	}

	// Three of your creatures all deal combat damage to seat 1 this step.
	fireCombatDamageStep(gs, cdHit(0, 1), cdHit(0, 1), cdHit(0, 1))

	if got := countTreasuresOnBattlefield(gs, 0); got != 1 {
		t.Errorf("expected exactly 1 Treasure (batched once per damaged player); got %d", got)
	}
	if got := len(gs.Seats[1].Exile); got != 1 {
		t.Errorf("expected exactly 1 exiled card; got %d", got)
	}
}

func TestRevTitheExtractor_DamageToTwoPlayers_FiresPerPlayer(t *testing.T) {
	gs := newGame(t, 3)
	addCombatSource(gs, 0, "Rev, Tithe Extractor")
	gs.Seats[1].Library = []*gameengine.Card{{Name: "S1 Top", Owner: 1}}
	gs.Seats[2].Library = []*gameengine.Card{{Name: "S2 Top", Owner: 2}}

	// Two creatures hit seat 1, one hits seat 2 → fires once per damaged
	// player = two total.
	fireCombatDamageStep(gs, cdHit(0, 1), cdHit(0, 1), cdHit(0, 2))

	if got := countTreasuresOnBattlefield(gs, 0); got != 2 {
		t.Errorf("expected 2 Treasures (one per damaged player); got %d", got)
	}
	if got := len(gs.Seats[1].Exile) + len(gs.Seats[2].Exile); got != 2 {
		t.Errorf("expected 2 exiled cards (one per damaged player); got %d", got)
	}
}

func TestRevTitheExtractor_IgnoresOpponentDamage(t *testing.T) {
	gs := newGame(t, 2)
	addCombatSource(gs, 0, "Rev, Tithe Extractor")
	gs.Seats[0].Library = []*gameengine.Card{{Name: "My Top", Owner: 0}}

	// Opponent's creature deals combat damage to you — Rev triggers only
	// on YOUR creatures' combat damage.
	fireCombatDamageStep(gs, cdHit(1, 0))

	if got := countTreasuresOnBattlefield(gs, 0); got != 0 {
		t.Errorf("opp damage must not trigger Rev; got %d Treasures", got)
	}
	if got := len(gs.Seats[0].Exile); got != 0 {
		t.Errorf("opp damage must not exile; got %d", got)
	}
}

func TestRevTitheExtractor_EmptyLibrary_StillMakesTreasure(t *testing.T) {
	gs := newGame(t, 2)
	addCombatSource(gs, 0, "Rev, Tithe Extractor")
	gs.Seats[1].Library = nil // empty defender library

	fireCombatDamageStep(gs, cdHit(0, 1))

	if got := countTreasuresOnBattlefield(gs, 0); got != 1 {
		t.Errorf("Treasure is unconditional on a hit; got %d", got)
	}
	if got := len(gs.Seats[1].Exile); got != 0 {
		t.Errorf("empty library → nothing to exile; got %d", got)
	}
}

// -----------------------------------------------------------------------------
// Gonti, Canny Acquisitor — once per damaged player per step.
// -----------------------------------------------------------------------------

func TestGontiCannyAcquisitor_ThreeCreaturesOnePlayer_ExilesOnce(t *testing.T) {
	gs := newGame(t, 2)
	addCombatSource(gs, 0, "Gonti, Canny Acquisitor")
	gs.Seats[1].Library = []*gameengine.Card{
		{Name: "Opp Top", Owner: 1},
		{Name: "Opp Second", Owner: 1},
		{Name: "Opp Third", Owner: 1},
	}

	fireCombatDamageStep(gs, cdHit(0, 1), cdHit(0, 1), cdHit(0, 1))

	if got := len(gs.Seats[1].Exile); got != 1 {
		t.Errorf("Gonti exiles once per damaged player; got %d exiles for 3 attackers", got)
	}
}
