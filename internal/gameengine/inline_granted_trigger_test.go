package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1702 #630/#643 and r19 g1802 #226/#343: Combat Research
// ("Enchanted creature has 'Whenever this creature deals combat damage to
// a player, draw a card.'") never drew. The grant exports as
// aura_inline_ability with the quoted ability alone (no quotes) in
// args[0], a shape the attachment-granted trigger dispatcher did not read.
// Table over verbatim prod rows, 4 seats, enchanted creature on seat 0.
func TestInlineGrantedTriggers(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(inlineGrantedRows))
	if err != nil {
		t.Fatal(err)
	}
	setup := func(name string, attachTypes ...string) (*GameState, *Permanent) {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active = 9, 0
		gs.Phase, gs.Step = "combat", "combat_damage"
		bearer := addBattlefield(gs, 0, "Lyse Hext", 2, 2, "legendary", "creature")
		a := addBattlefield(gs, 0, name, 0, 0, attachTypes...)
		a.Card.AST = ast
		a.AttachedTo = bearer
		addLibrary(gs, 0, "C1", "C2", "C3", "C4")
		return gs, bearer
	}
	// Combat damage to a player draws a card.
	for _, name := range []string{"Combat Research", "Sixth Sense"} {
		gs, bearer := setup(name, "enchantment", "aura")
		setPermFlag(bearer, flagAttacking, true)
		setAttackerDefender(bearer, 2)
		DealCombatDamageStep(gs, []*Permanent{bearer}, map[*Permanent][]*Permanent{}, false)
		DrainStack(gs)
		if got := len(gs.Seats[0].Hand); got != 1 {
			t.Errorf("%s: hand %d after the enchanted creature hit a player, want 1", name, got)
		}
		// Blocked: no damage to a player, no draw.
		gs, bearer = setup(name, "enchantment", "aura")
		wall := addBattlefield(gs, 2, "Wall", 0, 5, "creature")
		setPermFlag(bearer, flagAttacking, true)
		setAttackerDefender(bearer, 2)
		DealCombatDamageStep(gs, []*Permanent{bearer}, map[*Permanent][]*Permanent{bearer: {wall}}, false)
		DrainStack(gs)
		if got := len(gs.Seats[0].Hand); got != 0 {
			t.Errorf("%s: hand %d after damage to a creature only, want 0", name, got)
		}
	}
	// "Whenever this creature attacks, ..." granted the same way (Ghostly
	// Touch) is put on the stack once per attack. (Its effect text then
	// goes through the residual grammar like every other granted trigger.)
	{
		gs, bearer := setup("Ghostly Touch", "enchantment", "aura")
		gs.Step = "declare_attackers"
		setPermFlag(bearer, flagAttacking, true)
		setAttackerDefender(bearer, 1)
		fireGrantedAttackTriggers(gs, bearer)
		DrainStack(gs)
		fired := 0
		for _, e := range gs.EventLog {
			if e.Kind == "trigger_fires" && e.Source == "Lyse Hext" {
				fired++
			}
		}
		if fired != 1 {
			t.Errorf("Ghostly Touch: granted attack trigger fired %d times, want 1", fired)
		}
	}
}

const inlineGrantedRows = `{"name": "Ghostly Touch", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature attacks, you may tap or untap target permanent.\"", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ghostly Touch", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature attacks, you may tap or untap target permanent.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature attacks, you may tap or untap target permanent.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sixth Sense", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature deals combat damage to a player, you may draw a card.\"", "type_line": "Enchantment — Aura", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Sixth Sense", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature deals combat damage to a player, you may draw a card.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature deals combat damage to a player, you may draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Animal Friend", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature attacks, create a 1/1 green Squirrel creature token. Put a +1/+1 counter on that token for each Aura and Equipment attached to this creature other than Animal Friend.\"", "type_line": "Enchantment — Aura", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Animal Friend", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature attacks, create a 1/1 green squirrel creature token. put a +1/+1 counter on that token for each aura and equipment attached to this creature other than ~.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature attacks, create a 1/1 green squirrel creature token. put a +1/+1 counter on that token for each aura and equipment attached to this creature other than ~.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Combat Research", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature deals combat damage to a player, draw a card.\"\nAs long as enchanted creature is legendary, it gets +1/+1 and has ward {1}. (Whenever enchanted creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {1}.)", "type_line": "Enchantment — Aura", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Combat Research", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature deals combat damage to a player, draw a card.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature deals combat damage to a player, draw a card.\""}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as enchanted creature is legendary, it gets +1/+1 and has ward {1}"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as enchanted creature is legendary, it gets +1/+1 and has ward {1}"], "layer": null}, "raw": "as long as enchanted creature is legendary, it gets +1/+1 and has ward {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
