package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "For each color among permanents you control, add one mana of that
// color." Bloom Tender's labelled cost ("Vivid — {T}") kept its label in
// Cost.Extra, so it wasn't a free {T} source, and a Conditional body wasn't
// a mana ability at all; when it did resolve, every colour came out "any".
// Rows are verbatim export entries.
const vividManaRows = `{"name": "Bloom Tender", "oracle_text": "Vivid — {T}: For each color among permanents you control, add one mana of that color.", "type_line": "Creature — Elf Druid", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Bloom Tender", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["vivid - {t}"]}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["color among permanents you control"]}, "body": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "else_body": null}, "timing_restriction": null, "raw": "vivid - {t}: for each color among permanents you control, add one mana of that color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Electromancer", "oracle_text": "Instant and sorcery spells you cast cost {1} less to cast.", "type_line": "Creature — Goblin Wizard", "mana_cost": "{U}{R}", "cmc": 2.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Electromancer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["instant and sorcery", "{1}"], "layer": null}, "raw": "instant and sorcery spells you cast cost {1} less to cast"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Faeburrow Elder", "oracle_text": "Vigilance\nThis creature gets +1/+1 for each color among permanents you control.\n{T}: For each color among permanents you control, add one mana of that color.", "type_line": "Creature — Treefolk Druid", "mana_cost": "{1}{G}{W}", "cmc": 3.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Faeburrow Elder", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "buff_per_color_among", "args": ["this creature", 1, 1, "permanents you control"], "layer": null}, "raw": "this creature gets +1/+1 for each color among permanents you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["color among permanents you control"]}, "body": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "else_body": null}, "timing_restriction": null, "raw": "{t}: for each color among permanents you control, add one mana of that color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func vividManaGame(t *testing.T, dork string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(vividManaRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(17)), nil)
	da, _ := corpus.Get(dork)
	d := addBattlefieldWithAST(gs, 3, dork, 1, 1, da, "creature")
	d.Card.Colors = []string{"G"}
	ea, ok := corpus.Get("Goblin Electromancer")
	if !ok {
		t.Fatal("fixture missing Goblin Electromancer")
	}
	e := addBattlefieldWithAST(gs, 3, "Goblin Electromancer", 2, 2, ea, "creature")
	e.Card.Colors = []string{"U", "R"}
	// An opponent's white permanent adds no colour.
	w := addBattlefield(gs, 1, "Savannah Lions", 2, 1, "creature")
	w.Card.Colors = []string{"W"}
	return gs, d
}

func checkVividPool(t *testing.T, gs *GameState, who string) {
	t.Helper()
	p := EnsureTypedPool(gs.Seats[3])
	if p.G != 1 || p.U != 1 || p.R != 1 || p.W != 0 || p.Any != 0 {
		t.Fatalf("%s should add exactly {G}{U}{R}, pool=%+v", who, *p)
	}
}

func TestVividMana_BloomTenderAddsEachColor(t *testing.T) {
	gs, bt := vividManaGame(t, "Bloom Tender")
	if !TapNonlandManaSource(gs, gs.Seats[3], bt) {
		t.Fatal("Bloom Tender should tap for mana as a free {T} source")
	}
	if len(gs.Stack) != 0 {
		t.Fatalf("a mana ability doesn't use the stack, stack=%d", len(gs.Stack))
	}
	checkVividPool(t, gs, "Bloom Tender")
}

// Sibling (not on the benchmark): Faeburrow Elder's {T} ability.
func TestVividMana_FaeburrowElder(t *testing.T) {
	gs, fe := vividManaGame(t, "Faeburrow Elder")
	if !TapNonlandManaSource(gs, gs.Seats[3], fe) {
		t.Fatal("Faeburrow Elder should tap for mana")
	}
	checkVividPool(t, gs, "Faeburrow Elder")
}
