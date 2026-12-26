package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r7 g602: Lyse Hext equipped with Wizard's Staff got only her own
// prowess (+1/+1 per noncreature spell). The Staff grants another prowess
// (CR 702.108b: each instance triggers) and makes each of her triggers
// trigger an additional time: +4/+4 per spell. Rows are verbatim prod.
const wizardsStaffRows = `{"name": "Wizard's Staff", "oracle_text": "Equipped creature has prowess. (Whenever its controller casts a noncreature spell, that creature gets +1/+1 until end of turn.)\nIf a triggered ability of equipped creature triggers, that ability triggers an additional time.\nEquip Wizard {1}\nEquip {3}", "type_line": "Artifact \u2014 Equipment", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Wizard's Staff", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_grant", "args": ["prowess", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature has prowess"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a triggered ability of equipped creature triggers", "that ability triggers an additional time"], "layer": null}, "raw": "if a triggered ability of equipped creature triggers, that ability triggers an additional time"}, {"__ast_type__": "Keyword", "name": "equip wizard", "args": ["{1}"], "raw": "equip wizard {1}"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{3}"], "raw": "equip {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lyse Hext", "oracle_text": "Prowess (Whenever you cast a noncreature spell, this creature gets +1/+1 until end of turn.)\nNoncreature spells you cast cost {1} less to cast.\nAs long as you've cast two or more noncreature spells this turn, Lyse Hext has double strike.", "type_line": "Legendary Creature \u2014 Human Rebel Monk", "mana_cost": "{1}{W}{U}", "cmc": 3.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Lyse Hext", "abilities": [{"__ast_type__": "Keyword", "name": "prowess", "args": [], "raw": "prowess"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["noncreature", "{1}"], "layer": null}, "raw": "noncreature spells you cast cost {1} less to cast"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you've cast two or more noncreature spells this turn, ~ has double strike"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you've cast two or more noncreature spells this turn, ~ has double strike"], "layer": null}, "raw": "as long as you've cast two or more noncreature spells this turn, ~ has double strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestWizardsStaff_ProwessInstancesAndDoubling(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(wizardsStaffRows))
	if err != nil {
		t.Fatal(err)
	}
	staffAST, _ := corpus.Get("Wizard's Staff")
	lyseAST, _ := corpus.Get("Lyse Hext")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 3, "main", "precombat_main"
	lyse := addBattlefield(gs, 3, "Lyse Hext", 2, 2, "legendary", "creature")
	lyse.Card.AST = lyseAST
	bear := addBattlefield(gs, 3, "Plain Bear", 2, 2, "creature")
	staff := addBattlefield(gs, 3, "Wizard's Staff", 0, 0, "artifact", "equipment")
	staff.Card.AST = staffAST
	staff.AttachedTo = lyse
	RegisterContinuousEffectsForPermanent(gs, staff)

	spell := &Card{Name: "Opt", Owner: 3, Types: []string{"instant"}}
	FireCastTriggerObservers(gs, spell, 3, false)

	if got := gs.PowerOf(lyse); got != 6 {
		t.Fatalf("Lyse with Wizard's Staff has power %d after one noncreature spell, want 6 (2 + two prowess, each triggering twice)", got)
	}
	if got := gs.PowerOf(bear); got != 2 {
		t.Fatalf("an unequipped creature without prowess got %d power", got)
	}

	// A creature without printed prowess: one granted instance, doubled.
	gs2 := newTestGame(t, 4)
	gs2.Turn, gs2.Active, gs2.Phase, gs2.Step = 9, 1, "main", "precombat_main"
	bear2 := addBattlefield(gs2, 1, "Plain Bear", 2, 2, "creature")
	staff2 := addBattlefield(gs2, 1, "Wizard's Staff", 0, 0, "artifact", "equipment")
	staff2.Card.AST = staffAST
	staff2.AttachedTo = bear2
	RegisterContinuousEffectsForPermanent(gs2, staff2)
	FireCastTriggerObservers(gs2, &Card{Name: "Opt", Owner: 1, Types: []string{"instant"}}, 1, false)
	if got := gs2.PowerOf(bear2); got != 4 {
		t.Fatalf("a Bear with Wizard's Staff has power %d after a spell, want 4", got)
	}
}
