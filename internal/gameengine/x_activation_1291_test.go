package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1291 — {X} in an activation cost was never chosen or paid: every {X}
// ability was free and its effect read X = 0. Rows are verbatim prod
// ast_dataset.jsonl entries.
const xActivationRows = `
{"name": "Crypt Rats", "oracle_text": "{X}: This creature deals X damage to each creature and each player. Spend only black mana on X.", "type_line": "Creature — Rat", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crypt Rats", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{x}: this creature deals x damage to each creature and each player"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spend_only_color_on_x", "args": ["black"], "layer": null}, "raw": "spend only black mana on x"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soothsaying", "oracle_text": "{3}{U}{U}: Shuffle your library.\n{X}: Look at the top X cards of your library, then put them back in any order.", "type_line": "Enchantment", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Soothsaying", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{3}{u}{u}: shuffle your library"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "timing_restriction": null, "raw": "{x}: look at the top x cards of your library, then put them back in any order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestXActivation_CryptRatsPaysAndDealsX(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(xActivationRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Crypt Rats")
	gs := sbGame(t)
	rats := addBattlefieldWithAST(gs, 0, "Crypt Rats", 1, 1, ast, "creature")
	rats.SummoningSick = false
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	giant := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{B: 3}
	gs.Seats[0].ManaPool = 3
	if err := ActivateAbility(gs, 0, rats, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if gs.Seats[0].ManaPool != 0 {
		t.Errorf("pool %d after activating with X=3, want 0 (X was not paid)", gs.Seats[0].ManaPool)
	}
	if permanentOnBattlefield(gs, bear) || permanentOnBattlefield(gs, giant) {
		t.Errorf("X=3 damage did not kill the 2/2 and 3/3 (bear dmg %d, giant dmg %d)", bear.MarkedDamage, giant.MarkedDamage)
	}
}

func TestXActivation_ChosenXOnStackItem(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(xActivationRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Soothsaying")
	gs := sbGame(t)
	ss := addBattlefieldWithAST(gs, 0, "Soothsaying", 0, 0, ast, "enchantment")
	idx := 1 // {X}: look at the top X cards
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 2}
	gs.Seats[0].ManaPool = 2
	var seenX int
	gs.EventTap = func(g *GameState, ev *Event) {
		if ev.Kind == "activate_ability" && len(g.Stack) == 0 {
			return
		}
		if n := len(g.Stack); n > 0 && g.Stack[n-1].Kind == "activated" {
			seenX = g.Stack[n-1].ChosenX
		}
	}
	if err := ActivateAbility(gs, 0, ss, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gs.EventTap = nil
	if seenX != 2 || gs.Seats[0].ManaPool != 0 {
		t.Errorf("chosen X %d, pool %d: want X=2 paid from a pool of 2", seenX, gs.Seats[0].ManaPool)
	}
}
