package gameengine

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func TestSingularityRupture_TargetedMill(t *testing.T) {
	const name = "Singularity Rupture"
	effect := &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "all"}},
		&gameast.Mill{
			Count:  *gameast.NumStr(halfTargetLibraryRoundedDown),
			Target: gameast.Filter{Base: "player", Quantifier: "any", Targeted: true},
		},
	}}

	for _, tc := range []struct {
		name        string
		targets     []int
		wantMilled  [4]int
		wantWipe    bool
		wantFizzle  bool
		wantGrouped int
	}{
		{
			name:        "two_players",
			targets:     []int{1, 2},
			wantMilled:  [4]int{0, 4, 3, 0},
			wantWipe:    true,
			wantGrouped: 1,
		},
		{name: "zero_targets", wantWipe: true},
		{name: "all_targets_illegal", targets: []int{1, 2}, wantFizzle: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := NewGameStateSeeded(4, 4101, nil)
			gs.Phase, gs.Step = "main", "precombat_main"
			librarySizes := [4]int{10, 9, 7, 11}
			for seat, size := range librarySizes {
				addBattlefield(gs, seat, "Probe creature", 2, 2, "creature")
				for i := 0; i < size; i++ {
					addLibrary(gs, seat, "Probe library card")
				}
			}

			card := addHandCardWithEffect(gs, 0, name, 6, effect, "sorcery")
			card.CMC, card.ManaCostString = 6, "{3}{U}{B}{B}"
			card.Colors = []string{"U", "B"}

			var targets []Target
			for _, seat := range tc.targets {
				targets = append(targets, Target{Kind: TargetKindSeat, Seat: seat})
			}
			if tc.wantFizzle {
				// Place a spell with legal targets on the stack, then model those
				// two opponents leaving before resolution.
				if err := ValidateTargetsAtAnnouncement(gs, 0, card, targets, nil); err != nil {
					t.Fatalf("initial target validation: %v", err)
				}
				gs.Seats[0].Hand = nil
				PushStackItem(gs, &StackItem{Card: card, Controller: 0, Effect: effect, Targets: targets})
				for _, seat := range tc.targets {
					gs.Seats[seat].LeftGame = true
				}
				ResolveStackTop(gs)
			} else {
				AddMana(gs, gs.Seats[0], "C", 3, "probe")
				AddMana(gs, gs.Seats[0], "U", 1, "probe")
				AddMana(gs, gs.Seats[0], "B", 2, "probe")
				if err := CastSpell(gs, 0, card, targets); err != nil {
					t.Fatalf("cast with announced targets %v: %v", tc.targets, err)
				}
			}

			var milled [4]int
			for seat, size := range librarySizes {
				milled[seat] = size - len(gs.Seats[seat].Library)
			}
			if milled != tc.wantMilled {
				t.Errorf("cards milled by seat: got %v, want %v", milled, tc.wantMilled)
			}
			for seat := range gs.Seats {
				got := len(gs.Seats[seat].Battlefield)
				want := 1
				if tc.wantWipe {
					want = 0
				}
				if got != want {
					t.Errorf("seat %d surviving creatures: got %d, want %d", seat, got, want)
				}
			}
			if got := countEvents(gs, "mill_batch"); got != tc.wantGrouped {
				t.Errorf("grouped mill events: got %d, want %d", got, tc.wantGrouped)
			}

			var resolvedTargets []int
			var sawSnapshot, fizzled bool
			crimes := 0
			for _, event := range gs.EventLog {
				if event.Source != name {
					continue
				}
				switch event.Kind {
				case "stack_resolve":
					resolvedTargets, sawSnapshot = event.Details["player_targets"].([]int)
				case "fizzle":
					fizzled = event.Details["reason"] == "all_targets_illegal"
				case "commit_crime":
					crimes++
				}
			}
			if !sawSnapshot || !slices.Equal(resolvedTargets, tc.targets) {
				t.Errorf("pre-resolution target snapshot: got %v present=%t, want %v", resolvedTargets, sawSnapshot, tc.targets)
			}
			if fizzled != tc.wantFizzle {
				t.Errorf("all-targets-illegal fizzle: got %t, want %t", fizzled, tc.wantFizzle)
			}
			wantCrimes := 0
			if len(tc.targets) > 0 {
				wantCrimes = 1
			}
			if crimes != wantCrimes {
				t.Errorf("committed crimes: got %d, want %d", crimes, wantCrimes)
			}
		})
	}
}
