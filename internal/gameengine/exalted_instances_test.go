package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r12 g1106 #487: Rafiq of the Many attacked alone with Sublime
// Archangel out. Exalted instances: the Archangel's own, Rafiq's printed
// one and the one the Archangel grants Rafiq -- 3 (plus one per other
// creature). The engine counted 2: a creature with exalted counted once
// however many instances it had. Verbatim prod rows.
const exaltedRows = `{"name": "Sublime Archangel", "oracle_text": "Flying\nExalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\nOther creatures you control have exalted. (If a creature has multiple instances of exalted, each triggers separately.)", "type_line": "Creature — Angel", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sublime Archangel", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "exalted", "args": [], "raw": "exalted"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["exalted", "other"], "layer": null}, "raw": "other creatures you control have exalted"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rafiq of the Many", "oracle_text": "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\nWhenever a creature you control attacks alone, it gains double strike until end of turn.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{1}{G}{W}{U}", "cmc": 4.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Rafiq of the Many", "abilities": [{"__ast_type__": "Keyword", "name": "exalted", "args": [], "raw": "exalted"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_alone", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "double strike", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control attacks alone, it gains double strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func exaltedAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(exaltedRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func TestExalted_SublimeArchangelGrantStacksWithPrintedExalted(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 23, 2
	angel := addBattlefield(gs, 2, "Sublime Archangel", 4, 3, "creature", "angel")
	angel.Card.AST = exaltedAST(t, "Sublime Archangel")
	rafiq := addBattlefield(gs, 2, "Rafiq of the Many", 3, 3, "legendary", "creature", "human", "knight")
	rafiq.Card.AST = exaltedAST(t, "Rafiq of the Many")
	RegisterContinuousEffectsForPermanent(gs, angel)
	RegisterContinuousEffectsForPermanent(gs, rafiq)
	gs.InvalidateCharacteristicsCache()
	// Archangel 1 + Rafiq printed 1 + Rafiq granted 1 = 3.
	if got := CountExalted(gs, 2); got != 3 {
		t.Fatalf("CountExalted = %d, want 3 (Archangel's, Rafiq's printed and Rafiq's granted)", got)
	}
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	_ = bear
	gs.InvalidateCharacteristicsCache()
	if got := CountExalted(gs, 2); got != 4 {
		t.Fatalf("CountExalted = %d with a Bear added, want 4 (the Bear has the granted exalted)", got)
	}
}
