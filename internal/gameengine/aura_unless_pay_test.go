package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "At the beginning of the upkeep of enchanted creature's controller, that
// player ... unless they pay {N}" / "that player may pay {N}" (Power Taint,
// Slow Motion, Soul Tithe, Mind Whip, Paralyze). The trigger fired on the
// Aura controller's own upkeep and its sentence, led by the leftover
// "enchanted creature's controller, ", did nothing. It now fires on the
// enchanted permanent's controller's upkeep and that player decides
// (unless_pay_residual.go). 4 seats; verbatim live rows.

func auraUnlessGame(t *testing.T, aura string, hostTypes []string, hostMV int, payerHat Hat) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(auraUnlessRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(aura)
	if !ok {
		t.Fatalf("no row for %s", aura)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "beginning", "upkeep"
	for i := range gs.Seats {
		for j := 0; j < 5; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Library Card", Owner: i})
		}
	}
	if payerHat != nil {
		gs.Seats[2].Hat = payerHat
	}
	host := addBattlefield(gs, 2, "Host", 2, 2, hostTypes...)
	host.Card.CMC = hostMV
	a := addBattlefield(gs, 0, aura, 0, 0, "enchantment", "aura")
	a.Card.AST = ast
	a.AttachedTo = host
	return gs, a, host
}

func upkeepOf(gs *GameState, seat int) {
	gs.Active = seat
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
}

