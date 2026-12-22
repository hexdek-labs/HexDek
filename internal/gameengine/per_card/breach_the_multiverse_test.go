package per_card

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestBreachTheMultiverse_MillReturnAndChangeType(t *testing.T) {
	const name = breachTheMultiverseName
	gs := newGame(t, 4)
	gs.Phase, gs.Step = "main", "precombat_main"
	for owner, seat := range gs.Seats {
		seat.Life = 40
		for range 12 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Forest", Owner: owner, Types: []string{"land"}})
		}
	}
	ownCreature := breachProbeCreature("Elvish Mystic", 0)
	enemyCreature := breachProbeCreature("Llanowar Elves", 3)
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, ownCreature)
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, enemyCreature)

	ownCard := &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, TypeLine: "Creature — Bear", BasePower: 2, BaseToughness: 2}
	milledCard := &gameengine.Card{Name: "Runeclaw Bear", Owner: 1, Types: []string{"creature"}, TypeLine: "Creature — Bear", BasePower: 2, BaseToughness: 2}
	walker := &gameengine.Card{Name: "Ajani Goldmane", Owner: 2, Types: []string{"planeswalker"}, TypeLine: "Legendary Planeswalker — Ajani", BaseToughness: 4}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, ownCard)
	gs.Seats[1].Library[0] = milledCard
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, walker)

	spell := &gameengine.Card{
		Name: name, Owner: 0, Types: []string{"sorcery"},
		CMC: 7, Colors: []string{"B"}, ManaCostString: "{5}{B}{B}",
	}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	gameengine.AddMana(gs, gs.Seats[0], "C", 5, "probe")
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "probe")
	if err := gameengine.CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}

	batches, crimes := 0, 0
	for _, event := range gs.EventLog {
		if event.Source == name {
			switch event.Kind {
			case "mill_batch":
				batches++
				if event.Amount != 40 {
					t.Errorf("grouped mill moved %d cards, want 40", event.Amount)
				}
			case "commit_crime":
				crimes++
			}
		}
	}
	if batches != 1 || crimes != 0 {
		t.Errorf("Breach milled in %d groups and recorded %d crimes, want one group and no crimes", batches, crimes)
	}
	for owner, seat := range gs.Seats {
		if got := len(seat.Library); got != 2 {
			t.Errorf("seat %d has %d cards in library, want 2", owner, got)
		}
	}
	for owner, card := range []*gameengine.Card{ownCard, milledCard, walker} {
		if slices.Contains(gs.Seats[owner].Graveyard, card) {
			t.Errorf("%s remained in seat %d's graveyard", card.Name, owner)
		}
		var arrived *gameengine.Permanent
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == card {
				arrived = p
				break
			}
		}
		if arrived == nil {
			t.Errorf("%s did not enter under the caster's control", card.Name)
			continue
		}
		if arrived.Controller != 0 || arrived.Owner != owner || card.Owner != owner {
			t.Errorf("%s controller=%d permanent owner=%d card owner=%d, want 0/%d/%d",
				card.Name, arrived.Controller, arrived.Owner, card.Owner, owner, owner)
		}
		if want := card != walker; gs.HasSubtypeOf(arrived, "phyrexian") != want {
			t.Errorf("%s Phyrexian subtype: want %t", card.Name, want)
		}
	}
	if !gs.HasSubtypeOf(ownCreature, "phyrexian") || !gs.HasSubtypeOf(ownCreature, "elf") {
		t.Error("the caster's existing Elf should retain Elf and become a Phyrexian")
	}
	if gs.HasSubtypeOf(enemyCreature, "phyrexian") {
		t.Error("an opponent's creature became a Phyrexian")
	}
	lateCreature := breachProbeCreature("Fyndhorn Elves", 0)
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, lateCreature)
	if gs.HasSubtypeOf(lateCreature, "phyrexian") {
		t.Error("a creature that entered later became a Phyrexian")
	}
}

func breachProbeCreature(name string, owner int) *gameengine.Permanent {
	return &gameengine.Permanent{
		Card: &gameengine.Card{
			Name: name, Owner: owner, Types: []string{"creature"},
			TypeLine: "Creature — Elf Druid", BasePower: 1, BaseToughness: 1,
		},
		Controller: owner, Owner: owner, Counters: map[string]int{}, Flags: map[string]int{},
	}
}
