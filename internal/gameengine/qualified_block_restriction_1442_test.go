package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1442: a creature's own qualified "can't be blocked by <X>" / "can't be
// blocked except by <X>" / "by more than one creature" / "except by N or
// more creatures" statics were read by nothing (block_restriction_* and
// restriction "unblockable" nodes), so Bog Rats was blocked by Walls and
// Norwood Riders by three creatures. Rows are verbatim prod
// ast_dataset.jsonl entries.
const qualRestrRows = `
{"name": "Bog Rats", "oracle_text": "This creature can't be blocked by Walls.", "type_line": "Creature — Rat", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bog Rats", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by walls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Argothian Sprite", "oracle_text": "This creature can't be blocked by artifact creatures.\n{7}: Put two +1/+1 counters on this creature.", "type_line": "Creature — Faerie", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Argothian Sprite", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by artifact creatures"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{7}", "generic": 7, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{7}: put two +1/+1 counters on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glinting Creeper", "oracle_text": "Converge — This creature enters with two +1/+1 counters on it for each color of mana spent to cast it.\nThis creature can't be blocked by creatures with power 2 or less.", "type_line": "Creature — Plant", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Glinting Creeper", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "converge", "args": ["this creature enters with two +1/+1 counters on it"], "layer": null}, "raw": "converge - this creature enters with two +1/+1 counters on it for each color of mana spent to cast it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "block_restriction_power", "args": [2, "or less"], "layer": null}, "raw": "this creature can't be blocked by creatures with power 2 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Norwood Riders", "oracle_text": "This creature can't be blocked by more than one creature.", "type_line": "Creature — Elf", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Norwood Riders", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "block_restriction_max_one", "args": [], "layer": null}, "raw": "this creature can't be blocked by more than one creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Troll of Khazad-dûm", "oracle_text": "This creature can't be blocked except by three or more creatures.\nSwampcycling {1} ({1}, Discard this card: Search your library for a Swamp card, reveal it, put it into your hand, then shuffle.)", "type_line": "Creature — Troll", "mana_cost": "{5}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Troll of Khazad-dûm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "block_restriction_min_blockers", "args": [3], "layer": null}, "raw": "this creature can't be blocked except by three or more creatures"}, {"__ast_type__": "Keyword", "name": "swampcycling", "args": ["{1}"], "raw": "swampcycling {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prehistoric Pet", "oracle_text": "This creature can't be blocked by creatures with greater power.\n{1}{W}, {T}: Return another target creature you control to its owner's hand. Activate only during your turn.", "type_line": "Creature — Dinosaur Ninja", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Prehistoric Pet", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by creatures with greater power"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "timing_restriction": "activate only during your turn", "raw": "{1}{w}, {t}: return another target creature you control to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Metathran Transport", "oracle_text": "Flying\nThis creature can't be blocked by blue creatures.\n{U}: Target creature becomes blue until end of turn.", "type_line": "Creature — Metathran", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Metathran Transport", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by blue creatures"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target creature becomes blue until end of turn"], "layer": null}, "timing_restriction": null, "raw": "{u}: target creature becomes blue until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Signal Pest", "oracle_text": "Battle cry (Whenever this creature attacks, each other attacking creature gets +1/+0 until end of turn.)\nThis creature can't be blocked except by creatures with flying or reach.", "type_line": "Artifact Creature — Pest", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Signal Pest", "abilities": [{"__ast_type__": "Keyword", "name": "battle cry", "args": [], "raw": "battle cry"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "block_restriction_filter", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "this creature can't be blocked except by creatures with flying or reach"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func qualRestrGame(t *testing.T, name string, pow, tough int) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(qualRestrRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(19)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_blockers"
	atk := addBattlefieldWithAST(gs, 0, name, pow, tough, ast, "creature")
	setPermFlag(atk, flagAttacking, true)
	setAttackerDefender(atk, 1)
	return gs, atk
}

func qualBlocker(gs *GameState, name string, pow, tough int, types ...string) *Permanent {
	return addBattlefield(gs, 1, name, pow, tough, append([]string{"creature"}, types...)...)
}

func TestQualifiedBlockRestrictions_PerBlocker(t *testing.T) {
	cases := []struct {
		card       string
		pow, tough int
		blocker    func(gs *GameState) *Permanent
		legal      bool
	}{
		{"Bog Rats", 1, 1, func(gs *GameState) *Permanent { return qualBlocker(gs, "Wall of Wood", 0, 3, "wall") }, false},
		{"Bog Rats", 1, 1, func(gs *GameState) *Permanent { return qualBlocker(gs, "Grizzly Bears", 2, 2, "bear") }, true},
		{"Argothian Sprite", 2, 1, func(gs *GameState) *Permanent { return qualBlocker(gs, "Ornithopter", 0, 2, "artifact", "thopter") }, false},
		{"Glinting Creeper", 4, 4, func(gs *GameState) *Permanent { return qualBlocker(gs, "Grizzly Bears", 2, 2, "bear") }, false},
		{"Glinting Creeper", 4, 4, func(gs *GameState) *Permanent { return qualBlocker(gs, "Hill Giant", 3, 3, "giant") }, true},
		{"Prehistoric Pet", 2, 2, func(gs *GameState) *Permanent { return qualBlocker(gs, "Hill Giant", 3, 3, "giant") }, false},
		{"Prehistoric Pet", 2, 2, func(gs *GameState) *Permanent { return qualBlocker(gs, "Grizzly Bears", 2, 2, "bear") }, true},
		{"Signal Pest", 0, 1, func(gs *GameState) *Permanent { return qualBlocker(gs, "Grizzly Bears", 2, 2, "bear") }, false},
		{"Signal Pest", 0, 1, func(gs *GameState) *Permanent { return addCreature(gs, 1, "Giant Spider", 2, 4, "reach") }, true},
	}
	for _, c := range cases {
		gs, atk := qualRestrGame(t, c.card, c.pow, c.tough)
		b := c.blocker(gs)
		gs.InvalidateCharacteristicsCache()
		if got := canBlockGS(gs, atk, b); got != c.legal {
			t.Errorf("%s blocked by %s: legal=%v, want %v", c.card, b.Card.Name, got, c.legal)
		}
	}
}

func TestQualifiedBlockRestrictions_MetathranTransportBlue(t *testing.T) {
	gs, atk := qualRestrGame(t, "Metathran Transport", 1, 3)
	// Metathran Transport also has flying, so the blockers fly.
	blue := addCreature(gs, 1, "Blue Bird", 1, 1, "flying")
	blue.Card.Colors = []string{"U"}
	red := addCreature(gs, 1, "Red Bird", 1, 1, "flying")
	red.Card.Colors = []string{"R"}
	gs.InvalidateCharacteristicsCache()
	if canBlockGS(gs, atk, blue) {
		t.Error("Metathran Transport was blockable by a blue creature")
	}
	if !canBlockGS(gs, atk, red) {
		t.Error("Metathran Transport was not blockable by a red creature")
	}
}

func TestQualifiedBlockRestrictions_BlockerCounts(t *testing.T) {
	gs, riders := qualRestrGame(t, "Norwood Riders", 3, 3)
	a := qualBlocker(gs, "A", 1, 1)
	b := qualBlocker(gs, "B", 1, 1)
	if got := sanitizeDeclaredBlockers(gs, 1, riders, []*Permanent{a, b}); len(got) != 1 {
		t.Errorf("Norwood Riders kept %d blockers, want 1 (can't be blocked by more than one creature)", len(got))
	}

	gs, troll := qualRestrGame(t, "Troll of Khazad-dûm", 6, 5)
	a = qualBlocker(gs, "A", 1, 1)
	b = qualBlocker(gs, "B", 1, 1)
	c := qualBlocker(gs, "C", 1, 1)
	if got := sanitizeDeclaredBlockers(gs, 1, troll, []*Permanent{a, b}); len(got) != 0 {
		t.Errorf("Troll of Khazad-dum kept %d of 2 blockers, want 0 (needs three or more)", len(got))
	}
	if got := sanitizeDeclaredBlockers(gs, 1, troll, []*Permanent{a, b, c}); len(got) != 3 {
		t.Errorf("Troll of Khazad-dum kept %d of 3 blockers, want 3", len(got))
	}
}
