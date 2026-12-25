package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape review r5 (#1465): Finest Hour's "whenever a creature you control
// attacks alone, if it's the first combat phase of the turn, ..." went on
// the stack again in the extra combat it created (the intervening if was
// only checked at resolution off the upkeep/end-step path), and Nether
// Spirit's graveyard-only upkeep trigger fired while it was on the
// battlefield. Rows are the verbatim prod ast_dataset.jsonl entries.
const astPhantomRows = `
{"name": "Finest Hour", "oracle_text": "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\nWhenever a creature you control attacks alone, if it's the first combat phase of the turn, untap that creature. After this phase, there is an additional combat phase.", "type_line": "Enchantment", "mana_cost": "{2}{G}{W}{U}", "cmc": 5.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Finest Hour", "abilities": [{"__ast_type__": "Keyword", "name": "exalted", "args": [], "raw": "exalted"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_alone", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it's the first combat phase of the turn"]}, "body": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control attacks alone, if it's the first combat phase of the turn, untap that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "ExtraCombat", "kind": "extra_combat", "after_this": true}], "layer": null}, "raw": "after this phase, there is an additional combat phase"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nether Spirit", "oracle_text": "At the beginning of your upkeep, if this card is the only creature card in your graveyard, you may return this card to the battlefield.", "type_line": "Creature — Spirit", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nether Spirit", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this card is the only creature card in your graveyard, you may return this card to the battlefield"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is the only creature card in your graveyard, you may return this card to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func astPhantomGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(astPhantomRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 6, 0
	p := addCreature(gs, 0, name, 2, 2)
	p.Card.AST = ast
	return gs, p
}

func TestFinestHour_NoTriggerOutsideTheFirstCombat(t *testing.T) {
	gs, fh := astPhantomGame(t, "Finest Hour")
	fh.Card.Types = []string{"enchantment"}
	atk := addCreature(gs, 0, "Lone Bear", 2, 2)
	setAttackerDefender(atk, 1)
	setPermFlag(atk, flagDeclaredAttacker, true)
	setPermFlag(atk, flagAttacking, true)
	gs.Phase, gs.Step = "combat", "declare_attackers"

	gs.Flags[flagCombatPhasesThisTurn] = 2
	fireClassifiedAttackTriggers(gs, 0, []*Permanent{atk}, map[*Permanent]struct{}{atk: {}})
	if n := stackPushesFrom(gs, "Finest Hour"); n != 0 {
		t.Fatalf("Finest Hour put %d abilities on the stack in the second combat, want 0", n)
	}
	DrainStack(gs)

	gs.Flags[flagCombatPhasesThisTurn] = 1
	fireClassifiedAttackTriggers(gs, 0, []*Permanent{atk}, map[*Permanent]struct{}{atk: {}})
	if n := stackPushesFrom(gs, "Finest Hour"); n != 1 {
		t.Fatalf("Finest Hour put %d abilities on the stack in the first combat, want 1", n)
	}
}

func TestNetherSpirit_NoUpkeepTriggerOnTheBattlefield(t *testing.T) {
	gs, _ := astPhantomGame(t, "Nether Spirit")
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Nether Spirit"); n != 0 {
		t.Fatalf("Nether Spirit put %d abilities on the stack from the battlefield, want 0 (it works only from the graveyard)", n)
	}
}
