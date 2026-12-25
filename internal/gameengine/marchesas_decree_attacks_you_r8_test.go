package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g702/g705: Marchesa's Decree ("Whenever a creature attacks you
// or a planeswalker you control, that creature's controller loses 1
// life") never triggered. Row from the prod ast_dataset.jsonl.
const marchesasDecreeRow = `{"name": "Marchesa's Decree", "oracle_text": "When this enchantment enters, you become the monarch.\nWhenever a creature attacks you or a planeswalker you control, that creature's controller loses 1 life.", "type_line": "Enchantment", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Marchesa's Decree", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_monarch_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, you become the monarch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["you or a planeswalker you control, that creature's controller loses 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature attacks you or a planeswalker you control, that creature's controller loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestMarchesasDecree_AttackersControllerLosesLife(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(marchesasDecreeRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Marchesa's Decree")
	if !ok {
		t.Fatal("no Marchesa's Decree row")
	}
	gs := newTestGame(t, 3)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "combat", "declare_attackers"
	decree := addBattlefield(gs, 1, "Marchesa's Decree", 0, 0, "enchantment")
	decree.Card.AST = ast
	a1 := addBattlefield(gs, 0, "Attacker A", 2, 2, "creature")
	a2 := addBattlefield(gs, 0, "Attacker B", 2, 2, "creature")
	a3 := addBattlefield(gs, 0, "Attacker C", 2, 2, "creature")
	for _, a := range []*Permanent{a1, a2} {
		setAttackerDefender(a, 1)
		setPermFlag(a, flagDeclaredAttacker, true)
		setPermFlag(a, flagAttacking, true)
	}
	setAttackerDefender(a3, 2) // attacks someone else: no trigger
	setPermFlag(a3, flagDeclaredAttacker, true)
	setPermFlag(a3, flagAttacking, true)
	l0, l1, l2 := gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life
	fireAttackTriggers(gs, 0, []*Permanent{a1, a2, a3})
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	if d := l0 - gs.Seats[0].Life; d != 2 {
		t.Fatalf("the attacking player lost %d life, want 2 (two creatures attacked the Decree's controller)", d)
	}
	if gs.Seats[1].Life != l1 || gs.Seats[2].Life != l2 {
		t.Fatal("only the attackers' controller loses life")
	}
}
