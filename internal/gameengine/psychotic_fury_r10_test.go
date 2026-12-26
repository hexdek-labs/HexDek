package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g905: Psychotic Fury ("Target multicolored creature gains
// double strike until end of turn. Draw a card.") was cast on Urza, Lord
// High Artificer, a mono-blue creature, with no multicolored creature on
// the battlefield. The "multicolored" qualifier was never checked. Row is
// the verbatim prod ast_dataset.jsonl entry.
const psychoticFuryRow = `
{"name": "Psychotic Fury", "oracle_text": "Target multicolored creature gains double strike until end of turn.\nDraw a card.", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Psychotic Fury", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "double strike", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["multicolored"]}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target multicolored creature gains double strike until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func psychoticFuryGame(t *testing.T) (*GameState, *Card, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(psychoticFuryRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Psychotic Fury")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	urza := addBattlefield(gs, 1, "Urza, Lord High Artificer", 1, 4, "legendary", "creature", "human", "artificer")
	urza.Card.Colors = []string{"U"}
	card := &Card{Name: "Psychotic Fury", Owner: 1, Types: []string{"instant"}, Colors: []string{"R"}, CMC: 2, AST: ast}
	return gs, card, urza
}

func TestPsychoticFury_NoMulticoloredCreatureNoLegalTarget(t *testing.T) {
	gs, card, _ := psychoticFuryGame(t)
	if requiredCastTargetsExist(gs, 1, card, collectSpellEffect(card)) {
		t.Fatal("Psychotic Fury has a legal target with only a mono-blue creature on the battlefield")
	}
}

func TestPsychoticFury_TargetsOnlyAMulticoloredCreature(t *testing.T) {
	gs, card, urza := psychoticFuryGame(t)
	gold := addBattlefield(gs, 3, "Gruul Spellbreaker", 3, 3, "creature", "ogre", "warrior")
	gold.Card.Colors = []string{"R", "G"}
	if !requiredCastTargetsExist(gs, 1, card, collectSpellEffect(card)) {
		t.Fatal("Psychotic Fury found no legal target with a red-green creature out")
	}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 1, Card: card, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
	if gs.HasKeywordOf(urza, "double strike") {
		t.Fatal("the mono-blue creature gained double strike")
	}
	if !gs.HasKeywordOf(gold, "double strike") {
		t.Fatal("the multicolored creature didn't gain double strike")
	}
}
