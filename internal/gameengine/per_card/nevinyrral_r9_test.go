package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g804: Nevinyrral, Urborg Tyrant returned by Living Death ran a
// per_card "ETB" that destroyed all artifacts, creatures and enchantments
// (six permanents). That wipe is its DIES trigger (after paying {1}); the
// ETB makes a tapped 2/2 Zombie for each creature that died this turn.
// Row from the prod ast_dataset.jsonl.
const nevinyrralRow = `{"name": "Nevinyrral, Urborg Tyrant", "oracle_text": "Hexproof from artifacts, creatures, and enchantments\nWhen Nevinyrral enters, create a tapped 2/2 black Zombie creature token for each creature that died this turn.\nWhen Nevinyrral dies, you may pay {1}. When you do, destroy all artifacts, creatures, and enchantments.", "type_line": "Legendary Creature — Zombie Wizard", "mana_cost": "{3}{W}{U}{B}", "cmc": 6.0, "colors": ["B", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Nevinyrral, Urborg Tyrant", "abilities": [{"__ast_type__": "Keyword", "name": "hexproof from", "args": ["artifacts, creatures, and enchantments"], "raw": "hexproof from artifacts, creatures, and enchantments"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a tapped 2/2 black zombie creature token for each creature that died this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, create a tapped 2/2 black zombie creature token for each creature that died this turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "pay_mana_typed", "args": [1], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ dies, you may pay {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, destroy all artifacts, creatures, and enchantments"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestNevinyrralR9_ETBMakesZombiesAndDestroysNothing(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(nevinyrralRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Nevinyrral, Urborg Tyrant")
	if !ok {
		t.Fatal("no Nevinyrral row")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 0, "main", "precombat_main"
	gs.TurnDeaths = 2
	witness := addPerm(gs, 0, "Timeless Witness", "creature")
	witness.Card.BasePower, witness.Card.BaseToughness = 2, 1
	signet := addPerm(gs, 1, "Arcane Signet", "artifact")
	nev := addPerm(gs, 0, "Nevinyrral, Urborg Tyrant", "legendary", "creature", "zombie", "wizard")
	nev.Card.BasePower, nev.Card.BaseToughness = 2, 6
	nev.Card.AST = ast
	gameengine.FirePermanentETBTriggers(gs, nev)
	gameengine.DrainStack(gs)
	for _, p := range []*gameengine.Permanent{witness, signet} {
		found := false
		for _, q := range gs.Seats[p.Controller].Battlefield {
			if q == p {
				found = true
			}
		}
		if !found {
			t.Fatalf("Nevinyrral's entering destroyed %s", p.Card.Name)
		}
	}
	zombies := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Tapped {
			for _, ty := range p.Card.Types {
				if ty == "zombie" {
					zombies++
				}
			}
		}
	}
	if zombies != 2 {
		t.Fatalf("Nevinyrral made %d tapped Zombies, want 2 (two creatures died this turn)", zombies)
	}
}
