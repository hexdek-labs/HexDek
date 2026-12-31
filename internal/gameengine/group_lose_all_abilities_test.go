package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Creatures lose all abilities" (Dress Down) registered nothing — only
// Humility was registered, by name — and a creature cast under either
// still fired its enters ability: the cast path pushed enters triggers
// from the printed card without asking whether the permanent had lost
// its abilities (CR 613.1f, 603.10). The cast path now uses the same push
// as every other entry, which also brings ability-word enters triggers
// (Raid, Imprint, ...) to cast permanents. Rows are verbatim export
// entries (Dress Down from a candidate export; the others live).
const loseAllRows = `
{"name": "Mulldrifter", "oracle_text": "Flying\nWhen this creature enters, draw two cards.\nEvoke {2}{U} (You may cast this spell for its evoke cost. If you do, it's sacrificed when it enters.)", "type_line": "Creature — Elemental", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mulldrifter", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, draw two cards"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["{2}{u}"], "raw": "evoke {2}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wingmate Roc", "oracle_text": "Flying\nRaid — When this creature enters, if you attacked this turn, create a 3/4 white Bird creature token with flying.\nWhenever this creature attacks, you gain 1 life for each attacking creature.", "type_line": "Creature — Bird", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wingmate Roc", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["raid", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you attacked this turn"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 4], "types": ["bird"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if you attacked this turn, create a 3/4 white bird creature token with flying"}], "layer": null}, "raw": "raid - when this creature enters, if you attacked this turn, create a 3/4 white bird creature token with flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, you gain 1 life for each attacking creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Humility", "oracle_text": "All creatures lose all abilities and have base power and toughness 1/1.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Humility", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["all creatures lose all abilities and have base power and toughness 1/1"], "layer": null}, "raw": "all creatures lose all abilities and have base power and toughness 1/1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grave Titan", "oracle_text": "Deathtouch\nWhenever this creature enters or attacks, create two 2/2 black Zombie creature tokens.", "type_line": "Creature — Giant", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Grave Titan", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, create two 2/2 black zombie creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dress Down", "oracle_text": "Flash\nWhen this enchantment enters, draw a card.\nCreatures lose all abilities.\nAt the beginning of the end step, sacrifice this enchantment.", "type_line": "Enchantment", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dress Down", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures lose all abilities"], "layer": null}, "raw": "creatures lose all abilities"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the end step, sacrifice this enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func loseAllGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(loseAllRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(53)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Wastes", Owner: 0, Types: []string{"land"}})
	}
	return gs, c
}

func loseAllCast(t *testing.T, gs *GameState, c *astload.Corpus, name string, pow, tough int, types ...string) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	card := &Card{Name: name, Owner: 0, BasePower: pow, BaseToughness: tough, Types: types, AST: ast}
	p := resolvePermanentSpellETB(gs, &StackItem{ID: 77, Controller: 0, Kind: "creature", Card: card})
	if p == nil {
		t.Fatalf("%s did not enter", name)
	}
	DrainStack(gs)
	return p
}

func loseAllPlace(t *testing.T, gs *GameState, c *astload.Corpus, name string) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "enchantment")
	RegisterContinuousEffectsForPermanent(gs, p)
	return p
}

func countNamedPrefix(gs *GameState, seat int, prefix string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && strings.HasPrefix(p.Card.Name, prefix) {
			n++
		}
	}
	return n
}

func TestGroupLoseAllAbilities_DressDownStopsGraveTitanEnters(t *testing.T) {
	gs, c := loseAllGame(t)
	loseAllPlace(t, gs, c, "Dress Down")
	titan := loseAllCast(t, gs, c, "Grave Titan", 6, 6, "creature", "giant")
	if !gs.HasLostAllAbilities(titan) {
		t.Fatal("under Dress Down a creature has no abilities")
	}
	if gs.HasKeywordOf(titan, "deathtouch") {
		t.Fatal("Grave Titan keeps deathtouch under Dress Down")
	}
	if n := countNamedPrefix(gs, 0, "Zombie"); n != 0 {
		t.Fatalf("Grave Titan's enters ability triggered under Dress Down: %d Zombies", n)
	}
}

// Sibling (not on the benchmark): a cast Mulldrifter draws nothing under
// Humility, and is a 1/1.
func TestGroupLoseAllAbilities_HumilityStopsMulldrifterDraw(t *testing.T) {
	gs, c := loseAllGame(t)
	loseAllPlace(t, gs, c, "Humility")
	m := loseAllCast(t, gs, c, "Mulldrifter", 2, 2, "creature", "elemental")
	if n := len(gs.Seats[0].Hand); n != 0 {
		t.Fatalf("Mulldrifter drew %d under Humility", n)
	}
	if gs.PowerOf(m) != 1 || gs.ToughnessOf(m) != 1 {
		t.Fatalf("Mulldrifter under Humility is %d/%d, want 1/1", gs.PowerOf(m), gs.ToughnessOf(m))
	}
}

// Without Dress Down the cast creature's enters abilities fire, including
// an ability-word one (Raid), which the cast path skipped.
func TestGroupLoseAllAbilities_CastEntersTriggersStillFire(t *testing.T) {
	gs, c := loseAllGame(t)
	loseAllCast(t, gs, c, "Grave Titan", 6, 6, "creature", "giant")
	if n := countNamedPrefix(gs, 0, "Zombie"); n != 2 {
		t.Fatalf("cast Grave Titan made %d Zombies, want 2", n)
	}
	gs.Seats[0].Turn.Attacked = true
	loseAllCast(t, gs, c, "Wingmate Roc", 3, 4, "creature", "bird")
	if n := countNamedPrefix(gs, 0, "Bird"); n != 1 {
		t.Fatalf("cast Wingmate Roc after attacking made %d Birds, want 1 (raid)", n)
	}
}
