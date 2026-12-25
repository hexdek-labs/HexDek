package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1468: Goro-Goro and Satoru's {1}{R} haste grant was an OnActivated stub
// that logged an unmodeled partial; the AST grant is what does the work and
// this pins it. Goro-Goro's Dragon Spirit
// and Primo's Fractal were placed on the battlefield directly, skipping
// token doublers and token_created triggers. The row is the verbatim prod
// ast_dataset.jsonl entry.
const goroGoroRow = `{"name": "Goro-Goro and Satoru", "oracle_text": "Whenever one or more creatures you control that entered this turn deal combat damage to a player, create a 5/5 red Dragon Spirit creature token with flying.\n{1}{R}: Creatures you control gain haste until end of turn.", "type_line": "Legendary Creature — Goblin Human", "mana_cost": "{U}{B}{R}", "cmc": 3.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Goro-Goro and Satoru", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [5, 5], "types": ["dragon", "spirit"], "color": ["R"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control that entered this turn deal combat damage to a player, create a 5/5 red dragon spirit creature token with flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "haste", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{1}{r}: creatures you control gain haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGoroGoro_HasteGrantGivesYourCreaturesHaste(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(goroGoroRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Goro-Goro and Satoru")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	goro := addCombatSource(gs, 0, "Goro-Goro and Satoru")
	goro.Card.AST = ast
	fresh := addCombatSource(gs, 0, "Fresh Bear")
	fresh.SummoningSick = true
	theirs := addCombatSource(gs, 1, "Their Bear")
	theirs.SummoningSick = true

	gs.Seats[0].ManaPool = 2
	gameengine.EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.R = 2
	if err := gameengine.ActivateAbility(gs, 0, goro, 1, nil); err != nil {
		t.Fatalf("activation refused: %v", err)
	}
	gameengine.DrainStack(gs)
	if !gs.HasKeywordOf(fresh, "haste") {
		t.Fatal("a creature Goro-Goro's controller controls did not gain haste")
	}
	if gs.HasKeywordOf(theirs, "haste") {
		t.Fatal("an opponent's creature gained haste")
	}
}

func TestGoroGoro_DragonSpiritIsDoubledAndTriggersTokenCreated(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	ds := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterDoublingSeason(gs, ds)
	addCombatSource(gs, 0, "Goro-Goro and Satoru")
	a := groupCDAttacker(gs, 0, 1, "Fresh A", 2)
	a.SummoningSick = true
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	gameengine.DrainStack(gs)
	var dragons []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.IsToken() && cardHasType(p.Card, "dragon") {
			dragons = append(dragons, p)
		}
	}
	if len(dragons) != 2 {
		t.Fatalf("%d Dragon Spirits under Doubling Season, want 2", len(dragons))
	}
	for _, d := range dragons {
		if !gs.HasKeywordOf(d, "flying") || gs.PowerOf(d) != 5 {
			t.Errorf("Dragon Spirit is %d power, flying=%v; want a 5/5 flier", gs.PowerOf(d), gs.HasKeywordOf(d, "flying"))
		}
	}
	if gs.Seats[0].Turn.TokensCreated != 2 {
		t.Errorf("TokensCreated=%d, want 2", gs.Seats[0].Turn.TokensCreated)
	}
}

func TestPrimo_FractalIsDoubledAndCountersAreDoubled(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	ds := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterDoublingSeason(gs, ds)
	addCombatSource(gs, 0, "Primo, the Unbounded")
	a := groupCDAttacker(gs, 0, 1, "Zero A", 0)
	a.Counters = map[string]int{"+1/+1": 3}
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	gameengine.DrainStack(gs)
	var fractals []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.IsToken() && cardHasType(p.Card, "fractal") {
			fractals = append(fractals, p)
		}
	}
	if len(fractals) != 2 {
		t.Fatalf("%d Fractals under Doubling Season, want 2", len(fractals))
	}
	for _, f := range fractals {
		if got := f.Counters["+1/+1"]; got != 6 {
			t.Errorf("Fractal has %d +1/+1 counters, want 6 (3 damage, doubled)", got)
		}
	}
}
