package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tamiyo, Compleated Sage's -X: "Exile target nonland permanent card with
// mana value X from your graveyard. Create a token that's a copy of that
// card." Verbatim prod row.
const tamiyoCompleatedRow = `{"name": "Tamiyo, Compleated Sage", "oracle_text": "Compleated ({G/U/P} can be paid with {G}, {U}, or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)\n+1: Tap up to one target artifact or creature. It doesn't untap during its controller's next untap step.\n−X: Exile target nonland permanent card with mana value X from your graveyard. Create a token that's a copy of that card.\n−7: Create Tamiyo's Notebook, a legendary colorless Book artifact token with \"Spells you cast cost {2} less to cast\" and \"{T}: Draw a card.\"", "type_line": "Legendary Planeswalker — Tamiyo", "mana_cost": "{2}{G}{G/U/P}{U}", "cmc": 5.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Tamiyo, Compleated Sage", "abilities": [{"__ast_type__": "Keyword", "name": "compleated", "args": [], "raw": "compleated"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+1: tap up to one target artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−x"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "−x: exile target nonland permanent card with mana value x from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}], "layer": null}, "raw": "create a token that's a copy of that card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create ~'s notebook, a legendary colorless book artifact token with \"spells you cast cost {2} less to cast\" and \"{t}: draw a card.\""], "layer": null}, "timing_restriction": null, "raw": "−7: create ~'s notebook, a legendary colorless book artifact token with \"spells you cast cost {2} less to cast\" and \"{t}: draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestTamiyoCompleated_MinusXCopiesGraveyardCard(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(tamiyoCompleatedRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Tamiyo, Compleated Sage")
	if !ok {
		t.Fatal("no Tamiyo row")
	}
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.HasPrefix(a.Raw, "\u2212x") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no -X ability")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 20, 0, "main", "precombat_main"
	tamiyo := addBattlefield(gs, 0, "Tamiyo, Compleated Sage", 0, 0, "legendary", "planeswalker")
	tamiyo.Card.AST = ast
	tamiyo.Counters["loyalty"] = 5
	foe := addBattlefield(gs, 1, "Opposing Relic", 0, 0, "artifact")
	foe.Card.CMC = 3
	gyCard := &Card{Name: "Graveyard Ogre", Owner: 0, Types: []string{"creature"}, CMC: 3, ManaCostString: "{2}{R}", BasePower: 3, BaseToughness: 3}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, gyCard)
	gs.Flags = map[string]int{"x": 3}
	err = ActivateAbility(gs, 0, tamiyo, idx, nil)
	DrainStack(gs)
	t.Logf("activate err=%v", err)
	if !permanentOnBattlefield(gs, foe) {
		t.Errorf("the -X exiled an opponent's battlefield permanent; it targets a card in your graveyard")
	}
	copied := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Card.DisplayName() == "Graveyard Ogre" {
			copied = true
		}
	}
	inExile := false
	for _, c := range gs.Seats[0].Exile {
		if c == gyCard {
			inExile = true
		}
	}
	if !inExile {
		t.Errorf("Graveyard Ogre was not exiled from the graveyard")
	}
	if !copied {
		t.Errorf("no token copy of the exiled card")
	}
}
