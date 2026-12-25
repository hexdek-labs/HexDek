package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Taii Wakeen's "{X}, {T}: If a source you control would deal noncombat
// damage to a permanent or player this turn, it deals that much damage
// plus X instead" did nothing: no handler, and the generic path flagged a
// parser gap (live gap list: 16,910). Row is the prod ast_dataset.jsonl
// line verbatim (export 2026-10-16).
const taiiRow = `{"name": "Taii Wakeen, Perfect Shot", "oracle_text": "Whenever a source you control deals noncombat damage to a creature equal to that creature's toughness, draw a card.\n{X}, {T}: If a source you control would deal noncombat damage to a permanent or player this turn, it deals that much damage plus X instead.", "type_line": "Legendary Creature — Human Mercenary", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Taii Wakeen, Perfect Shot", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_source_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["to a creature equal to that creature's toughness, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a source you control deals noncombat damage to a creature equal to that creature's toughness, draw a card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if a source you control would deal noncombat damage to a permanent or player this turn, it deals that much damage plus x instead"], "layer": null}, "timing_restriction": null, "raw": "{x}, {t}: if a source you control would deal noncombat damage to a permanent or player this turn, it deals that much damage plus x instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestTaiiWakeen_PlusXNoncombatDamage(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(taiiRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Taii Wakeen, Perfect Shot")
	if !ok {
		t.Fatal("fixture missing")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	gs.Seats[1].Life = 40
	taii := addPerm(gs, 0, "Taii Wakeen, Perfect Shot", "creature", "legendary")
	taii.Card.AST = ast
	taii.Card.BasePower, taii.Card.BaseToughness = 2, 3
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.HasPrefix(a.Raw, "{x}") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no {X} ability")
	}
	gs.Seats[0].ManaPool = 3 // X = 3
	if err := gameengine.ActivateAbility(gs, 0, taii, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	if n := taii.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}

	shock := addPerm(gs, 0, "Shocker", "creature")
	gameengine.ResolveEffect(gs, shock, &gameast.Damage{
		Amount: gameast.NumberOrRef{IsInt: true, Int: 2},
		Target: gameast.Filter{Base: "opponent", Quantifier: "one", Targeted: true},
	})
	if got := 40 - gs.Seats[1].Life; got != 5 {
		t.Errorf("2 noncombat damage dealt %d after Taii's X=3, want 5", got)
	}

	// The effect ends with the turn.
	gs.Turn++
	gameengine.ResolveEffect(gs, shock, &gameast.Damage{
		Amount: gameast.NumberOrRef{IsInt: true, Int: 2},
		Target: gameast.Filter{Base: "opponent", Quantifier: "one", Targeted: true},
	})
	if got := 40 - gs.Seats[1].Life; got != 7 {
		t.Errorf("next turn's 2 damage made the total %d, want 7 (no bonus)", got)
	}
}