func auraHostOnBF(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestAuraUnless_PowerTaint(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _, _ := auraUnlessGame(t, "Power Taint", []string{"enchantment"}, 3, h)
		AddMana(gs, gs.Seats[2], "C", 2, "probe")
		life := gs.Seats[2].Life
		upkeepOf(gs, 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		want := life - 2
		if pay {
			want = life
		}
		if gs.Seats[2].Life != want {
			t.Errorf("pay=%v: life %d, want %d", pay, gs.Seats[2].Life, want)
		}
	}
}

// The Aura controller's own upkeep is not the enchanted permanent's
// controller's.
func TestAuraUnless_NotOnAuraControllersUpkeep(t *testing.T) {
	h := &unlessHat{pay: false}
	gs, _, _ := auraUnlessGame(t, "Power Taint", []string{"enchantment"}, 3, h)
	life := gs.Seats[2].Life
	upkeepOf(gs, 0)
	if len(h.offers) != 0 || gs.Seats[2].Life != life {
		t.Fatalf("fired on the Aura controller's upkeep: offers %+v, life %d", h.offers, gs.Seats[2].Life)
	}
}

func TestAuraUnless_SlowMotion(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _, host := auraUnlessGame(t, "Slow Motion", []string{"creature"}, 2, h)
		AddMana(gs, gs.Seats[2], "C", 2, "probe")
		upkeepOf(gs, 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		if auraHostOnBF(gs, host) != pay {
			t.Errorf("pay=%v: creature on battlefield = %v", pay, auraHostOnBF(gs, host))
		}
	}
}

// Soul Tithe (not on the benchmark): X is the enchanted permanent's mana
// value.
func TestAuraUnless_SoulTithe(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _, host := auraUnlessGame(t, "Soul Tithe", []string{"artifact"}, 3, h)
		AddMana(gs, gs.Seats[2], "C", 3, "probe")
		upkeepOf(gs, 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 3 {
			t.Fatalf("pay=%v: offers %+v, want one {3}", pay, h.offers)
		}
		if auraHostOnBF(gs, host) != pay {
			t.Errorf("pay=%v: permanent on battlefield = %v", pay, auraHostOnBF(gs, host))
		}
	}
}

// Mind Whip: "that player may pay {3}. If they don't, this Aura deals 2
// damage to that player and you tap that creature."
func TestAuraUnless_MindWhip(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _, host := auraUnlessGame(t, "Mind Whip", []string{"creature"}, 2, h)
		AddMana(gs, gs.Seats[2], "C", 3, "probe")
		life := gs.Seats[2].Life
		upkeepOf(gs, 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 3 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		wantLife, wantTapped := life-2, true
		if pay {
			wantLife, wantTapped = life, false
		}
		if gs.Seats[2].Life != wantLife || host.Tapped != wantTapped {
			t.Errorf("pay=%v: life %d tapped %v, want %d %v", pay, gs.Seats[2].Life, host.Tapped, wantLife, wantTapped)
		}
	}
}

// Paralyze: "that player may pay {4}. If the player does, untap the
// creature."
func TestAuraUnless_Paralyze(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _, host := auraUnlessGame(t, "Paralyze", []string{"creature"}, 2, h)
		host.Tapped = true
		AddMana(gs, gs.Seats[2], "C", 4, "probe")
		upkeepOf(gs, 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 4 || h.offers[0].Stake != StakeForgoBenefit {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		if host.Tapped == pay {
			t.Errorf("pay=%v: tapped %v", pay, host.Tapped)
		}
	}
}

// Siblings with no payment (not on the benchmark): the same upkeep now
// fires and "that player" / "that creature" are the enchanted permanent's.
func TestAuraUpkeepOf_CursedLandAndUnstableMutation(t *testing.T) {
	gs, _, _ := auraUnlessGame(t, "Cursed Land", []string{"land"}, 0, nil)
	life := gs.Seats[2].Life
	upkeepOf(gs, 0)
	if gs.Seats[2].Life != life {
		t.Fatalf("Cursed Land fired on its controller's upkeep")
	}
	upkeepOf(gs, 2)
	if gs.Seats[2].Life != life-1 {
		t.Errorf("Cursed Land: enchanted land's controller life %d, want %d", gs.Seats[2].Life, life-1)
	}
	gs, _, host := auraUnlessGame(t, "Unstable Mutation", []string{"creature"}, 2, nil)
	upkeepOf(gs, 2)
	if host.Counters["-1/-1"] != 1 {
		t.Errorf("Unstable Mutation: -1/-1 counters %d, want 1", host.Counters["-1/-1"])
	}
}

const auraUnlessRows = `
{"name": "Cursed Land", "oracle_text": "Enchant land\nAt the beginning of the upkeep of enchanted land's controller, this Aura deals 1 damage to that player.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cursed Land", "abilities": [{"__ast_type__": "Keyword", "name": "enchant land", "args": [], "raw": "enchant land"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted land's controller, this aura deals 1 damage to that player"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted land's controller, this aura deals 1 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unstable Mutation", "oracle_text": "Enchant creature\nEnchanted creature gets +3/+3.\nAt the beginning of the upkeep of enchanted creature's controller, put a -1/-1 counter on that creature.", "type_line": "Enchantment — Aura", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Unstable Mutation", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [3, 3, {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +3/+3"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted creature's controller, put a -1/-1 counter on that creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted creature's controller, put a -1/-1 counter on that creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Slow Motion", "oracle_text": "Enchant creature\nAt the beginning of the upkeep of enchanted creature's controller, that player sacrifices that creature unless they pay {2}.\nWhen this Aura is put into a graveyard from the battlefield, return it to its owner's hand.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Slow Motion", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted creature's controller, that player sacrifices that creature unless they pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted creature's controller, that player sacrifices that creature unless they pay {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura is put into a graveyard from the battlefield, return it to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Power Taint", "oracle_text": "Enchant enchantment\nAt the beginning of the upkeep of enchanted enchantment's controller, that player loses 2 life unless they pay {2}.\nCycling {2} ({2}, Discard this card: Draw a card.)", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Power Taint", "abilities": [{"__ast_type__": "Keyword", "name": "enchant enchantment", "args": [], "raw": "enchant enchantment"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted enchantment's controller, that player loses 2 life unless they pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted enchantment's controller, that player loses 2 life unless they pay {2}"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{2}"], "raw": "cycling {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soul Tithe", "oracle_text": "Enchant nonland permanent\nAt the beginning of the upkeep of enchanted permanent's controller, that player sacrifices it unless they pay {X}, where X is its mana value.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soul Tithe", "abilities": [{"__ast_type__": "Keyword", "name": "enchant nonland permanent", "args": [], "raw": "enchant nonland permanent"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted permanent's controller, that player sacrifices it unless they pay {x}, where x is its mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted permanent's controller, that player sacrifices it unless they pay {x}, where x is its mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mind Whip", "oracle_text": "Enchant creature\nAt the beginning of the upkeep of enchanted creature's controller, that player may pay {3}. If they don't, this Aura deals 2 damage to that player and you tap that creature.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Mind Whip", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted creature's controller, that player may pay {3}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted creature's controller, that player may pay {3}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["they", "deny"], "layer": null}, "this aura deals 2 damage to that player and you tap that creature"], "layer": null}, "raw": "if they don't, this aura deals 2 damage to that player and you tap that creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Paralyze", "oracle_text": "Enchant creature\nWhen this Aura enters, tap enchanted creature.\nEnchanted creature doesn't untap during its controller's untap step.\nAt the beginning of the upkeep of enchanted creature's controller, that player may pay {4}. If the player does, untap the creature.", "type_line": "Enchantment — Aura", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Paralyze", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura enters, tap enchanted creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_no_untap", "args": [{"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature doesn't untap during its controller's untap step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep_of", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted creature's controller, that player may pay {4}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the upkeep of enchanted creature's controller, that player may pay {4}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "affirm"], "layer": null}, "untap the creature"], "layer": null}, "raw": "if the player does, untap the creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
