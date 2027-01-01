package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "that creature's controller ... unless they pay" / "unless that
// creature's controller pays" / "unless its controller pays": the payer is
// the controller of the trigger's event creature (the creature dealt
// combat damage, the enchanted creature) or of the ability's target
// (unless_pay_residual.go). 4 seats; verbatim live rows.

func ccCard(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ccRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast, Types: []string{"creature"}}
}

func ccGame(t *testing.T, h Hat) *GameState {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "combat", "combat_damage"
	gs.Seats[2].Hat = h
	return gs
}

func TestCreatureController_DeathCharmer(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := ccGame(t, h)
		dc := addBattlefield(gs, 0, "Death Charmer", 2, 2, "creature")
		dc.Card.AST = ccCard(t, "Death Charmer").AST
		victim := addBattlefield(gs, 2, "Wall", 0, 5, "creature")
		AddMana(gs, gs.Seats[2], "C", 2, "probe")
		life := gs.Seats[2].Life
		fireCombatDamageTriggers(gs, dc, 2, "creature", 2, victim)
		DrainStack(gs)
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

// Soul Charmer (not on the benchmark): "you gain 2 life unless that
// creature's controller pays {2}".
func TestCreatureController_SoulCharmer(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := ccGame(t, h)
		sc := addBattlefield(gs, 0, "Soul Charmer", 3, 2, "creature")
		sc.Card.AST = ccCard(t, "Soul Charmer").AST
		victim := addBattlefield(gs, 2, "Wall", 0, 5, "creature")
		AddMana(gs, gs.Seats[2], "C", 2, "probe")
		life := gs.Seats[0].Life
		fireCombatDamageTriggers(gs, sc, 3, "creature", 2, victim)
		DrainStack(gs)
		if len(h.offers) != 1 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		want := life + 2
		if pay {
			want = life
		}
		if gs.Seats[0].Life != want {
			t.Errorf("pay=%v: controller life %d, want %d", pay, gs.Seats[0].Life, want)
		}
	}
}

// Seizures (not on the benchmark): the enchanted creature's controller.
func TestCreatureController_Seizures(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := ccGame(t, h)
		host := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
		aura := addBattlefield(gs, 0, "Seizures", 0, 0, "enchantment", "aura")
		aura.Card.AST = ccCard(t, "Seizures").AST
		aura.AttachedTo = host
		AddMana(gs, gs.Seats[2], "C", 3, "probe")
		life := gs.Seats[2].Life
		host.Tapped = true
		FireTapEventASTTriggers(gs, host)
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Amount != 3 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		want := life - 3
		if pay {
			want = life
		}
		if gs.Seats[2].Life != want {
			t.Errorf("pay=%v: life %d, want %d", pay, gs.Seats[2].Life, want)
		}
	}
}

// Erratic Portal (not on the benchmark): "Return target creature to its
// owner's hand unless its controller pays {1}" — the target's controller.
func TestCreatureController_ErraticPortal(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := ccGame(t, h)
		gs.Phase, gs.Step = "main", "precombat_main"
		ep := addBattlefield(gs, 0, "Erratic Portal", 0, 0, "artifact")
		ep.Card.AST = ccCard(t, "Erratic Portal").AST
		bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
		AddMana(gs, gs.Seats[0], "C", 1, "probe")
		AddMana(gs, gs.Seats[2], "C", 1, "probe")
		if err := ActivateAbility(gs, 0, ep, 0, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 2}}); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Amount != 1 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		onBF := false
		for _, p := range gs.Seats[2].Battlefield {
			if p == bear {
				onBF = true
			}
		}
		if onBF != pay {
			t.Errorf("pay=%v: creature on battlefield %v", pay, onBF)
		}
	}
}

const ccRows = `
{"name": "Carrionette", "oracle_text": "{2}{B}{B}: Exile this card and target creature unless that creature's controller pays {2}. Activate only if this card is in your graveyard.", "type_line": "Creature — Skeleton", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Carrionette", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["exile this card and target creature unless that creature's controller pays {2}"], "layer": null}, "timing_restriction": null, "raw": "{2}{b}{b}: exile this card and target creature unless that creature's controller pays {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if this card is in your graveyard"], "layer": null}, "raw": "activate only if this card is in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Death Charmer", "oracle_text": "Whenever this creature deals combat damage to a creature, that creature's controller loses 2 life unless they pay {2}.", "type_line": "Creature — Worm Mercenary", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Death Charmer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_creature", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that creature's controller loses 2 life unless they pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a creature, that creature's controller loses 2 life unless they pay {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Erratic Portal", "oracle_text": "{1}, {T}: Return target creature to its owner's hand unless its controller pays {1}.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Erratic Portal", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return target creature to its owner's hand unless its controller pays {1}"], "layer": null}, "timing_restriction": null, "raw": "{1}, {t}: return target creature to its owner's hand unless its controller pays {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Seizures", "oracle_text": "Enchant creature\nWhenever enchanted creature becomes tapped, this Aura deals 3 damage to that creature's controller unless that player pays {3}.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Seizures", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_tapped", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["this aura deals 3 damage to that creature's controller unless that player pays {3}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever enchanted creature becomes tapped, this aura deals 3 damage to that creature's controller unless that player pays {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crystal Shard", "oracle_text": "{3}, {T} or {U}, {T}: Return target creature to its owner's hand unless its controller pays {1}.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Crystal Shard", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return target creature to its owner's hand unless its controller pays {1}"], "layer": null}, "timing_restriction": null, "raw": "{3}, {t} or {u}, {t}: return target creature to its owner's hand unless its controller pays {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soul Charmer", "oracle_text": "Whenever this creature deals combat damage to a creature, you gain 2 life unless that creature's controller pays {2}.", "type_line": "Creature — Human Rebel", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soul Charmer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_creature", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you gain 2 life unless that creature's controller pays {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a creature, you gain 2 life unless that creature's controller pays {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
