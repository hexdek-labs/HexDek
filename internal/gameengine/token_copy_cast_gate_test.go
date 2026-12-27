package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r19 g1801 #1258-#1262: Cackling Counterpart ("Create a token that's
// a copy of target creature you control") was cast by flashback with no
// creature under its caster's control; 7 mana spent, copy=no_target. The
// copied creature is the spell's target (CR 601.2c) but the cast gate did
// not read CreateToken.IsCopyOf. Verbatim prod rows, 4 seats.
func TestTokenCopyCastNeedsTarget(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(tokenCopyCastRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Cackling Counterpart", "Quasiduplicate", "Heat Shimmer"} {
		ast, _ := corpus.Get(name)
		spell := &Card{Name: name, AST: ast, Owner: 2, Types: []string{"instant"}}
		gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 39, "main", "precombat_main"
		add := func(seat int, n string) {
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &Permanent{
				Card:       &Card{Name: n, Owner: seat, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
				Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}})
		}
		add(0, "Opponent's Bear")
		add(3, "Other Opponent's Bear")
		eff := typedSpellBodyEffect(spell)
		got := requiredCastTargetsExist(gs, 2, spell, eff)
		wantNoOwn := name == "Heat Shimmer" // "target creature": any creature
		if got != wantNoOwn {
			t.Errorf("%s castable=%v with no creature of its caster's (opponents have creatures), want %v", name, got, wantNoOwn)
		}
		add(2, "Own Bear")
		if !requiredCastTargetsExist(gs, 2, spell, eff) {
			t.Errorf("%s not castable with a creature of its caster's", name)
		}
	}
	// Nothing on any battlefield: not even Heat Shimmer can be cast.
	ast, _ := corpus.Get("Heat Shimmer")
	spell := &Card{Name: "Heat Shimmer", AST: ast, Owner: 2, Types: []string{"sorcery"}}
	gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
	if requiredCastTargetsExist(gs, 2, spell, typedSpellBodyEffect(spell)) {
		t.Errorf("Heat Shimmer castable with no creature anywhere")
	}
}

const tokenCopyCastRows = `{"name": "Heat Shimmer", "oracle_text": "Create a token that's a copy of target creature, except it has haste and \"At the beginning of the end step, exile this token.\"", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Heat Shimmer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature, except it has haste and \"at the beginning of the end step, exile this token.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Quasiduplicate", "oracle_text": "Create a token that's a copy of target creature you control.\nJump-start (You may cast this card from your graveyard by discarding a card in addition to paying its other costs. Then exile this card.)", "type_line": "Sorcery", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Quasiduplicate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature you control"}, {"__ast_type__": "Keyword", "name": "jump-start", "args": [], "raw": "jump-start"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cackling Counterpart", "oracle_text": "Create a token that's a copy of target creature you control.\nFlashback {5}{U}{U} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cackling Counterpart", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature you control"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{5}{u}{u}"], "raw": "flashback {5}{u}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
