package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Return it to the battlefield [tapped] under its owner's control [with a
// <kind> counter on it]" (residual_return_it_battlefield.go). The arm
// returned the first card of the controller's graveyard, ignored "tapped"
// and the counter, and did not match the tapped form; Luminous Broodmoth's
// "without flying" death trigger never fired. 4 seats, seat 0.
func returnItSetup(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	// A different card already in the graveyard: "it" is never this one.
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Old Ogre", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5})
	return gs
}

func returnItCreature(gs *GameState, name string, ast *gameast.CardAST) *Permanent {
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	return p
}

func returnItBack(t *testing.T, gs *GameState, c *Card) *Permanent {
	t.Helper()
	var back *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Old Ogre" {
			t.Fatalf("returned the wrong card (Old Ogre, the first graveyard card)")
		}
		if p.Card == c {
			back = p
		}
	}
	return back
}

// The printed trigger shape ("When this creature dies, return it to the
// battlefield tapped under its owner's control with a +1/+1 counter on
// it"), as Feign Death / Undying Malice word it.
func TestReturnItToBattlefield_SelfDiesTappedWithCounter(t *testing.T) {
	gs := returnItSetup(t)
	ast := &gameast.CardAST{Name: "Undying Bear", Abilities: []gameast.Ability{&gameast.Triggered{
		Trigger: gameast.Trigger{Event: "die"},
		Effect: &gameast.ModificationEffect{ModKind: "parsed_effect_residual",
			Args: []interface{}{"return it to the battlefield tapped under its owner's control with a +1/+1 counter on it"}},
		Raw: "when this creature dies, return it to the battlefield tapped under its owner's control with a +1/+1 counter on it",
	}}}
	bear := returnItCreature(gs, "Undying Bear", ast)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	back := returnItBack(t, gs, bear.Card)
	if back == nil {
		t.Fatalf("the creature did not come back")
	}
	if !back.Tapped || back.Counters["+1/+1"] != 1 {
		t.Errorf("came back tapped=%v with %d +1/+1 counters, want tapped with 1", back.Tapped, back.Counters["+1/+1"])
	}
}

// Luminous Broodmoth (an observer: "it" is the creature that died) brings
// back that creature with a flying counter; with the counter it no longer
// matches "without flying".
func TestReturnItToBattlefield_LuminousBroodmoth(t *testing.T) {
	gs := returnItSetup(t)
	c, err := astload.LoadReader(strings.NewReader(returnItRows))
	if err != nil {
		t.Fatal(err)
	}
	moth, _ := c.Get("Luminous Broodmoth")
	returnItCreature(gs, "Luminous Broodmoth", moth)
	bear := returnItCreature(gs, "Bear", &gameast.CardAST{Name: "Bear"})
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	back := returnItBack(t, gs, bear.Card)
	if back == nil {
		t.Fatalf("Bear did not come back under Luminous Broodmoth")
	}
	if back.Counters["flying"] != 1 {
		t.Fatalf("Bear came back with counters %v, want one flying counter", back.Counters)
	}
	DestroyPermanent(gs, back, nil)
	DrainStack(gs)
	if returnItBack(t, gs, bear.Card) != nil {
		t.Fatalf("Bear with a flying counter came back a second time")
	}
}

const returnItRows = `{"name": "Luminous Broodmoth", "oracle_text": "Flying\nWhenever a creature you control without flying dies, return it to the battlefield under its owner's control with a flying counter on it.", "type_line": "Creature — Insect", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Luminous Broodmoth", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return it to the battlefield under its owner's control with a flying counter on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control without flying dies, return it to the battlefield under its owner's control with a flying counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
