package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1193 — cards that ask about a player ("life you gained this turn", "your
// second card each turn", "noncreature spells you've cast this turn") read
// the seat tally, so events before the permanent entered count. #1192 —
// per-permanent once/twice-per-turn markers reset every game turn.

func tallyGame(t *testing.T) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 4)
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 30; j++ {
			s.Library = append(s.Library, &gameengine.Card{Name: "Filler", Owner: i, Types: []string{"sorcery"}, CMC: 2})
		}
	}
	return gs
}

func tallyTurn(gs *gameengine.GameState, turn, active int) {
	gs.Turn, gs.Active = turn, active
	gs.Phase, gs.Step = "beginning", "untap"
	gameengine.UntapAll(gs, active)
	gs.Phase, gs.Step = "precombat_main", ""
}

func endStep(gs *gameengine.GameState, seat int) {
	gs.Phase, gs.Step = "ending", "end"
	gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": seat})
	gameengine.DrainStack(gs)
}

func TestBetor_CountsLifeGainedAndLostBeforeEntering(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	gameengine.GainLife(gs, 0, 5, "combat lifelink")
	gameengine.LoseLife(gs, 0, 3, "pain land")
	grave := &gameengine.Card{Name: "Three Drop", Owner: 0, Types: []string{"creature"}, CMC: 3, ManaCostString: "{2}{B}", BasePower: 3, BaseToughness: 3}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, grave)
	ally := stampCreaturePT(addPerm(gs, 0, "Ally", "creature"), 2, 2)
	stampCreaturePT(addPerm(gs, 0, "Betor, Ancestor's Voice", "creature", "legendary"), 3, 5)

	endStep(gs, 0)
	if got := ally.Counters["+1/+1"]; got != 5 {
		t.Fatalf("Betor put %d counters, want 5 (life gained this turn before Betor entered)", got)
	}
	back := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == grave {
			back = true
		}
	}
	if !back {
		t.Fatalf("Betor did not return the mana value 3 creature after 3 life lost this turn")
	}
}

func TestHopeEstheim_MillsLifeGainedBeforeEntering(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	gameengine.GainLife(gs, 0, 4, "test")
	stampCreaturePT(addPerm(gs, 0, "Hope Estheim", "creature", "legendary"), 2, 2)
	before := len(gs.Seats[1].Library)
	endStep(gs, 0)
	if got := before - len(gs.Seats[1].Library); got != 4 {
		t.Fatalf("opponent milled %d, want 4", got)
	}
	// Next turn with no gain: nothing.
	tallyTurn(gs, 5, 0)
	before = len(gs.Seats[1].Library)
	endStep(gs, 0)
	if got := before - len(gs.Seats[1].Library); got != 0 {
		t.Fatalf("milled %d on a turn with no life gained, want 0", got)
	}
}

// Markov Purifier and Tivash were registered twice (family handler plus a
// bespoke one), so their end-step trigger resolved twice.
func TestMarkovPurifier_OneDrawPerEndStep(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	stampCreaturePT(addPerm(gs, 0, "Markov Purifier", "creature"), 2, 2)
	gameengine.GainLife(gs, 0, 2, "test")
	gs.Seats[0].ManaPool = 4
	hand := len(gs.Seats[0].Hand)
	endStep(gs, 0)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("Markov Purifier drew %d with {4} available, want 1", got)
	}
}

func TestTivash_OneDemonPerEndStep(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	stampCreaturePT(addPerm(gs, 0, "Tivash, Gloom Summoner", "creature", "legendary"), 4, 4)
	gameengine.GainLife(gs, 0, 3, "test")
	life := gs.Seats[0].Life
	endStep(gs, 0)
	demons := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Card != nil && cardHasType(p.Card, "demon") {
			demons++
		}
	}
	if demons > 1 || life-gs.Seats[0].Life > 3 {
		t.Fatalf("Tivash made %d Demons and paid %d life for 3 life gained, want at most 1 and 3", demons, life-gs.Seats[0].Life)
	}
}

func TestBreOfClanStoutarm_LifeGainedBeforeEntering(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	gameengine.GainLife(gs, 0, 3, "test")
	stampCreaturePT(addPerm(gs, 0, "Bre of Clan Stoutarm", "creature", "legendary"), 4, 4)
	lib := len(gs.Seats[0].Library)
	endStep(gs, 0)
	if len(gs.Seats[0].Library) >= lib {
		t.Fatalf("Bre did not exile from the library after 3 life gained this turn")
	}
}

func TestZimoneAndDina_SecondDrawCountsDrawsBeforeEntering(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	gameengine.DrawCards(gs, 0, 1, nil) // first draw, before Zimone and Dina
	stampCreaturePT(addPerm(gs, 0, "Zimone and Dina", "creature", "legendary"), 3, 3)
	opp := gs.Seats[1].Life
	gameengine.DrawCards(gs, 0, 1, nil) // second card this turn
	gameengine.DrainStack(gs)
	lost := 0
	for i := 1; i < 4; i++ {
		lost += 40 - gs.Seats[i].Life
	}
	if lost != 2 {
		t.Fatalf("opponents lost %d life on the second draw this turn, want 2 (seat 1 was %d)", lost, opp)
	}
}

func TestLyseHext_CountsNoncreatureCastsBeforeEntering(t *testing.T) {
	gs := tallyGame(t)
	tallyTurn(gs, 1, 0)
	first := &gameengine.Card{Name: "Opt", Owner: 0, Types: []string{"instant"}}
	gameengine.IncrementCastCount(gs, 0)
	gameengine.RecordCast(gs, 0, first, 0)
	lyse := stampCreaturePT(addPerm(gs, 0, "Lyse Hext", "creature", "monk"), 2, 2)
	second := &gameengine.Card{Name: "Opt", Owner: 0, Types: []string{"instant"}}
	gameengine.IncrementCastCount(gs, 0)
	gameengine.RecordCast(gs, 0, second, 0)
	lyseHextSpellCast(gs, lyse, map[string]interface{}{"caster_seat": 0, "card": second})
	if !gameengine.HasKeywordFlagGrant(lyse, "double_strike", lyseDoubleStrikeMarker) {
		t.Fatalf("Lyse Hext lacks double strike after two noncreature spells this turn (one before it entered)")
	}
}

func TestNadu_TwiceEachTurnResetsEveryTurn(t *testing.T) {
	gs := tallyGame(t)
	nadu := stampCreaturePT(addPerm(gs, 0, "Nadu, Winged Wisdom", "creature", "legendary"), 3, 4)
	bird := stampCreaturePT(addPerm(gs, 0, "Bird", "creature"), 1, 1)
	target := func() {
		naduWingedWisdomTargeted(gs, nadu, map[string]interface{}{"target_perm": bird})
	}
	for turn := 1; turn <= 3; turn++ {
		tallyTurn(gs, turn, 0)
		before := len(gs.Seats[0].Library)
		target()
		target()
		target() // third this turn: capped
		if got := before - len(gs.Seats[0].Library); got != 2 {
			t.Fatalf("turn %d: Nadu revealed %d cards for three targetings, want 2", turn, got)
		}
	}
}
