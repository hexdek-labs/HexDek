package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Verbatim prod rows.
const grantWithPumpRows = `{"name": "Scrappy Bruiser", "oracle_text": "Whenever this creature attacks, up to one target attacking creature gets +2/+0 and gains trample until end of turn. Return that creature to its owner's hand at end of combat. (Return it only if it's on the battlefield.)", "type_line": "Creature — Raccoon Warrior", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Scrappy Bruiser", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, up to one target attacking creature gets +2/+0 and gains trample until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "return_to_hand_at", "args": ["end_of_combat"], "layer": null}], "layer": null}, "raw": "return that creature to its owner's hand at end of combat"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kessig Wolf Run", "oracle_text": "{T}: Add {C}.\n{X}{R}{G}, {T}: Target creature gets +X/+0 and gains trample until end of turn.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Kessig Wolf Run", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{x}{r}{g}, {t}: target creature gets +x/+0 and gains trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r15 g1403 #1804-#1808, #2080-#2084: Tovolar, the Midnight
// Scourge's "{X}{R}{G}: Target Wolf or Werewolf you control gets +X/+0 and
// gains trample until end of turn" granted trample and no +X/+0. The
// ability exports as a lone GrantAbility; Kessig Wolf Run has the same
// sentence and the same export.
func TestKessigWolfRunR15_PumpsXAndGrantsTrample(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(grantWithPumpRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Kessig Wolf Run")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 44, 0, "combat", "beginning_of_combat"
	run := addBattlefieldWithAST(gs, 0, "Kessig Wolf Run", 0, 0, ast, "land")
	wolf := addBattlefield(gs, 0, "Wolfir Silverheart", 4, 4, "creature", "wolf", "warrior")
	addBattlefield(gs, 2, "Opposing Bear", 2, 2, "creature", "bear")
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Cost.Mana != nil {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no {X}{R}{G} ability on the prod row")
	}
	AddMana(gs, gs.Seats[0], "R", 1, "test")
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 3, "test")
	if err := ActivateAbility(gs, 0, run, idx, []Target{{Kind: TargetKindPermanent, Permanent: wolf, Seat: 0}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !gs.HasKeywordOf(wolf, "trample") {
		t.Fatal("the Wolf did not gain trample")
	}
	if got := gs.PowerOf(wolf); got != 7 {
		t.Fatalf("Wolf power %d after {X}{R}{G} with X paid, want 7 (4 + X=3)", got)
	}
}
