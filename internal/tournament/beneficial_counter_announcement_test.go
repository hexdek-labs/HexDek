package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

func TestBeneficialCounterAnnouncement_OptionalCanChooseZero(t *testing.T) {
	gs, enemy := counterAnnouncementGame()
	effect := counterAnnouncementEffect("up_to_n")
	effect.Target.Count = gameast.NumInt(2)
	card := announceCounterSpell(gs, effect)

	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	if enemy.Counters["+1/+1"] != 0 {
		t.Fatal("the pilot gave an opposing creature an optional counter")
	}
	if got := len(gs.Seats[0].Graveyard); got != 1 {
		t.Fatalf("the zero-target spell should resolve and leave the stack, graveyard=%d", got)
	}
}

func TestBeneficialCounterAnnouncement_MandatoryUsesLegalTarget(t *testing.T) {
	gs, enemy := counterAnnouncementGame()
	effect := counterAnnouncementEffect("one")
	card := announceCounterSpell(gs, effect)

	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	if enemy.Counters["+1/+1"] != 1 {
		t.Fatal("a mandatory effect must choose the only legal target")
	}

	effect = counterAnnouncementEffect("one")
	effect.Target.YouControl = true
	card = announceCounterSpell(gs, effect)
	if err := gameengine.CastSpell(gs, 0, card, nil); err == nil {
		t.Fatal("the cast must be rejected when no legal target exists")
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != card {
		t.Fatal("rejecting the cast must preserve the spell in hand")
	}
}

func TestBeneficialCounterAnnouncement_ExplicitEnemyTargetIsLegal(t *testing.T) {
	gs, enemy := counterAnnouncementGame()
	effect := counterAnnouncementEffect("up_to_n")
	effect.Target.Count = gameast.NumInt(2)
	card := announceCounterSpell(gs, effect)
	target := gameengine.Target{Kind: gameengine.TargetKindPermanent, Permanent: enemy, Seat: 1}
	if err := gameengine.CastSpell(gs, 0, card, []gameengine.Target{target}); err != nil {
		t.Fatal(err)
	}
	if enemy.Counters["+1/+1"] != 1 {
		t.Fatal("an explicitly chosen legal target must be honored")
	}
}

func TestBeneficialCounterAnnouncement_ActivatedAbilityUsesEvasion(t *testing.T) {
	gs, enemy := counterAnnouncementGame()
	effect := counterAnnouncementEffect("one")
	source := &gameengine.Permanent{Card: &gameengine.Card{
		Name:  "Counter Artifact",
		Types: []string{"artifact"},
		AST:   &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Activated{Effect: effect}}},
	}}
	flyer := &gameengine.Permanent{Card: &gameengine.Card{
		Name: "Flyer", Types: []string{"creature"}, BasePower: 2, BaseToughness: 2,
		AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "flying"}}},
	}}
	ground := &gameengine.Permanent{Card: &gameengine.Card{
		Name: "Ground Creature", Types: []string{"creature"}, BasePower: 2, BaseToughness: 2,
	}}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{source, ground, flyer}

	if err := gameengine.ActivateAbility(gs, 0, source, 0, nil); err != nil {
		t.Fatal(err)
	}
	if flyer.Counters["+1/+1"] != 1 || ground.Counters["+1/+1"] != 0 || enemy.Counters["+1/+1"] != 0 {
		t.Fatal("the shared pilot should give this counter to the flyer")
	}
}

func counterAnnouncementGame() (*gameengine.GameState, *gameengine.Permanent) {
	gs := gameengine.NewGameStateSeeded(2, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	enemy := &gameengine.Permanent{
		Card: &gameengine.Card{
			Name: "Enemy Creature", Owner: 1, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2,
		},
		Owner: 1, Controller: 1,
	}
	gs.Seats[1].Battlefield = []*gameengine.Permanent{enemy}
	return gs, enemy
}

func counterAnnouncementEffect(quantifier string) *gameast.CounterMod {
	return &gameast.CounterMod{
		Op:          "put",
		Count:       *gameast.NumInt(1),
		CounterKind: "+1/+1",
		Target:      gameast.Filter{Base: "creature", Targeted: true, Quantifier: quantifier},
	}
}

func announceCounterSpell(gs *gameengine.GameState, effect gameast.Effect) *gameengine.Card {
	card := &gameengine.Card{
		Name:  "Counter Spell",
		Types: []string{"instant"},
		AST:   &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Activated{Effect: effect}}},
	}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	return card
}
