package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Coloured "may pay" costs with a life alternative (Emberwilde Djinn:
// "{R}{R} or 2 life ... they gain control of this creature") and the
// pay-per-tapped-creature upkeep cards (Mudslide {2}, Thelon's Curse {U}).
// 4 seats; verbatim live rows.

func medCard(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(medRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast}
}

func medUpkeep(gs *GameState, seat int) {
	gs.Active, gs.Phase, gs.Step = seat, "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
}

func TestMayPayColored_EmberwildeDjinn(t *testing.T) {
	for _, tc := range []struct {
		pay, mountains bool
	}{{true, true}, {true, false}, {false, true}} {
		h := &unlessHat{pay: tc.pay}
		gs := newTestGame(t, 4)
		gs.Turn = 4
		gs.Seats[2].Hat = h
		dj := addBattlefield(gs, 0, "Emberwilde Djinn", 5, 4, "creature")
		dj.Card.AST = medCard(t, "Emberwilde Djinn").AST
		if tc.mountains {
			for i := 0; i < 2; i++ {
				m := addBattlefield(gs, 2, "Mountain", 0, 0, "basic", "land", "mountain")
				m.Card.TypeLine = "Basic Land — Mountain"
			}
		}
		life := gs.Seats[2].Life
		medUpkeep(gs, 2)
		if len(h.offers) != 1 || h.offers[0].ManaCost != "{R}{R}" || h.offers[0].Life != 2 || !h.offers[0].EitherCost {
			t.Fatalf("%+v: offers %+v", tc, h.offers)
		}
		wantCtrl, wantLife := 0, life
		if tc.pay {
			wantCtrl = 2
			if !tc.mountains {
				wantLife = life - 2
			}
		}
		if dj.Controller != wantCtrl || gs.Seats[2].Life != wantLife {
			t.Errorf("%+v: controller %d life %d, want %d %d", tc, dj.Controller, gs.Seats[2].Life, wantCtrl, wantLife)
		}
	}
}

// Mudslide (not on the benchmark): {2} per tapped creature without flying.
func TestPayPerCreature_Mudslide(t *testing.T) {
	h := &unlessHat{pay: true}
	gs := newTestGame(t, 4)
	gs.Turn = 4
	gs.Seats[2].Hat = h
	ms := addBattlefield(gs, 0, "Mudslide", 0, 0, "enchantment")
	ms.Card.AST = medCard(t, "Mudslide").AST
	a := addBattlefield(gs, 2, "Bear A", 2, 2, "creature")
	b := addBattlefield(gs, 2, "Bear B", 2, 2, "creature")
	f := addBattlefield(gs, 2, "Bird", 1, 1, "creature")
	f.GrantedAbilities = append(f.GrantedAbilities, "flying")
	a.Tapped, b.Tapped, f.Tapped = true, true, true
	AddMana(gs, gs.Seats[2], "C", 4, "probe")
	medUpkeep(gs, 2)
	if len(h.offers) != 2 {
		t.Fatalf("offers %d, want 2 (the flyer is not eligible)", len(h.offers))
	}
	if a.Tapped || b.Tapped || !f.Tapped {
		t.Errorf("tapped a=%v b=%v flyer=%v", a.Tapped, b.Tapped, f.Tapped)
	}
}

// Thelon's Curse (not on the benchmark): {U} per tapped blue creature.
func TestPayPerCreature_ThelonsCurse(t *testing.T) {
	h := &unlessHat{pay: true}
	gs := newTestGame(t, 4)
	gs.Turn = 4
	gs.Seats[2].Hat = h
	tc := addBattlefield(gs, 0, "Thelon's Curse", 0, 0, "enchantment")
	tc.Card.AST = medCard(t, "Thelon's Curse").AST
	blue := addBattlefield(gs, 2, "Blue", 2, 2, "creature")
	blue.Card.Colors = []string{"U"}
	red := addBattlefield(gs, 2, "Red", 2, 2, "creature")
	red.Card.Colors = []string{"R"}
	blue.Tapped, red.Tapped = true, true
	AddMana(gs, gs.Seats[2], "U", 1, "probe")
	medUpkeep(gs, 2)
	if len(h.offers) != 1 || h.offers[0].ManaCost != "{U}" {
		t.Fatalf("offers %+v, want one {U}", h.offers)
	}
	if blue.Tapped || !red.Tapped {
		t.Errorf("blue tapped %v, red tapped %v", blue.Tapped, red.Tapped)
	}
}

const medRows = `
{"name": "Emberwilde Djinn", "oracle_text": "Flying\nAt the beginning of each player's upkeep, that player may pay {R}{R} or 2 life. If the player does, they gain control of this creature.", "type_line": "Creature — Djinn", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Emberwilde Djinn", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, that player may pay {r}{r} or 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player may pay {r}{r} or 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "affirm"], "layer": null}, "they gain control of this creature"], "layer": null}, "raw": "if the player does, they gain control of this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mudslide", "oracle_text": "Creatures without flying don't untap during their controllers' untap steps.\nAt the beginning of each player's upkeep, that player may choose any number of tapped creatures without flying they control and pay {2} for each creature chosen this way. If the player does, untap those creatures.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Mudslide", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures without flying don't untap during their controllers' untap steps"], "layer": null}, "raw": "creatures without flying don't untap during their controllers' untap steps"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, that player may choose any number of tapped creatures without flying they control and pay {2} for each creature chosen this way"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player may choose any number of tapped creatures without flying they control and pay {2} for each creature chosen this way"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "affirm"], "layer": null}, "untap those creatures"], "layer": null}, "raw": "if the player does, untap those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thelon's Curse", "oracle_text": "Blue creatures don't untap during their controllers' untap steps.\nAt the beginning of each player's upkeep, that player may choose any number of tapped blue creatures they control and pay {U} for each creature chosen this way. If the player does, untap those creatures.", "type_line": "Enchantment", "mana_cost": "{G}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Thelon's Curse", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_untap", "args": [], "layer": null}, "raw": "blue creatures don't untap during their controllers' untap steps"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, that player may choose any number of tapped blue creatures they control and pay {u} for each creature chosen this way"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player may choose any number of tapped blue creatures they control and pay {u} for each creature chosen this way"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "affirm"], "layer": null}, "untap those creatures"], "layer": null}, "raw": "if the player does, untap those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
