package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "{2}, {T}: Add {B} for each Swamp you control." Cabal Coffers' per-card
// handler refused to run once the engine had tapped it for the cost, and
// the generic count read printed types only, so Urborg's Swamps didn't
// count. Runs with the per-card registry loaded; rows are verbatim.
const coffersRows = `{"name": "Cabal Coffers", "oracle_text": "{2}, {T}: Add {B} for each Swamp you control.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Cabal Coffers", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{B}", "swamp you control"], "layer": null}, "timing_restriction": null, "raw": "{2}, {t}: add {b} for each swamp you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urborg, Tomb of Yawgmoth", "oracle_text": "Each land is a Swamp in addition to its other land types.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urborg, Tomb of Yawgmoth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land is a swamp in addition to its other land types"], "layer": null}, "raw": "each land is a swamp in addition to its other land types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Magus of the Coffers", "oracle_text": "{2}, {T}: Add {B} for each Swamp you control.", "type_line": "Creature — Human Wizard", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Magus of the Coffers", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{B}", "swamp you control"], "layer": null}, "timing_restriction": null, "raw": "{2}, {t}: add {b} for each swamp you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func coffersGame(t *testing.T, source string, srcTypes ...string) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(coffersRows))
	if err != nil {
		t.Fatal(err)
	}
	mk := func(name string, types ...string) *gameengine.Permanent {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("fixture missing %q", name)
		}
		gs := (*gameengine.GameState)(nil)
		_ = gs
		return &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: 1, Types: types, AST: ast},
			Controller: 1, Owner: 1, Flags: map[string]int{}, Counters: map[string]int{}}
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(33)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	add := func(p *gameengine.Permanent) *gameengine.Permanent {
		p.Timestamp = gs.NextTimestamp()
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
		gameengine.RegisterContinuousEffectsForPermanent(gs, p)
		return p
	}
	src := add(mk(source, srcTypes...))
	add(mk("Urborg, Tomb of Yawgmoth", "legendary", "land"))
	for i := 0; i < 2; i++ {
		add(&gameengine.Permanent{Card: &gameengine.Card{Name: "Swamp", Owner: 1, Types: []string{"basic", "land", "swamp"}, TypeLine: "Basic Land — Swamp"},
			Controller: 1, Owner: 1, Flags: map[string]int{}, Counters: map[string]int{}})
	}
	gs.InvalidateCharacteristicsCache()
	gameengine.AddMana(gs, gs.Seats[1], "C", 2, "probe")
	return gs, src
}

func TestCoffers_CountsUrborgSwamps(t *testing.T) {
	gs, coffers := coffersGame(t, "Cabal Coffers", "land")
	if err := gameengine.ActivateAbility(gs, 1, coffers, 0, nil); err != nil {
		t.Fatalf("activate Cabal Coffers: %v", err)
	}
	// Two Swamps, Urborg and Coffers itself are Swamps: four {B}.
	if got := gameengine.EnsureTypedPool(gs.Seats[1]).B; got != 4 {
		t.Fatalf("Cabal Coffers with Urborg and two Swamps should add {B}x4, B=%d", got)
	}
}

// Sibling (not on the benchmark): Magus of the Coffers.
func TestCoffers_MagusOfTheCoffers(t *testing.T) {
	gs, magus := coffersGame(t, "Magus of the Coffers", "creature")
	if err := gameengine.ActivateAbility(gs, 1, magus, 0, nil); err != nil {
		t.Fatalf("activate Magus of the Coffers: %v", err)
	}
	// Two Swamps and Urborg (the Magus is a creature, not a land).
	if got := gameengine.EnsureTypedPool(gs.Seats[1]).B; got != 3 {
		t.Fatalf("Magus of the Coffers should add {B}x3, B=%d", got)
	}
}
