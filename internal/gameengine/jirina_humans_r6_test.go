package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g502: Jirina, Dauntless General's "Sacrifice Jirina: Humans you
// control gain hexproof and indestructible until end of turn" resolved as
// a residual doing nothing. Row as exported by scripts/export_ast_dataset.py.
const jirinaRow = `{"name": "Jirina, Dauntless General", "oracle_text": "When Jirina enters, exile target player's graveyard.\nSacrifice Jirina: Humans you control gain hexproof and indestructible until end of turn.", "type_line": "Legendary Creature \u2014 Human Soldier", "ast": {"__ast_type__": "CardAST", "name": "Jirina, Dauntless General", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, exile target player's graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["humans you control gain hexproof and indestructible until end of turn"], "layer": null}, "timing_restriction": null, "raw": "sacrifice ~: humans you control gain hexproof and indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestJirina_SacrificeGivesHumansHexproofIndestructible(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	corpus, err := astload.LoadReader(strings.NewReader(jirinaRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Jirina, Dauntless General")
	if !ok {
		t.Fatal("row not loaded")
	}
	jirina := addBattlefield(gs, 0, "Jirina, Dauntless General", 3, 3, "creature", "legendary", "human", "knight")
	jirina.Card.AST = ast
	human := addBattlefield(gs, 0, "Human Soldier", 1, 1, "creature", "human", "soldier")
	elf := addBattlefield(gs, 0, "Elf Druid", 1, 1, "creature", "elf", "druid")
	idx := -1
	for i, ab := range ast.Abilities {
		if strings.Contains(strings.ToLower(abilityRaw(ab)), "sacrifice") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no sacrifice ability")
	}
	if err := ActivateAbility(gs, 0, jirina, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !gs.HasKeywordOf(human, "hexproof") || !gs.HasKeywordOf(human, "indestructible") {
		t.Fatal("the Human did not gain hexproof and indestructible")
	}
	if gs.HasKeywordOf(elf, "hexproof") || gs.HasKeywordOf(elf, "indestructible") {
		t.Fatal("a non-Human gained the keywords")
	}
}
