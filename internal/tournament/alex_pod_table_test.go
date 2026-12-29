package tournament

import (
	"testing"

	ge "github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// tableGame stages a game in the given round where every seat follows the
// pod's table rules and seat 0 also pilots Nelly's plan.
func tableGame(t *testing.T, round int) *ge.GameState {
	gs := podGame(t, 11)
	gs.Flags["table_round"] = round
	for i, s := range gs.Seats {
		h := hat.NewYggdrasilHatWithNoise(nil, 0, 0)
		h.Table = hat.PodTableRules()
		if i == 0 {
			h.Plan = hat.PlanFor("Nelly Borca, Impulsive Accuser")
		}
		s.Hat = h
	}
	hat.InstallCombatPlans(gs)
	return gs
}

func attack(gs *ge.GameState, seat int) {
	gs.Active = seat
	ge.CombatPhase(gs)
	drainStack(gs)
	ge.StateBasedActions(gs)
}

func lives(gs *ge.GameState) (out [4]int) {
	for i, s := range gs.Seats {
		out[i] = s.Life
	}
	return
}

func give(t *testing.T, gs *ge.GameState, seat int, names ...string) {
	for _, n := range names {
		gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, podCard(t, n, seat))
	}
}

func lands(t *testing.T, gs *ge.GameState, seat, n int) {
	for i := 0; i < n; i++ {
		podPut(t, gs, seat, []string{"Plains", "Mountain"}[i%2])
	}
}

func out(gs *ge.GameState, seats ...int) {
	for _, i := range seats {
		gs.Seats[i].Life = 0
	}
	ge.StateBasedActions(gs)
}

func TestTableNoEarlyKnockout(t *testing.T) {
	for _, tc := range []struct {
		round int
		dies  bool
	}{{7, false}, {8, true}} {
		gs := tableGame(t, tc.round)
		podPut(t, gs, 1, "Sun Titan")
		gs.Seats[2].Life = 5
		attack(gs, 1)
		if gs.Seats[2].Lost != tc.dies {
			t.Errorf("round %d: knocked out = %v, want %v (life %v)", tc.round, gs.Seats[2].Lost, tc.dies, lives(gs))
		}
		if !tc.dies && gs.Seats[0].Life+gs.Seats[3].Life != 74 {
			t.Errorf("round %d: the attack should go to a healthy player, life %v", tc.round, lives(gs))
		}
	}
}

func TestTableWinningIsAlwaysAllowed(t *testing.T) {
	gs := tableGame(t, 4)
	out(gs, 0, 3)
	gs.Seats[2].Life = 5
	podPut(t, gs, 1, "Sun Titan")
	attack(gs, 1)
	if !gs.Seats[2].Lost {
		t.Error("did not finish the last opponent")
	}
}

// Holding back for fear of the return attack won no more games (+0.2 points,
// margin 1.1, over 9141 games), so a knockout is taken.
func TestTableTakesTheKnockout(t *testing.T) {
	gs := tableGame(t, 9)
	podPut(t, gs, 1, "Avenger of Zendikar") // no vigilance
	gs.Seats[1].Life, gs.Seats[2].Life = 5, 5
	podPut(t, gs, 3, "Sun Titan")
	attack(gs, 1)
	if !gs.Seats[2].Lost {
		t.Errorf("life %v, want seat 2 knocked out", lives(gs))
	}
}

func TestTableAttacksMostLife(t *testing.T) {
	gs := tableGame(t, 5)
	podPut(t, gs, 1, "Sun Titan")
	gs.Seats[0].Life, gs.Seats[2].Life, gs.Seats[3].Life = 30, 38, 25
	attack(gs, 1)
	if gs.Seats[2].Life != 32 {
		t.Errorf("life %v, want seat 2 hit", lives(gs))
	}
}

func TestTableAttacksBigThreat(t *testing.T) {
	gs := tableGame(t, 5)
	podPut(t, gs, 1, "Sun Titan")
	for i := 0; i < 5; i++ {
		podPut(t, gs, 3, "Sun Titan").Tapped = true
	}
	gs.Seats[3].Life = 25
	attack(gs, 1)
	if gs.Seats[3].Life != 19 {
		t.Errorf("life %v, want the threat in seat 3 hit", lives(gs))
	}
}

func TestTableNoWastedAttack(t *testing.T) {
	gs := tableGame(t, 5)
	w := podPut(t, gs, 1, "Stalking Leonin")
	for _, i := range []int{0, 2, 3} {
		podPut(t, gs, i, "Sun Titan")
	}
	attack(gs, 1)
	if w.Tapped || gs.Seats[1].Battlefield[0] != w {
		t.Error("attacked into certain death")
	}
}

