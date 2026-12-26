package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1003 #589/#602/#1029: Necroduality ("Whenever a nontoken
// Zombie you control enters, create a token that's a copy of that
// creature") copied an opponent's Beast token every time. CopyPermanent
// ignored its target and copied the last creature on any battlefield
// (copy_permanent_source.go). Rows are verbatim prod entries.
const copyPermanentSourceRows = `
{"name": "Mist-Syndicate Naga", "oracle_text": "Ninjutsu {2}{U} ({2}{U}, Return an unblocked attacker you control to hand: Put this card onto the battlefield from your hand tapped and attacking.)\nWhenever this creature deals combat damage to a player, create a token that's a copy of this creature.", "type_line": "Creature — Snake Ninja", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mist-Syndicate Naga", "abilities": [{"__ast_type__": "Keyword", "name": "ninjutsu", "args": ["{2}{u}"], "raw": "ninjutsu {2}{u}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, create a token that's a copy of this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necroduality", "oracle_text": "Whenever a nontoken Zombie you control enters, create a token that's a copy of that creature.", "type_line": "Enchantment", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Necroduality", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_typed_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken zombie you control enters, create a token that's a copy of that creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func copySourceAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(copyPermanentSourceRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return ast
}

func tokenCopiesNamed(gs *GameState, seat int, name string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && p.Card.DisplayName() == name {
			n++
		}
	}
	return n
}

func TestCopyPermanentSource_NecrodualityCopiesTheEnteringZombie(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 27, 0, "main", "precombat_main"
	necro := addBattlefield(gs, 0, "Necroduality", 0, 0, "enchantment")
	necro.Card.AST = copySourceAST(t, "Necroduality")
	addBattlefield(gs, 3, "Beast", 3, 3, "creature", "token", "beast")
	zombie := addBattlefield(gs, 0, "Corpse Knight", 2, 2, "creature", "zombie", "knight")
	FirePermanentETBTriggers(gs, zombie)
	DrainStack(gs)
	if n := tokenCopiesNamed(gs, 0, "Beast"); n != 0 {
		t.Fatalf("Necroduality made %d copies of the opponent's Beast token", n)
	}
	if n := tokenCopiesNamed(gs, 0, "Corpse Knight"); n != 1 {
		t.Fatalf("Necroduality made %d copies of the entering Zombie, want 1", n)
	}
}

func TestCopyPermanentSource_MistSyndicateNagaCopiesItself(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 0, "combat", "combat_damage"
	ast := copySourceAST(t, "Mist-Syndicate Naga")
	naga := addBattlefield(gs, 0, "Mist-Syndicate Naga", 3, 1, "creature", "naga", "ninja")
	naga.Card.AST = ast
	addBattlefield(gs, 2, "Craterhoof Behemoth", 5, 5, "creature")
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			eff = tr.Effect
		}
	}
	ResolveEffect(gs, naga, eff)
	if n := tokenCopiesNamed(gs, 0, "Craterhoof Behemoth"); n != 0 {
		t.Fatal("Mist-Syndicate Naga copied an opponent's creature instead of itself")
	}
	if n := tokenCopiesNamed(gs, 0, "Mist-Syndicate Naga"); n != 1 {
		t.Fatalf("%d Mist-Syndicate Naga token copies, want 1", n)
	}
}
