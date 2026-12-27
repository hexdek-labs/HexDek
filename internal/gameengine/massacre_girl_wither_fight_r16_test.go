package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod row.
const massacreGirlWitherRow = `{"name": "Massacre Girl, Known Killer", "oracle_text": "Menace\nCreatures you control have wither. (They deal damage to creatures in the form of -1/-1 counters.)\nWhenever a creature an opponent controls dies, if its toughness was less than 1, draw a card.", "type_line": "Legendary Creature — Human Assassin", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Massacre Girl, Known Killer", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "permanents_have_keyword", "args": ["creatures", "wither"], "layer": "6"}, "raw": "creatures you control have wither"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["its toughness was less than 1"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, if its toughness was less than 1, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r16 g1505 #383-#385, #449: Ulrich fought Massacre Girl, Known
// Killer ("Creatures you control have wither"). Her 4 damage to Ulrich
// was marked and wore off at cleanup instead of becoming four -1/-1
// counters (CR 120.3d applies to any damage, not only combat damage).
func TestMassacreGirlR16_WitherAppliesToFightDamage(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(massacreGirlWitherRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Massacre Girl, Known Killer")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 15, 1, "main", "precombat_main"
	mg := addBattlefieldWithAST(gs, 2, "Massacre Girl, Known Killer", 4, 4, ast, "legendary", "creature", "human", "assassin")
	RegisterContinuousEffectsForPermanent(gs, mg)
	ulrich := addBattlefield(gs, 1, "Ulrich of the Krallenhorde", 4, 4, "legendary", "creature", "human", "werewolf")
	if !HasWither(gs, mg) {
		t.Fatal("Massacre Girl doesn't have wither from her own static")
	}
	FightPermanents(gs, ulrich, mg, nil)
	if ulrich.MarkedDamage != 0 {
		t.Fatalf("Ulrich has %d marked damage; wither damage is dealt as -1/-1 counters", ulrich.MarkedDamage)
	}
	if got := ulrich.Counters["-1/-1"]; got != 4 {
		t.Fatalf("Ulrich has %d -1/-1 counters, want 4", got)
	}
	if mg.Counters["-1/-1"] != 0 || mg.MarkedDamage != 4 {
		t.Fatalf("Ulrich (no wither) should mark 4 damage on Massacre Girl; counters=%d marked=%d", mg.Counters["-1/-1"], mg.MarkedDamage)
	}
}
