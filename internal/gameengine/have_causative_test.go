package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "You may have <subject> <verb> ..." (residual_choice_r179.go
// haveCausativeRewrite): only a few "have <player> ..." shapes were read;
// "you may have ally creatures you control gain first strike" and "you may
// have it deal damage to target creature" did nothing. Verbatim live rows,
// 4 seats, the trigger resolved off the stack.
func haveSetup(t *testing.T, name string, types ...string) (*GameState, *Permanent, *gameast.Triggered) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(haveRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(23)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	p := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, types...)
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			return gs, p, tr
		}
	}
	t.Fatalf("%s has no trigger", name)
	return nil, nil, nil
}

func haveResolve(gs *GameState, p *Permanent, tr *gameast.Triggered) {
	gs.Stack = append(gs.Stack, &StackItem{ID: 31, Controller: p.Controller, Source: p, Effect: tr.Effect, Trigger: tr, Kind: "triggered"})
	DrainStack(gs)
}

func TestHaveCausative_HighlandBerserker(t *testing.T) {
	gs, p, tr := haveSetup(t, "Highland Berserker", "creature", "human", "barbarian", "ally")
	ally := addBattlefieldWithAST(gs, 0, "Ally", 1, 1, &gameast.CardAST{Name: "Ally"}, "creature", "ally")
	bear := addBattlefieldWithAST(gs, 0, "Bear", 2, 2, &gameast.CardAST{Name: "Bear"}, "creature", "bear")
	haveResolve(gs, p, tr)
	if !gs.HasKeywordOf(ally, "first strike") || !gs.HasKeywordOf(p, "first strike") {
		t.Errorf("Allies without first strike: Berserker=%v other Ally=%v", gs.HasKeywordOf(p, "first strike"), gs.HasKeywordOf(ally, "first strike"))
	}
	if gs.HasKeywordOf(bear, "first strike") {
		t.Errorf("a non-Ally got first strike")
	}
}

func TestHaveCausative_ReclusiveArtificer(t *testing.T) {
	// "When this creature enters, you may have it deal damage to target
	// creature equal to the number of artifacts you control."
	gs, p, tr := haveSetup(t, "Reclusive Artificer", "creature", "human", "artificer")
	addBattlefieldWithAST(gs, 0, "Relic A", 0, 0, &gameast.CardAST{Name: "Relic A"}, "artifact")
	addBattlefieldWithAST(gs, 0, "Relic B", 0, 0, &gameast.CardAST{Name: "Relic B"}, "artifact")
	ogre := addBattlefieldWithAST(gs, 2, "Ogre", 3, 3, &gameast.CardAST{Name: "Ogre"}, "creature")
	haveResolve(gs, p, tr)
	if ogre.MarkedDamage != 2 {
		dead := true
		for _, q := range gs.Seats[2].Battlefield {
			if q == ogre {
				dead = false
			}
		}
		if !dead {
			t.Errorf("Ogre has %d damage, want 2 (two artifacts)", ogre.MarkedDamage)
		}
	}
}

const haveRows = `{"name": "Kinsbaile Balloonist", "oracle_text": "Flying\nWhenever this creature attacks, you may have target creature gain flying until end of turn.", "type_line": "Creature — Kithkin Soldier", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Kinsbaile Balloonist", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may have target creature gain flying until end of turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, you may have target creature gain flying until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Highland Berserker", "oracle_text": "Whenever this creature or another Ally you control enters, you may have Ally creatures you control gain first strike until end of turn.", "type_line": "Creature — Human Berserker Ally", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Highland Berserker", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_or_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may have ally creatures you control gain first strike until end of turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another ally you control enters, you may have ally creatures you control gain first strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reclusive Artificer", "oracle_text": "Haste (This creature can attack and {T} as soon as it comes under your control.)\nWhen this creature enters, you may have it deal damage to target creature equal to the number of artifacts you control.", "type_line": "Creature — Human Artificer", "mana_cost": "{2}{U}{R}", "cmc": 4.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Reclusive Artificer", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may have it deal damage to target creature equal to the number of artifacts you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may have it deal damage to target creature equal to the number of artifacts you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
