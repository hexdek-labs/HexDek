package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestCounterTargetPolicy_PrefersCounterDrawPayoff(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(2, 154101, nil)
	gs.Seats[0].Library = []*gameengine.Card{{Name: "Island"}}
	perm := func(name string) *gameengine.Permanent {
		return &gameengine.Permanent{Card: &gameengine.Card{Name: name, Types: []string{"creature"}},
			Flags: map[string]int{}}
	}
	mage, danny, ally := perm("Counter Draw Engine"), perm("Counter Draw Grant"), perm("Ally")
	mage.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{
		&gameast.Triggered{Raw: "Whenever a +1/+1 counter is put on this creature, you may draw a card."},
	}}
	danny.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{
		&gameast.Static{Raw: `Creatures you control have "Whenever one or more counters are put on this creature for the first time each turn, draw a card."`},
	}}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{mage, danny, ally}
	targets := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: danny},
		{Kind: gameengine.TargetKindPermanent, Permanent: ally},
		{Kind: gameengine.TargetKindPermanent, Permanent: mage},
	}
	hat := &YggdrasilHat{}
	if chosen, handled := hat.ChooseEffectTarget(gs, 0, beneficialCounter(), targets, true); !handled || chosen.Permanent != mage {
		t.Fatal("pilot did not choose the creature with its own counter draw trigger")
	}
	danny.Flags["last_counter_placement_turn"] = gs.Turn + 1
	if chosen, handled := hat.ChooseEffectTarget(gs, 0, beneficialCounter(), targets[:2], true); !handled || chosen.Permanent != ally {
		t.Fatal("pilot did not choose the creature that can still use the granted draw")
	}
}

func TestCounterTargetPolicy_UsesEvasionAndDamageThreshold(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(2, 154101, nil)
	creature := func(name string, toughness int) *gameengine.Permanent {
		return &gameengine.Permanent{Card: &gameengine.Card{
			Name: name, Types: []string{"creature"}, BasePower: 3, BaseToughness: toughness,
		}}
	}
	blocker := creature("Ground Creature", 4)
	engine := creature("Value Creature", 3)
	engine.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{
		&gameast.Triggered{Raw: "Whenever a creature enters, create a 1/1 creature token."},
	}}
	flyer := creature("Flying Creature", 4)
	flyer.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "flying"}}}
	targets := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: blocker},
		{Kind: gameengine.TargetKindPermanent, Permanent: engine},
		{Kind: gameengine.TargetKindPermanent, Permanent: flyer},
	}
	pilot := &YggdrasilHat{}
	if chosen, _ := pilot.ChooseEffectTarget(gs, 0, beneficialCounter(), targets, true); chosen.Permanent != flyer {
		t.Fatal("prefer an open flying attacker when three damage is not represented")
	}

	gs.Seats[1].Battlefield = []*gameengine.Permanent{{
		Card: &gameengine.Card{Name: "Mountain", Types: []string{"land", "mountain"}}, Controller: 1,
	}}
	if chosen, _ := pilot.ChooseEffectTarget(gs, 0, beneficialCounter(), targets, true); chosen.Permanent != engine {
		t.Fatal("prefer saving the three-toughness value creature against open red mana")
	}

	targets[1].Permanent = creature("Value Creature", 4)
	targets[1].Permanent.Card.AST = engine.Card.AST
	if chosen, _ := pilot.ChooseEffectTarget(gs, 0, beneficialCounter(), targets, true); chosen.Permanent != flyer {
		t.Fatal("the value creature already survives three damage")
	}
}

func TestCounterTargetPolicy_DrawDoesNotAlwaysBeatEvasion(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(2, 154101, nil)
	player := gs.Seats[0]
	player.Library = []*gameengine.Card{{Name: "Island"}}
	drawer := &gameengine.Permanent{Card: &gameengine.Card{
		Name: "Counter Draw Engine", Types: []string{"creature"}, BaseToughness: 4,
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Triggered{Raw: "Whenever a +1/+1 counter is put on this creature, you may draw a card."},
		}},
	}}
	flyer := &gameengine.Permanent{Card: &gameengine.Card{
		Name: "Flying Creature", Types: []string{"creature"}, BaseToughness: 4,
		AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "flying"}}},
	}}
	targets := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: drawer},
		{Kind: gameengine.TargetKindPermanent, Permanent: flyer},
	}
	pilot := &YggdrasilHat{}
	if chosen, _ := pilot.ChooseEffectTarget(gs, 0, beneficialCounter(), targets, true); chosen.Permanent != drawer {
		t.Fatal("an empty hand should favor the draw payoff in this board state")
	}
	for range 7 {
		player.Hand = append(player.Hand, &gameengine.Card{Name: "Island"})
	}
	if chosen, _ := pilot.ChooseEffectTarget(gs, 0, beneficialCounter(), targets, true); chosen.Permanent != flyer {
		t.Fatal("a full hand should favor the open flying attacker in this board state")
	}
}

func beneficialCounter() *gameast.CounterMod {
	return &gameast.CounterMod{Op: "put", CounterKind: "+1/+1"}
}
