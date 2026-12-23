package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// manifest_typed and swap_pt_typed had no resolve case. Rows are verbatim
// prod ast_dataset.jsonl entries (export 2026-10-16), activated through
// ActivateAbility.
const smallKindRows = `
{"name": "Aquamoeba", "oracle_text": "Discard a card: Switch this creature's power and toughness until end of turn.", "type_line": "Creature — Elemental Beast", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Aquamoeba", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "swap_pt_typed", "args": ["until_end_of_turn"], "layer": null}, "timing_restriction": null, "raw": "discard a card: switch this creature's power and toughness until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Merfolk Thaumaturgist", "oracle_text": "{T}: Switch target creature's power and toughness until end of turn.", "type_line": "Creature — Merfolk Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Merfolk Thaumaturgist", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "swap_pt_typed", "args": ["until_end_of_turn"], "layer": null}, "timing_restriction": null, "raw": "{t}: switch target creature's power and toughness until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sash and Waistcoat, Unmen", "oracle_text": "Whenever a face-down creature attacks one of your opponents, it can't be blocked this combat.\n{3}: Manifest the top card of your library. Any player may activate this ability but only as a sorcery. (To manifest a card, put it onto the battlefield face down as a 2/2 creature. Turn it face up any time for its mana cost if it's a creature card.)", "type_line": "Legendary Creature — Insect Rogue", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sash and Waistcoat, Unmen", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["one of your opponents, it can't be blocked this combat"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a face-down creature attacks one of your opponents, it can't be blocked this combat"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "manifest_typed", "args": [], "layer": null}, "timing_restriction": null, "raw": "{3}: manifest the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_rights", "args": [], "layer": null}, "raw": "any player may activate this ability but only as a sorcery"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func smallKindPerm(t *testing.T, gs *GameState, name string, pow, tough int, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(smallKindRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return addBattlefieldWithAST(gs, 0, name, pow, tough, ast, types...)
}

func TestSmallKinds_AquamoebaSwitchesItself(t *testing.T) {
	gs := newFixtureGame(t)
	amoeba := smallKindPerm(t, gs, "Aquamoeba", 1, 3, "creature", "elemental", "beast")
	gs.Seats[0].Hand = []*Card{{Name: "Spare", Owner: 0}}
	gs.Active = 0
	if err := ActivateAbility(gs, 0, amoeba, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if p, tg := gs.PowerOf(amoeba), gs.ToughnessOf(amoeba); p != 3 || tg != 1 {
		t.Errorf("Aquamoeba after switching = %d/%d, want 3/1", p, tg)
	}
}

func TestSmallKinds_MerfolkThaumaturgistSwitchesBestTarget(t *testing.T) {
	gs := newFixtureGame(t)
	thaum := smallKindPerm(t, gs, "Merfolk Thaumaturgist", 1, 2, "creature", "merfolk", "wizard")
	wall := addBattlefield(gs, 0, "Wall of Something", 1, 6, "creature")
	gs.Active = 0
	if err := ActivateAbility(gs, 0, thaum, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if p, tg := gs.PowerOf(wall), gs.ToughnessOf(wall); p != 6 || tg != 1 {
		t.Errorf("the 1/6 should become 6/1, got %d/%d", p, tg)
	}
}

func TestSmallKinds_SashManifestsTopCard(t *testing.T) {
	gs := newFixtureGame(t)
	sash := smallKindPerm(t, gs, "Sash and Waistcoat, Unmen", 2, 2, "legendary", "creature")
	gs.Seats[0].Library = []*Card{{Name: "Hidden", Owner: 0, Types: []string{"sorcery"}}}
	gs.Active = 0
	gs.Seats[0].ManaPool = 3
	before := len(gs.Seats[0].Battlefield)
	if err := ActivateAbility(gs, 0, sash, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Errorf("manifest should put one face-down 2/2 onto the battlefield, got %d", got)
	}
}

func TestSmallKinds_MerfolkThaumaturgistKillsOpposingZeroPower(t *testing.T) {
	gs := newFixtureGame(t)
	thaum := smallKindPerm(t, gs, "Merfolk Thaumaturgist", 1, 2, "creature", "merfolk", "wizard")
	oppWall := addBattlefield(gs, 1, "Opposing Wall", 0, 4, "creature")
	gs.Active = 0
	if err := ActivateAbility(gs, 0, thaum, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	StateBasedActions(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == oppWall {
			t.Errorf("switching the opposing 0/4 makes it 4/0 — it should die")
		}
	}
}
