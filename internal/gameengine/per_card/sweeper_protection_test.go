package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Blasphemous Act's per-card handler wrote 13 into MarkedDamage directly,
// skipping damage prevention: a creature with protection from red died.
// With the handler gone the card's typed Damage effect resolves through the
// damage pipeline. Rows are verbatim export entries; the per-card registry
// is loaded in this package, so this fails while the handler exists.
const sweeperRows = `{"name": "Blasphemous Act", "oracle_text": "This spell costs {1} less to cast for each creature on the battlefield.\nBlasphemous Act deals 13 damage to each creature.", "type_line": "Sorcery", "mana_cost": "{8}{R}", "cmc": 9.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Blasphemous Act", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "this_spell_colored_cost_reduce", "args": ["{1}", "for each creature on the battlefield"], "layer": null}, "raw": "this spell costs {1} less to cast for each creature on the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 13, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 13 damage to each creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pyroclasm", "oracle_text": "Pyroclasm deals 2 damage to each creature.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Pyroclasm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to each creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func sweeperCard(t *testing.T, name string) *gameengine.Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(sweeperRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &gameengine.Card{Name: name, Owner: 0, Types: []string{"sorcery"}, Colors: []string{"R"}, AST: ast}
}

func resolveSweeper(gs *gameengine.GameState, c *gameengine.Card) {
	gameengine.PushStackItem(gs, &gameengine.StackItem{Card: c, Controller: 0, Kind: "spell", Effect: gameengine.CollectSpellEffectOf(c)})
	gameengine.ResolveStackTop(gs)
	gameengine.StateBasedActions(gs)
}

func sweeperGame() (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(702)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	elves := &gameengine.Permanent{Card: &gameengine.Card{Name: "Llanowar Elves", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{"prot:R": 1}, Counters: map[string]int{}}
	wurm := &gameengine.Permanent{Card: &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}, BasePower: 6, BaseToughness: 4},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, elves)
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, wurm)
	return gs, elves, wurm
}

func onField(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestSweeper_BlasphemousActRespectsProtection(t *testing.T) {
	gs, elves, wurm := sweeperGame()
	resolveSweeper(gs, sweeperCard(t, "Blasphemous Act"))
	if !onField(gs, elves) || elves.MarkedDamage != 0 {
		t.Fatalf("protection from red should prevent Blasphemous Act's damage to Llanowar Elves (damage %d)", elves.MarkedDamage)
	}
	if onField(gs, wurm) {
		t.Fatalf("Blasphemous Act should still kill Craw Wurm")
	}
}

// Sibling (not on the benchmark): Pyroclasm, the same "damage to each
// creature" shape, already resolved through the pipeline.
func TestSweeper_PyroclasmRespectsProtection(t *testing.T) {
	gs, elves, wurm := sweeperGame()
	resolveSweeper(gs, sweeperCard(t, "Pyroclasm"))
	if !onField(gs, elves) || elves.MarkedDamage != 0 {
		t.Fatalf("protection from red should prevent Pyroclasm's damage to Llanowar Elves")
	}
	if wurm.MarkedDamage != 2 {
		t.Fatalf("Pyroclasm should deal 2 to Craw Wurm, got %d", wurm.MarkedDamage)
	}
}
