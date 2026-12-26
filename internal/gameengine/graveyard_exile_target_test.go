package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Exile target <type> card from a graveyard" exported as an Exile whose
// target lost "card ... from a graveyard" (Thraben Heretic: base
// "creature"), so the engine exiled a permanent from the battlefield:
// Thraben Heretic was creature removal and Tamiyo, Compleated Sage's -X
// exiled an opponent's nonland permanent. Verbatim prod rows.
const graveyardExileRows = `{"name": "Deathrite Shaman", "oracle_text": "{T}: Exile target land card from a graveyard. Add one mana of any color. (Activate only as an instant.)\n{B}, {T}: Exile target instant or sorcery card from a graveyard. Each opponent loses 2 life.\n{G}, {T}: Exile target creature card from a graveyard. You gain 2 life.", "type_line": "Creature — Elf Shaman", "mana_cost": "{B/G}", "cmc": 1.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Deathrite Shaman", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{t}: exile target land card from a graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}], "layer": null}, "raw": "add one mana of any color"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "instant", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{b}, {t}: exile target instant or sorcery card from a graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "each opponent loses 2 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{g}, {t}: exile target creature card from a graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thraben Heretic", "oracle_text": "{T}: Exile target creature card from a graveyard.", "type_line": "Creature — Human Wizard", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Thraben Heretic", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{t}: exile target creature card from a graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tamiyo, Compleated Sage", "oracle_text": "Compleated ({G/U/P} can be paid with {G}, {U}, or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)\n+1: Tap up to one target artifact or creature. It doesn't untap during its controller's next untap step.\n−X: Exile target nonland permanent card with mana value X from your graveyard. Create a token that's a copy of that card.\n−7: Create Tamiyo's Notebook, a legendary colorless Book artifact token with \"Spells you cast cost {2} less to cast\" and \"{T}: Draw a card.\"", "type_line": "Legendary Planeswalker — Tamiyo", "mana_cost": "{2}{G}{G/U/P}{U}", "cmc": 5.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Tamiyo, Compleated Sage", "abilities": [{"__ast_type__": "Keyword", "name": "compleated", "args": [], "raw": "compleated"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+1: tap up to one target artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−x"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "−x: exile target nonland permanent card with mana value x from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}], "layer": null}, "raw": "create a token that's a copy of that card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create ~'s notebook, a legendary colorless book artifact token with \"spells you cast cost {2} less to cast\" and \"{t}: draw a card.\""], "layer": null}, "timing_restriction": null, "raw": "−7: create ~'s notebook, a legendary colorless book artifact token with \"spells you cast cost {2} less to cast\" and \"{t}: draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func graveyardExileAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(graveyardExileRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func cardInExile(gs *GameState, seat int, c *Card) bool {
	for _, x := range gs.Seats[seat].Exile {
		if x == c {
			return true
		}
	}
	return false
}

func TestGraveyardExile_ThrabenHereticExilesACardNotACreature(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	heretic := addBattlefield(gs, 0, "Thraben Heretic", 2, 2, "creature")
	heretic.Card.AST = graveyardExileAST(t, "Thraben Heretic")
	foe := addBattlefield(gs, 1, "Opposing Bear", 2, 2, "creature")
	gyCard := &Card{Name: "Dead Bear", Owner: 1, Types: []string{"creature"}, CMC: 2, BasePower: 2, BaseToughness: 2}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, gyCard)
	if err := ActivateAbility(gs, 0, heretic, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if !permanentOnBattlefield(gs, foe) {
		t.Fatal("Thraben Heretic exiled a creature from the battlefield")
	}
	if !cardInExile(gs, 1, gyCard) {
		t.Fatal("the creature card in the graveyard was not exiled")
	}
}

func TestGraveyardExile_TamiyoMinusXTakesFromYourGraveyard(t *testing.T) {
	ast := graveyardExileAST(t, "Tamiyo, Compleated Sage")
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, "from your graveyard") {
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
	theirs := &Card{Name: "Their Ogre", Owner: 1, Types: []string{"creature"}, CMC: 3, BasePower: 3, BaseToughness: 3}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, theirs)
	mine := &Card{Name: "My Ogre", Owner: 0, Types: []string{"creature"}, CMC: 3, BasePower: 3, BaseToughness: 3}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, mine)
	if err := ActivateAbility(gs, 0, tamiyo, idx, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if !permanentOnBattlefield(gs, foe) {
		t.Fatal("Tamiyo's -X exiled an opponent's battlefield permanent")
	}
	if cardInExile(gs, 1, theirs) {
		t.Fatal("Tamiyo's -X exiled a card from an opponent's graveyard; it says your graveyard")
	}
	if !cardInExile(gs, 0, mine) {
		t.Fatal("Tamiyo's -X did not exile the card from your graveyard")
	}
}
