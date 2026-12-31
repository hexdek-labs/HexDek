package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Enchanted <x> is a …" Auras (the aura_becomes static) change what the
// enchanted permanent is through the §613 layers, and it reverts when the
// Aura leaves. Before this, nothing read the static: Darksteel Mutation left
// a Grave Titan a 6/6 with all its abilities.

func auraBecomesCard(name, clause string, extraRaw ...string) *Card {
	abs := []gameast.Ability{
		&gameast.Keyword{Name: "enchant creature"},
		&gameast.Static{Modification: &gameast.Modification{ModKind: "aura_becomes", Args: []interface{}{clause}},
			Raw: "enchanted creature is a " + clause},
	}
	for _, r := range extraRaw {
		abs = append(abs, &gameast.Static{Modification: &gameast.Modification{ModKind: "type_add_still", Args: []interface{}{"land"}}, Raw: r})
	}
	return &Card{Name: name, Types: []string{"enchantment"}, TypeLine: "Enchantment — Aura",
		AST: &gameast.CardAST{Name: name, Abilities: abs}}
}

func attachAuraBecomes(gs *GameState, seat int, card *Card, host *Permanent) *Permanent {
	card.Owner = seat
	aura := &Permanent{Card: card, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{}, AttachedTo: host}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, aura)
	RegisterContinuousEffectsForPermanent(gs, aura)
	return aura
}

func hasStr(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func TestAuraBecomes_DarksteelMutation(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	titan := addBattlefield(gs, 1, "Grave Titan", 6, 6, "creature")
	titan.Card.TypeLine = "Creature — Giant"
	titan.Card.AST = &gameast.CardAST{Name: "Grave Titan", Abilities: []gameast.Ability{&gameast.Keyword{Name: "deathtouch"}}}
	aura := attachAuraBecomes(gs, 0, auraBecomesCard("Darksteel Mutation",
		"insect artifact creature with base power and toughness 0/1 and has indestructible, and it loses all other abilities, card types, and creature types"), titan)

	c := GetEffectiveCharacteristics(gs, titan)
	if c.Power != 0 || c.Toughness != 1 {
		t.Fatalf("Darksteel Mutation: want 0/1, got %d/%d", c.Power, c.Toughness)
	}
	if !hasStr(c.Types, "artifact") || !hasStr(c.Types, "creature") || len(c.Types) != 2 {
		t.Fatalf("want artifact creature, got types %v", c.Types)
	}
	if len(c.Subtypes) != 1 || c.Subtypes[0] != "insect" {
		t.Fatalf("want only insect, got subtypes %v", c.Subtypes)
	}
	if !c.LostAllAbilities || !gs.HasKeywordOf(titan, "indestructible") || gs.HasKeywordOf(titan, "deathtouch") {
		t.Fatalf("want indestructible and no other abilities; keywords %v lost=%v", c.Keywords, c.LostAllAbilities)
	}
	// Counters still apply on top of the new base (CR 613.4c).
	titan.Counters["+1/+1"] = 2
	gs.InvalidateCharacteristicsCache()
	if c := GetEffectiveCharacteristics(gs, titan); c.Power != 2 || c.Toughness != 3 {
		t.Fatalf("with two +1/+1 counters want 2/3, got %d/%d", c.Power, c.Toughness)
	}
	titan.Counters["+1/+1"] = 0

	// The Aura leaves: Grave Titan is itself again.
	gs.UnregisterContinuousEffectsForPermanent(aura)
	aura.AttachedTo = nil
	if c := GetEffectiveCharacteristics(gs, titan); c.Power != 6 || hasStr(c.Types, "artifact") {
		t.Fatalf("after the Aura leaves want a 6/6 non-artifact, got %d/%d %v", c.Power, c.Toughness, c.Types)
	}
}

// Sibling (not on the benchmark): Wind Zendikon keeps the land a land.
func TestAuraBecomes_WindZendikonStillALand(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	forest := addBattlefield(gs, 2, "Forest", 0, 0, "land")
	forest.Card.TypeLine = "Basic Land — Forest"
	attachAuraBecomes(gs, 2, auraBecomesCard("Wind Zendikon", "2/2 blue elemental creature with flying", "it's still a land"), forest)

	c := GetEffectiveCharacteristics(gs, forest)
	if !hasStr(c.Types, "land") || !hasStr(c.Types, "creature") {
		t.Fatalf("want a land creature, got %v", c.Types)
	}
	if !hasStr(c.Subtypes, "forest") || !hasStr(c.Subtypes, "elemental") {
		t.Fatalf("want Forest Elemental, got %v", c.Subtypes)
	}
	if c.Power != 2 || c.Toughness != 2 || !gs.HasKeywordOf(forest, "flying") {
		t.Fatalf("want a 2/2 flier, got %d/%d %v", c.Power, c.Toughness, c.Keywords)
	}
	if len(c.Colors) != 1 || c.Colors[0] != "U" {
		t.Fatalf("want blue, got %v", c.Colors)
	}
}

// Sibling (not on the benchmark): Tezzeret's Touch adds the creature type.
func TestAuraBecomes_TezzeretsTouchInAddition(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	ring := addBattlefield(gs, 3, "Sol Ring", 0, 0, "artifact")
	attachAuraBecomes(gs, 3, auraBecomesCard("Tezzeret's Touch", "creature with base power and toughness 5/5 in addition to its other types"), ring)
	c := GetEffectiveCharacteristics(gs, ring)
	if !hasStr(c.Types, "artifact") || !hasStr(c.Types, "creature") || c.Power != 5 || c.Toughness != 5 {
		t.Fatalf("want a 5/5 artifact creature, got %v %d/%d", c.Types, c.Power, c.Toughness)
	}
}

// The attack legality validator reads creature-ness after the layers too:
// an artifact animated by Tezzeret's Touch attacks with no 508.1a report.
func TestAuraBecomes_AnimatedArtifactAttackIsLegal(t *testing.T) {
	gs, v := phase2Game(t)
	gs.Active, gs.Phase = 0, "combat"
	ring := addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	attachAuraBecomes(gs, 0, auraBecomesCard("Tezzeret's Touch", "creature with base power and toughness 5/5 in addition to its other types"), ring)
	gs.Seats[0].Hat = &cheatingAttackHat{force: []*Permanent{ring}}
	DeclareAttackers(gs, 0)
	if !ring.IsAttacking() {
		t.Fatalf("the animated Sol Ring should attack")
	}
	if got := violationCountsByRule(v); got["508.1a"] != 0 {
		t.Fatalf("an animated artifact is a creature: no 508.1a expected, got %v", v.Violations)
	}
}
