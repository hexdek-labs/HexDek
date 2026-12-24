package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1291 — "exile N cards from your graveyard" activation costs (Cost.Extra)
// were never paid. Rows are verbatim prod ast_dataset.jsonl entries.
const gyExileCostRows = `
{"name": "Varina, Lich Queen", "oracle_text": "Whenever you attack with one or more Zombies, draw that many cards, then discard that many cards. You gain that much life.\n{2}, Exile two cards from your graveyard: Create a tapped 2/2 black Zombie creature token.", "type_line": "Legendary Creature — Zombie Wizard", "mana_cost": "{1}{W}{U}{B}", "cmc": 4.0, "colors": ["B", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Varina, Lich Queen", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with one or more zombies, draw that many cards, then discard that many cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack with one or more zombies, draw that many cards, then discard that many cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain that much life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile two cards from your graveyard"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["zombie"], "color": ["B"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": true}, "timing_restriction": null, "raw": "{2}, exile two cards from your graveyard: create a tapped 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grim Lavamancer", "oracle_text": "{R}, {T}, Exile two cards from your graveyard: This creature deals 2 damage to any target.", "type_line": "Creature — Human Wizard", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Grim Lavamancer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile two cards from your graveyard"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{r}, {t}, exile two cards from your graveyard: this creature deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func gyExileVarina(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(gyExileCostRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Varina, Lich Queen")
	gs := sbGame(t)
	v := addBattlefieldWithAST(gs, 0, "Varina, Lich Queen", 4, 4, ast, "creature")
	v.SummoningSick = false
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 2}
	gs.Seats[0].ManaPool = 2
	return gs, v
}

func TestGraveyardExileCost_UnpayableRejects(t *testing.T) {
	gs, v := gyExileVarina(t)
	gs.Seats[0].Graveyard = []*Card{{Name: "Lone Card", Owner: 0, Types: []string{"sorcery"}}}
	if err := ActivateAbility(gs, 0, v, 2, nil); err == nil {
		t.Fatalf("activated with one card in the graveyard (cost: exile two)")
	}
	if gs.Seats[0].ManaPool != 2 {
		t.Errorf("mana spent on a rejected activation: pool %d", gs.Seats[0].ManaPool)
	}
}

func TestGraveyardExileCost_PaysTwoCheapestFirst(t *testing.T) {
	gs, v := gyExileVarina(t)
	swamp := &Card{Name: "Swamp", Owner: 0, Types: []string{"land"}}
	cheap := &Card{Name: "Cheap Spell", Owner: 0, Types: []string{"instant"}, CMC: 1}
	big := &Card{Name: "Big Creature", Owner: 0, Types: []string{"creature"}, CMC: 7}
	gs.Seats[0].Graveyard = []*Card{big, cheap, swamp}
	if err := ActivateAbility(gs, 0, v, 2, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	gy := gs.Seats[0].Graveyard
	if len(gy) != 1 || gy[0] != big {
		t.Errorf("graveyard after paying: %d cards, want only Big Creature left", len(gy))
	}
	if len(gs.Seats[0].Exile) != 2 {
		t.Errorf("exile %d, want the two paid cards", len(gs.Seats[0].Exile))
	}
}
