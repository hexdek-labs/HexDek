package gameengine

import "testing"

// Role riders (CR 111.10m, n, q, r): the Role tokens' non-P/T abilities
// were listed as "not modelled" when Roles landed (#1676): Royal's ward
// {1}, Sorcerer's attack scry, Wicked's leaves-to-graveyard drain and
// Young Hero's attack counter. Questing Cosplayer's "create a Questing
// Role token and attach it to target creature" wording also didn't parse.

func roleRiderGame(t *testing.T, kind string, toughness int) (*GameState, *Permanent) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 1, "combat", "declare_attackers"
	bearer := addBattlefield(gs, 1, "Bearer", 2, toughness, "creature", "human")
	if len(CreateRoleToken(gs, 1, kind, bearer, nil)) != 1 {
		t.Fatalf("no %s Role created", kind)
	}
	gs.InvalidateCharacteristicsCache()
	return gs, bearer
}

func TestRoleRiders_RoyalGivesWard(t *testing.T) {
	g, b := roleRiderGame(t, "royal", 2)
	if !keywordActive(g, b, "ward") {
		t.Fatal("a creature enchanted by a Royal Role has no ward")
	}
}

func TestRoleRiders_SorcererScriesOnAttack(t *testing.T) {
	gs, bearer := roleRiderGame(t, "sorcerer", 2)
	addLibrary(gs, 1, "A", "B", "C")
	setPermFlag(bearer, flagAttacking, true)
	n0 := len(gs.EventLog)
	fireAttackTriggers(gs, 1, []*Permanent{bearer})
	DrainStack(gs)
	scried := false
	for _, ev := range gs.EventLog[n0:] {
		if ev.Kind == "scry" && ev.Seat == 1 {
			scried = true
		}
	}
	if !scried {
		t.Fatal("the Sorcerer Role's 'whenever this creature attacks, scry 1' did not scry")
	}
}

func TestRoleRiders_YoungHeroCounterOnlyAtToughness3OrLess(t *testing.T) {
	for _, tc := range []struct {
		toughness int
		want      int
	}{{3, 1}, {4, 0}} {
		gs, bearer := roleRiderGame(t, "young hero", tc.toughness)
		setPermFlag(bearer, flagAttacking, true)
		fireAttackTriggers(gs, 1, []*Permanent{bearer})
		DrainStack(gs)
		if got := bearer.Counters["+1/+1"]; got != tc.want {
			t.Errorf("toughness %d: %d +1/+1 counter(s), want %d", tc.toughness, got, tc.want)
		}
	}
}

func TestRoleRiders_WickedDrainsWhenItGoesToTheGraveyard(t *testing.T) {
	gs, bearer := roleRiderGame(t, "wicked", 2)
	start := []int{gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life, gs.Seats[3].Life}
	DestroyPermanents(gs, []*Permanent{bearer}, nil, false)
	StateBasedActions(gs)
	DrainStack(gs)
	for seat, life := range start {
		want := life - 1
		if seat == 1 {
			want = life
		}
		if got := gs.Seats[seat].Life; got != want {
			t.Errorf("seat %d life %d, want %d (each opponent of the Role's controller loses 1)", seat, got, want)
		}
	}
}

func TestRoleRiders_QuestingRoleWording(t *testing.T) {
	gs := newTestGame(t, 4)
	src := addBattlefield(gs, 2, "Questing Cosplayer", 2, 2, "creature")
	if !resolveCreateRoleResidual(gs, src, "create a questing role token and attach it to target creature") {
		t.Fatal("'create a Questing Role token and attach it to target creature' did not resolve")
	}
	var role *Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsRole() {
			role = p
		}
	}
	if role == nil || role.AttachedTo == nil {
		t.Fatal("no Questing Role attached")
	}
	gs.InvalidateCharacteristicsCache()
	if !gs.HasKeywordOf(role.AttachedTo, "deathtouch") {
		t.Fatal("the Questing Role's creature has no deathtouch (Questing Beast's abilities)")
	}
}
