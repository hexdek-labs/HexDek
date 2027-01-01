package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The unless-pay decision takes life and either-or costs and "any player"
// payers (unless_pay_offer.go / unless_pay_residual.go):
//
//	Tyrannize       "Target player discards their hand unless they pay 7 life."
//	Wild Might      "... an additional +4/+4 until end of turn unless any
//	                 player pays {2}."
//	Erosion         "destroy that land unless that player pays {1} or 1 life."
//
// 4 seats; verbatim live rows.

func unlessCostCorpus(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(unlessCostRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast}
}

func unlessCostGame(t *testing.T, h Hat) *GameState {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
	for i := 1; i < 4; i++ {
		gs.Seats[i].Hat = h
	}
	return gs
}

func TestUnlessCost_TyrannizeLife(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := unlessCostGame(t, h)
		for i := range gs.Seats {
			gs.Seats[i].Hand = []*Card{{Name: "A", Owner: i}, {Name: "B", Owner: i}}
		}
		gs.Seats[2].Life = 12
		card := unlessCostCorpus(t, "Tyrannize")
		card.Types, card.CMC, card.ManaCostString = []string{"sorcery"}, 5, "{5}"
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		AddMana(gs, gs.Seats[0], "C", 5, "probe")
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Life != 7 || h.offers[0].Amount != 0 {
			t.Fatalf("pay=%v: offers %+v, want one 7-life offer", pay, h.offers)
		}
		wantHand, wantLife := 0, 12
		if pay {
			wantHand, wantLife = 2, 5
		}
		if len(gs.Seats[2].Hand) != wantHand || gs.Seats[2].Life != wantLife {
			t.Errorf("pay=%v: hand %d life %d, want %d %d", pay, len(gs.Seats[2].Hand), gs.Seats[2].Life, wantHand, wantLife)
		}
	}
}

// Any player may pay, in turn order after the caster; the first payer
// stops it.
func TestUnlessCost_WildMightAnyPlayer(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := unlessCostGame(t, h)
		for i := 1; i < 4; i++ {
			AddMana(gs, gs.Seats[i], "C", 2, "probe")
		}
		bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
		card := unlessCostCorpus(t, "Wild Might")
		card.Types, card.CMC, card.ManaCostString = []string{"instant"}, 2, "{2}"
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		AddMana(gs, gs.Seats[0], "C", 2, "probe")
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		wantOffers, wantP := 3, 7
		if pay {
			wantOffers, wantP = 1, 3
		}
		if len(h.offers) != wantOffers || bear.Power() != wantP {
			t.Errorf("pay=%v: offers %d power %d, want %d %d", pay, len(h.offers), bear.Power(), wantOffers, wantP)
		}
	}
}

// Erosion (not on the benchmark): "{1} or 1 life" — with no mana the
// player pays the life.
func TestUnlessCost_ErosionEitherCost(t *testing.T) {
	for _, tc := range []struct {
		pay, mana bool
	}{{true, true}, {true, false}, {false, true}} {
		h := &unlessHat{pay: tc.pay}
		gs := unlessCostGame(t, h)
		land := addBattlefield(gs, 2, "Plains", 0, 0, "land")
		aura := addBattlefield(gs, 0, "Erosion", 0, 0, "enchantment", "aura")
		aura.Card.AST = unlessCostCorpus(t, "Erosion").AST
		aura.AttachedTo = land
		land.Tapped = !tc.mana // no untapped mana source
		if tc.mana {
			AddMana(gs, gs.Seats[2], "C", 1, "probe")
		}
		life := gs.Seats[2].Life
		gs.Active, gs.Phase, gs.Step = 2, "beginning", "upkeep"
		FirePhaseTriggers(gs, "beginning", "upkeep")
		DrainStack(gs)
		if len(h.offers) != 1 || !h.offers[0].EitherCost || h.offers[0].Amount != 1 || h.offers[0].Life != 1 {
			t.Fatalf("%+v: offers %+v", tc, h.offers)
		}
		alive := false
		for _, p := range gs.Seats[2].Battlefield {
			if p == land {
				alive = true
			}
		}
		if alive != tc.pay {
			t.Errorf("%+v: land alive %v", tc, alive)
		}
		wantLife := life
		if tc.pay && !tc.mana {
			wantLife = life - 1
		}
		if gs.Seats[2].Life != wantLife {
			t.Errorf("%+v: life %d, want %d", tc, gs.Seats[2].Life, wantLife)
		}
	}
}

