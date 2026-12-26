package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 g1303 #1381, g1305 #1375: Arlinn Kord's 0 ("Create a 2/2 green
// Wolf creature token. Transform Arlinn Kord.") made the Wolf and never
// transformed; the parser split "Transform ~" into its own Static.
// Verbatim prod row.
const arlinnKordRow = `{"name": "Arlinn Kord // Arlinn, Embraced by the Moon", "oracle_text": "+1: Until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste.\n0: Create a 2/2 green Wolf creature token. Transform Arlinn Kord.\n+1: Creatures you control get +1/+1 and gain trample until end of turn.\n−1: Arlinn deals 3 damage to any target. Transform Arlinn.\n−6: You get an emblem with \"Creatures you control have haste and '{T}: This creature deals damage equal to its power to any target.'\"", "type_line": "Legendary Planeswalker — Arlinn // Legendary Planeswalker — Arlinn", "mana_cost": "", "cmc": 4.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Arlinn Kord // Arlinn, Embraced by the Moon", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste"], "layer": null}, "timing_restriction": null, "raw": "+1: until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["green", "wolf"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "0: create a 2/2 green wolf creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "raw": "transform ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "permanent"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}, "timing_restriction": null, "raw": "+1: creatures you control get +1/+1 and gain trample until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−1"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "−1: ~ deals 3 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "raw": "transform ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["creatures you control have haste and '{t}: this creature deals damage equal to its power to any target.'"], "layer": null}, "timing_restriction": null, "raw": "−6: you get an emblem with \"creatures you control have haste and '{t}: this creature deals damage equal to its power to any target.'\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestArlinnKord_ZeroTransforms(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(arlinnKordRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Arlinn Kord // Arlinn, Embraced by the Moon")
	if !ok {
		t.Fatal("no Arlinn Kord row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 36, 2, "main", "precombat_main"
	arlinn := addBattlefield(gs, 2, "Arlinn Kord // Arlinn, Embraced by the Moon", 0, 0, "legendary", "planeswalker", "arlinn")
	// Faces as deckparser.AttachTransformFaces builds them in production.
	front, back, ok := SplitFaceAbilities(ast,
		"+1: Until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste.\n0: Create a 2/2 green Wolf creature token. Transform Arlinn Kord.",
		"+1: Creatures you control get +1/+1 and gain trample until end of turn.\n−1: Arlinn deals 3 damage to any target. Transform Arlinn.\n−6: You get an emblem with \"Creatures you control have haste and '{T}: This creature deals damage equal to its power to any target.'\"",
		[]string{"Arlinn Kord // Arlinn, Embraced by the Moon", "Arlinn Kord", "Arlinn, Embraced by the Moon", "Arlinn"})
	if !ok {
		t.Fatal("SplitFaceAbilities could not split the prod row")
	}
	arlinn.Card.AST = front
	arlinn.Card.FaceLayout = "transform"
	arlinn.Card.Faces = []CardFace{
		{Name: "Arlinn Kord", TypeLine: "legendary planeswalker — arlinn", Types: []string{"legendary", "planeswalker", "arlinn"}, AST: front},
		{Name: "Arlinn, Embraced by the Moon", TypeLine: "legendary planeswalker — arlinn", Types: []string{"legendary", "planeswalker", "arlinn"}, AST: back},
	}
	if arlinn.Counters == nil {
		arlinn.Counters = map[string]int{}
	}
	arlinn.Counters["loyalty"] = 3
	InitTransformFaces(arlinn)
	before := len(gs.Seats[2].Battlefield)
	if err := ActivateAbility(gs, 2, arlinn, 1, nil); err != nil {
		t.Fatalf("activate 0: %v", err)
	}
	DrainStack(gs)
	if len(gs.Seats[2].Battlefield) != before+1 {
		t.Fatalf("no Wolf token: battlefield %d -> %d", before, len(gs.Seats[2].Battlefield))
	}
	if !arlinn.Transformed {
		t.Fatal("Arlinn Kord did not transform after its 0 ability")
	}
}