func TestNellySuspectsTheBlocker(t *testing.T) {
	gs := tableGame(t, 5)
	n := podPut(t, gs, 0, "Nelly Borca, Impulsive Accuser")
	gs.Seats[1].Life = 45
	titan := podPut(t, gs, 1, "Sun Titan")
	other := podPut(t, gs, 2, "Avenger of Zendikar")
	other.Tapped = true
	attack(gs, 0)
	if !ge.IsSuspected(titan) || gs.Seats[1].Life != 43 || !onField(gs, n) {
		t.Errorf("suspected=%v life=%v nelly alive=%v", ge.IsSuspected(titan), lives(gs), onField(gs, n))
	}
}

func onField(gs *ge.GameState, p *ge.Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestNellyStaysHomeWhenSheWouldDie(t *testing.T) {
	gs := tableGame(t, 5)
	n := podPut(t, gs, 0, "Nelly Borca, Impulsive Accuser")
	for _, i := range []int{1, 2, 3} {
		podPut(t, gs, i, "Sun Titan")
		podPut(t, gs, i, "Sun Titan")
	}
	attack(gs, 0)
	if !onField(gs, n) || len(gs.Seats[1].Hand)+len(gs.Seats[2].Hand) != 0 || lives(gs) != [4]int{40, 40, 40, 40} {
		t.Errorf("Nelly attacked into two titans: life %v", lives(gs))
	}
}

func TestNellySavedCards(t *testing.T) {
	saved := []string{"Selfless Squire", "Deflecting Palm", "Ancient Stone Idol"}
	setup := func(life int, onlyOne bool) *ge.GameState {
		gs := tableGame(t, 10)
		gs.Seats[0].Life = life
		lands(t, gs, 0, 10)
		if onlyOne {
			out(gs, 2, 3)
		}
		podPut(t, gs, 1, "Sun Titan")
		podPut(t, gs, 1, "Colossal Dreadmaw")
		return gs
	}
	for _, c := range saved {
		gs := setup(41, false)
		give(t, gs, 0, c)
		attack(gs, 1)
		if len(gs.Seats[0].Hand) != 1 {
			t.Errorf("%s: used while three opponents live and no danger", c)
		}
		gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
		runMainPhase(gs, 0, true)
		if len(gs.Seats[0].Hand) != 1 {
			t.Errorf("%s: cast in the main phase", c)
		}
		gs = setup(41, true)
		give(t, gs, 0, c)
		attack(gs, 1)
		if len(gs.Seats[0].Hand) != 0 {
			t.Errorf("%s: not used against the last opponent", c)
		}
	}
	gs := setup(10, false)
	gs.Seats[2].Life, gs.Seats[3].Life = 5, 5 // seat 1 has cause to go for seat 0 or them
	give(t, gs, 0, "Selfless Squire")
	for _, i := range []int{2, 3} {
		gs.Seats[i].Life = 0
	}
	ge.StateBasedActions(gs)
	attack(gs, 1)
	if gs.Seats[0].Lost || gs.Seats[0].Life != 10 {
		t.Errorf("Squire did not save a dying player: life %v", lives(gs))
	}
	if p := podFind(gs, 0, "Selfless Squire"); p == nil || p.Counters["+1/+1"] != 12 {
		t.Error("Squire should have 12 counters")
	}
}

func TestNellyPalmWins(t *testing.T) {
	gs := tableGame(t, 10)
	out(gs, 2, 3)
	lands(t, gs, 0, 4)
	podPut(t, gs, 0, "Wall of Omens")
	podPut(t, gs, 1, "Sun Titan")
	gs.Seats[1].Life = 6
	give(t, gs, 0, "Deflecting Palm")
	attack(gs, 1)
	if !gs.Seats[1].Lost {
		t.Errorf("Palm should kill the attacker's owner, life %v", lives(gs))
	}
}

func TestNellyComeuppanceAsRemoval(t *testing.T) {
	gs := tableGame(t, 5)
	lands(t, gs, 0, 5)
	gs.Seats[0].Life = 41
	titan := podPut(t, gs, 1, "Sun Titan")
	give(t, gs, 0, "Comeuppance")
	attack(gs, 1)
	if gs.Seats[0].Life != 41 || onField(gs, titan) {
		t.Errorf("life %v, titan alive %v", lives(gs), onField(gs, titan))
	}
}

func TestNellyRoguesPassage(t *testing.T) {
	for _, last := range []bool{false, true} {
		gs := tableGame(t, 10)
		if last {
			out(gs, 2, 3)
		}
		rp := podPut(t, gs, 0, "Rogue's Passage")
		podPut(t, gs, 0, "Sun Titan")
		lands(t, gs, 0, 6)
		gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
		runMainPhase(gs, 0, true)
		used := false
		for _, e := range gs.EventLog {
			used = used || e.Kind == "activate_ability" && e.Source == rp.Card.DisplayName()
		}
		if used != last {
			t.Errorf("one opponent left=%v: Passage used=%v", last, used)
		}
	}
}

func TestNellyGoadsFirst(t *testing.T) {
	gs := tableGame(t, 6)
	lands(t, gs, 0, 4)
	for _, i := range []int{1, 2, 3} {
		podPut(t, gs, i, "Sun Titan")
	}
	give(t, gs, 0, "Solemn Simulacrum", "Disrupt Decorum")
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	runMainPhase(gs, 0, true)
	drainStack(gs)
	if !ge.IsGoaded(podFind(gs, 1, "Sun Titan"), gs.Turn) {
		t.Error("Disrupt Decorum was not cast first")
	}
}

func TestAttackTaxIsPaidFromLands(t *testing.T) {
	gs := podGame(t, 12)
	out(gs, 2, 3)
	podPut(t, gs, 1, "Ghostly Prison")
	lands(t, gs, 0, 2)
	titan := podPut(t, gs, 0, "Sun Titan")
	gs.Seats[0].Hat = &podAttackHat{hat.NewYggdrasilHatWithNoise(nil, 0, 0), titan}
	attack(gs, 0)
	if gs.Seats[1].Life != 34 {
		t.Errorf("life %v, want the tax paid and 6 damage", lives(gs))
	}
}

func TestNellySharedDrawIsOneEach(t *testing.T) {
	gs := tableGame(t, 5)
	podPut(t, gs, 0, "Nelly Borca, Impulsive Accuser")
	podPut(t, gs, 1, "Colossal Dreadmaw")
	gs.Seats[0].Life = 20
	attack(gs, 1)
	if len(gs.Seats[0].Hand) != 1 || len(gs.Seats[1].Hand) != 1 {
		t.Errorf("Nelly drew %d, attacker drew %d, want 1 and 1", len(gs.Seats[0].Hand), len(gs.Seats[1].Hand))
	}
}

// The deck plan and the house rules each work without the other.
func TestNellyPlanWithoutHouseRules(t *testing.T) {
	for _, titans := range []int{1, 2} {
		gs := tableGame(t, 5)
		for _, s := range gs.Seats {
			s.Hat.(*hat.YggdrasilHat).Table = nil
		}
		n := podPut(t, gs, 0, "Nelly Borca, Impulsive Accuser")
		for _, i := range []int{1, 2, 3} {
			for k := 0; k < titans; k++ {
				podPut(t, gs, i, "Sun Titan")
			}
		}
		attack(gs, 0)
		dealt := 120 - gs.Seats[1].Life - gs.Seats[2].Life - gs.Seats[3].Life
		if want := map[int]int{1: 2, 2: 0}[titans]; dealt != want || !onField(gs, n) {
			t.Errorf("%d titans each: dealt %d, want %d; Nelly alive=%v", titans, dealt, want, onField(gs, n))
		}
	}
}

func TestTableRulesWithoutPlan(t *testing.T) {
	gs := tableGame(t, 7)
	gs.Seats[0].Hat.(*hat.YggdrasilHat).Plan = nil
	podPut(t, gs, 0, "Sun Titan")
	podPut(t, gs, 0, "Sun Titan")
	gs.Seats[1].Life, gs.Seats[2].Life = 5, 38
	attack(gs, 0)
	if gs.Seats[1].Life != 5 || gs.Seats[3].Life != 28 && gs.Seats[3].Life != 34 {
		t.Errorf("life %v, want seat 1 spared and the healthy players hit", lives(gs))
	}
}

// Three lands are kept whatever else is in the hand, fewer never are, and the
// cards put back for a mulligan leave three lands in hand.
func TestTableMulligan(t *testing.T) {
	expensive := []string{"Sun Titan", "Inferno Titan", "Sun Titan", "Inferno Titan", "Sun Titan", "Inferno Titan", "Sun Titan"}
	for _, owed := range []int{0, 2, 4} {
		for n := 0; n <= 7; n++ {
			gs := tableGame(t, 0)
			for i := 0; i < n; i++ {
				give(t, gs, 1, "Mountain")
			}
			give(t, gs, 1, expensive[n:]...)
			s := gs.Seats[1]
			s.MulliganBottomPending = owed
			if got, want := s.Hat.ChooseMulligan(gs, 1, s.Hand), n < 3; got != want {
				t.Errorf("%d lands, %d cards to put back: mulligan = %v, want %v", n, owed, got, want)
			}
			if n < 3 {
				continue
			}
			left := n
			for _, c := range s.Hat.ChooseBottomCards(gs, 1, s.Hand, owed) {
				if c.DisplayName() == "Mountain" {
					left--
				}
			}
			if left < 3 {
				t.Errorf("%d lands, %d cards put back: %d lands left, want at least 3", n, owed, left)
			}
		}
	}
}
