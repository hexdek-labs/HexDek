package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Until end of turn, <subject> gains "<ability>"" (granted_abilities_eot.go):
// the quoted ability became a residual string nothing read, so Showstopper's
// creatures died without shooting and Lightning Volley's creatures had no
// tap ability. Candidate re-export rows (grant_abilities), 4 seats, the
// spell cast by seat 0.
func grantEOTSetup(t *testing.T) (*GameState, *gameast.CardAST, *gameast.CardAST, *gameast.CardAST) {
	gs, show, volley, rabid, _ := grantEOTSetup5(t)
	return gs, show, volley, rabid
}

func grantEOTSetup5(t *testing.T) (*GameState, *gameast.CardAST, *gameast.CardAST, *gameast.CardAST, *gameast.CardAST) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(grantEOTRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *gameast.CardAST {
		a, ok := c.Get(n)
		if !ok {
			t.Fatalf("no row for %s", n)
		}
		return a
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	for _, s := range gs.Seats {
		s.Life = 40
		for i := 0; i < 5; i++ {
			s.Library = append(s.Library, &Card{Name: "Filler", Owner: s.Idx, Types: []string{"land"}})
		}
	}
	return gs, get("Showstopper"), get("Lightning Volley"), get("Rabid Attack"), get("Feign Death")
}

func grantEOTCreature(gs *GameState, seat int, name string, pow, tough int, ast *gameast.CardAST) *Permanent {
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: seat, Types: []string{"creature"}, BasePower: pow, BaseToughness: tough},
		Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

// grantEOTCast resolves the spell's body for seat 0.
func grantEOTCast(gs *GameState, spell *gameast.CardAST) {
	src := &Permanent{Card: &Card{Name: spell.Name, AST: spell, Owner: 0, Types: []string{"instant"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	e := typedSpellBodyEffect(src.Card)
	if e == nil {
		panic("no spell body")
	}
	ResolveEffect(gs, src, e)
	DrainStack(gs)
}

func TestGrantAbilitiesEOT_ShowstopperDiesTrigger(t *testing.T) {
	gs, show, _, _ := grantEOTSetup(t)
	bear := grantEOTCreature(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"})
	token := grantEOTCreature(gs, 0, "Soldier Token", 1, 1, nil)
	token.Card.Types = append(token.Card.Types, "token")
	ogre := grantEOTCreature(gs, 2, "Ogre", 5, 5, &gameast.CardAST{Name: "Ogre"})
	grantEOTCast(gs, show)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	if ogre.MarkedDamage != 2 {
		t.Fatalf("Bear died under Showstopper: opponent's Ogre has %d damage, want 2", ogre.MarkedDamage)
	}
	// A token (no AST of its own) carries the granted trigger too.
	DestroyPermanent(gs, token, nil)
	DrainStack(gs)
	if ogre.MarkedDamage != 4 {
		t.Fatalf("Soldier token died under Showstopper: Ogre has %d damage, want 4", ogre.MarkedDamage)
	}
}

func TestGrantAbilitiesEOT_ShowstopperEndsAtCleanup(t *testing.T) {
	gs, show, _, _ := grantEOTSetup(t)
	bear := grantEOTCreature(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"})
	ogre := grantEOTCreature(gs, 1, "Ogre", 5, 5, &gameast.CardAST{Name: "Ogre"})
	grantEOTCast(gs, show)
	gs.Phase, gs.Step = "ending", "cleanup"
	ScanExpiredDurations(gs, "ending", "cleanup")
	if n := len(bear.Card.AST.Abilities); n != 0 {
		t.Fatalf("after cleanup the Bear still has %d abilities, want 0", n)
	}
	gs.Phase, gs.Step = "precombat_main", "main"
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	if ogre.MarkedDamage != 0 {
		t.Fatalf("the granted trigger outlived the turn: Ogre has %d damage", ogre.MarkedDamage)
	}
}

func TestGrantAbilitiesEOT_LightningVolleyTapAbility(t *testing.T) {
	gs, _, volley, _ := grantEOTSetup(t)
	bear := grantEOTCreature(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"})
	grantEOTCast(gs, volley)
	idx := -1
	for i, ab := range bear.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Cost.Tap {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("Bear has no {T} ability after Lightning Volley")
	}
	opp := gs.Seats[3]
	if err := ActivateAbility(gs, 0, bear, idx, []Target{{Kind: TargetKindSeat, Seat: 3}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !bear.Tapped {
		t.Errorf("the Bear did not tap for the granted ability")
	}
	total := 0
	for i, s := range gs.Seats {
		if i != 0 {
			total += 40 - s.Life
		}
	}
	if total != 1 || opp == nil {
		t.Errorf("granted ability dealt %d damage to opponents, want 1", total)
	}
}

func TestGrantAbilitiesEOT_RabidAttack(t *testing.T) {
	gs, _, _, rabid := grantEOTSetup(t)
	bear := grantEOTCreature(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"})
	grantEOTCast(gs, rabid)
	if got := gs.PowerOf(bear); got != 3 {
		t.Errorf("Rabid Attack: Bear power %d, want 3", got)
	}
	hand := len(gs.Seats[0].Hand)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("Bear died under Rabid Attack: hand %d -> %d, want +1", hand, len(gs.Seats[0].Hand))
	}
}

// Feign Death: the dead creature comes back tapped with a +1/+1 counter;
// the card returned is the one that died, not the first card of the
// graveyard.
func TestGrantAbilitiesEOT_FeignDeathReturnsThatCard(t *testing.T) {
	gs, _, _, _, feign := grantEOTSetup5(t)
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Old Ogre", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5})
	bear := grantEOTCreature(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"})
	grantEOTCast(gs, feign)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	var back *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Old Ogre" {
			t.Fatalf("Feign Death returned the wrong card (Old Ogre)")
		}
		if p.Card == bear.Card {
			back = p
		}
	}
	if back == nil {
		t.Fatalf("Bear did not come back under Feign Death")
	}
	if !back.Tapped || back.Counters["+1/+1"] != 1 {
		t.Errorf("Bear back tapped=%v with %d +1/+1 counters, want tapped with 1", back.Tapped, back.Counters["+1/+1"])
	}
	if len(back.Card.AST.Abilities) != 0 {
		t.Errorf("the returned Bear is a new object but kept %d granted abilities", len(back.Card.AST.Abilities))
	}
}

const grantEOTRows = `{"name": "Feign Death", "oracle_text": "Until end of turn, target creature gains \"When this creature dies, return it to the battlefield tapped under its owner's control with a +1/+1 counter on it.\"", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Feign Death", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "grant_abilities", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until_end_of_turn", 0, 0, [], [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return it to the battlefield tapped under its owner's control with a +1/+1 counter on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, return it to the battlefield tapped under its owner's control with a +1/+1 counter on it"}], ["when this creature dies, return it to the battlefield tapped under its owner's control with a +1/+1 counter on it"]], "layer": null}], "layer": null}, "raw": "until end of turn, target creature gains \"when this creature dies, return it to the battlefield tapped under its owner's control with a +1/+1 counter on it.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Showstopper", "oracle_text": "Until end of turn, creatures you control gain \"When this creature dies, it deals 2 damage to target creature an opponent controls.\"", "type_line": "Instant", "mana_cost": "{1}{B}{R}", "cmc": 3.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Showstopper", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "grant_abilities", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until_end_of_turn", 0, 0, [], [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, it deals 2 damage to target creature an opponent controls"}], ["when this creature dies, it deals 2 damage to target creature an opponent controls"]], "layer": null}], "layer": null}, "raw": "until end of turn, creatures you control gain \"when this creature dies, it deals 2 damage to target creature an opponent controls.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rabid Attack", "oracle_text": "Until end of turn, any number of target creatures you control each get +1/+0 and gain \"When this creature dies, draw a card.\"", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rabid Attack", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "grant_abilities", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 99, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until_end_of_turn", 1, 0, [], [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, draw a card"}], ["when this creature dies, draw a card"]], "layer": null}], "layer": null}, "raw": "until end of turn, any number of target creatures you control each get +1/+0 and gain \"when this creature dies, draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lightning Volley", "oracle_text": "Until end of turn, creatures you control gain \"{T}: This creature deals 1 damage to any target.\"", "type_line": "Instant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Volley", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "grant_abilities", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until_end_of_turn", 0, 0, [], [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 1 damage to any target"}], ["{t}: this creature deals 1 damage to any target"]], "layer": null}], "layer": null}, "raw": "until end of turn, creatures you control gain \"{t}: this creature deals 1 damage to any target.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