// Rhystic Shield (not on the benchmark): "They get an additional +0/+2
// until end of turn unless any player pays {2}."
func TestUnlessCost_RhysticShield(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := unlessCostGame(t, h)
		AddMana(gs, gs.Seats[1], "C", 2, "probe")
		a := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
		b := addBattlefield(gs, 0, "Elf", 1, 1, "creature")
		ta, tb := a.Toughness(), b.Toughness()
		card := unlessCostCorpus(t, "Rhystic Shield")
		card.Types, card.CMC, card.ManaCostString = []string{"instant"}, 2, "{2}"
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		AddMana(gs, gs.Seats[0], "C", 2, "probe")
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		// The unpaid +0/+2 on each creature (the first sentence's +0/+1
		// is a separate anthem path).
		extra := 2
		if pay {
			extra = 0
		}
		if a.Toughness()-ta < extra || b.Toughness()-tb < extra || (pay && a.Toughness()-ta >= 2) {
			t.Errorf("pay=%v: toughness +%d +%d", pay, a.Toughness()-ta, b.Toughness()-tb)
		}
	}
}

func TestUnlessCost_DefaultLife(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Seats[2].Life = 20
	if !DefaultUnlessPayDecision(gs, 2, UnlessPayOffer{Life: 3, Stake: StakeEffect, Effect: "that player discards their hand"}) {
		t.Error("3 life to keep a hand should be paid at 20 life")
	}
	if DefaultUnlessPayDecision(gs, 2, UnlessPayOffer{Life: 7, Stake: StakeEffect, Effect: "that player discards their hand"}) {
		t.Error("7 life for a 2-value stake should not be paid")
	}
	gs.Seats[2].Life = 11
	if DefaultUnlessPayDecision(gs, 2, UnlessPayOffer{Life: 2, Stake: StakeEffect, Effect: "that player discards their hand"}) {
		t.Error("never pays life below 10")
	}
}

const unlessCostRows = `
{"name": "Erosion", "oracle_text": "Enchant land\nAt the beginning of the upkeep of enchanted land's controller, destroy that land unless that player pays {1} or 1 life.", "type_line": "Enchantment — Aura", "mana_cost": "{U}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Erosion", "abilities": [{"__ast_type__": "Keyword", "name": "enchant land", "args": [], "raw": "enchant land"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted land's controller, destroy that land unless that player pays {1} or 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted land's controller, destroy that land unless that player pays {1} or 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tyrannize", "oracle_text": "Target player discards their hand unless they pay 7 life.", "type_line": "Sorcery", "mana_cost": "{3}{B/R}{B/R}", "cmc": 5.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Tyrannize", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player discards their hand unless they pay 7 life"], "layer": null}], "layer": null}, "raw": "target player discards their hand unless they pay 7 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wild Might", "oracle_text": "Target creature gets +1/+1 until end of turn. That creature gets an additional +4/+4 until end of turn unless any player pays {2}.", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wild Might", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +1/+1 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that creature gets an additional +4/+4 until end of turn unless any player pays {2}"], "layer": null}], "layer": null}, "raw": "that creature gets an additional +4/+4 until end of turn unless any player pays {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rhystic Shield", "oracle_text": "Creatures you control get +0/+1 until end of turn. They get an additional +0/+2 until end of turn unless any player pays {2}.", "type_line": "Instant", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rhystic Shield", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [0, 1, "until_eot"], "layer": null}, "raw": "creatures you control get +0/+1 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["they get an additional +0/+2 until end of turn unless any player pays {2}"], "layer": null}], "layer": null}, "raw": "they get an additional +0/+2 until end of turn unless any player pays {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
