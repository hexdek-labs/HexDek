package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Duplicant takes the size (and creature types) of the creature card it
// exiled; Phyrexian Ingester gets +X/+Y from it. Both statics were text
// the engine never read. Rows are verbatim export entries.
const exiledSizeRows = `
{"name": "Duplicant", "oracle_text": "Imprint — When this creature enters, you may exile target nontoken creature.\nAs long as a card exiled with this creature is a creature card, this creature has the power, toughness, and creature types of the last creature card exiled with it. It's still a Shapeshifter.", "type_line": "Artifact Creature — Shapeshifter", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Duplicant", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["imprint", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": true, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may exile target nontoken creature"}], "layer": null}, "raw": "imprint - when this creature enters, you may exile target nontoken creature"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as a card exiled with this creature is a creature card, this creature has the power, toughness, and creature types of the last creature card exiled with it"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as a card exiled with this creature is a creature card, this creature has the power, toughness, and creature types of the last creature card exiled with it"], "layer": null}, "raw": "as long as a card exiled with this creature is a creature card, this creature has the power, toughness, and creature types of the last creature card exiled with it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "type_add_still", "args": ["shapeshifter"], "layer": null}, "raw": "it's still a shapeshifter"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phyrexian Ingester", "oracle_text": "Imprint — When this creature enters, you may exile target nontoken creature.\nThis creature gets +X/+Y, where X is the exiled creature card's power and Y is its toughness.", "type_line": "Creature — Phyrexian Beast", "mana_cost": "{6}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Phyrexian Ingester", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["imprint", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": true, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may exile target nontoken creature"}], "layer": null}, "raw": "imprint - when this creature enters, you may exile target nontoken creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature gets +x/+y, where x is the exiled creature card's power and y is its toughness"], "layer": null}, "raw": "this creature gets +x/+y, where x is the exiled creature card's power and y is its toughness"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["phyrexian_ingester"], "layer": null}, "raw": "<yield:long-tail:phyrexian_ingester>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grave Titan", "oracle_text": "Deathtouch\nWhenever this creature enters or attacks, create two 2/2 black Zombie creature tokens.", "type_line": "Creature — Giant", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Grave Titan", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, create two 2/2 black zombie creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func exiledSizeCast(t *testing.T, name string, pow, tough int, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(exiledSizeRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(83)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	titanAST, _ := c.Get("Grave Titan")
	addBattlefieldWithAST(gs, 1, "Grave Titan", 6, 6, titanAST, "creature", "giant")
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	card := &Card{Name: name, Owner: 0, BasePower: pow, BaseToughness: tough, Types: types, AST: ast}
	p := resolvePermanentSpellETB(gs, &StackItem{ID: 91, Controller: 0, Kind: "creature", Card: card})
	if p == nil {
		t.Fatalf("%s did not enter", name)
	}
	DrainStack(gs)
	if len(gs.Seats[1].Exile) != 1 {
		t.Fatalf("%s's imprint must exile Grave Titan, exile=%d", name, len(gs.Seats[1].Exile))
	}
	return gs, p
}

func TestExiledCardSize_DuplicantTakesTitansSize(t *testing.T) {
	gs, p := exiledSizeCast(t, "Duplicant", 2, 4, "artifact", "creature", "shapeshifter")
	if gs.PowerOf(p) != 6 || gs.ToughnessOf(p) != 6 {
		t.Fatalf("Duplicant is %d/%d, want 6/6", gs.PowerOf(p), gs.ToughnessOf(p))
	}
	if !gs.HasTypeOf(p, "giant") || !gs.HasTypeOf(p, "shapeshifter") {
		t.Fatal("Duplicant has the Titan's creature type and is still a Shapeshifter")
	}
	p.AddCounter("+1/+1", 1)
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(p) != 7 {
		t.Fatalf("counters still apply on top of the new base size, power %d", gs.PowerOf(p))
	}
}

// Sibling (not on the benchmark): Phyrexian Ingester gets +6/+6.
func TestExiledCardSize_IngesterGetsTitansSize(t *testing.T) {
	gs, p := exiledSizeCast(t, "Phyrexian Ingester", 3, 3, "creature", "phyrexian", "beast")
	if gs.PowerOf(p) != 9 || gs.ToughnessOf(p) != 9 {
		t.Fatalf("Phyrexian Ingester is %d/%d, want 9/9", gs.PowerOf(p), gs.ToughnessOf(p))
	}
}
