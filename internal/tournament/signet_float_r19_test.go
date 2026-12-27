package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r19 (g1801/g1802/g1803/g1805): the pilot floats its mana base in
// upkeep (tapAllManaSources) and spends nothing. A Signet ("{1}, {T}: Add
// {G}{U}") consumes the {1}, so its tap was never recorded as undoable:
// when the pool emptied the Signet AND the land that paid its {1} stayed
// tapped through the main phase, delaying commanders and holding Harrow
// back four turns. Same shape as the filter-land float (#1805). 4 seats;
// rows are verbatim prod ast_dataset.jsonl.
func signetFloatUnspent(t *testing.T, names ...string) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(signetFloatRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(19)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 5
	gs.Phase, gs.Step = "beginning", "upkeep"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	seat := gs.Seats[0]
	seat.Hand = []*gameengine.Card{{Name: "Two-Colour Spell", Owner: 0, Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: 3, ManaCostString: "{1}{G}{U}"}}
	var perms []*gameengine.Permanent
	for _, name := range names {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		types, tl := []string{"artifact"}, "Artifact"
		switch name {
		case "Island":
			types, tl = []string{"basic", "land", "island"}, "Basic Land — Island"
		case "Forest":
			types, tl = []string{"basic", "land", "forest"}, "Basic Land — Forest"
		}
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, TypeLine: tl, CMC: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		seat.Battlefield = append(seat.Battlefield, p)
		perms = append(perms, p)
	}
	tapAllManaSources(gs, seat)
	for _, p := range perms {
		if !p.Tapped {
			t.Fatalf("setup: the upkeep float left %s untapped", p.Card.Name)
		}
	}
	gameengine.DrainAllPools(gs, "beginning", "upkeep")
	for _, p := range perms {
		if p.Tapped {
			t.Errorf("%s stayed tapped after its floated mana went unspent", p.Card.Name)
		}
	}
	if pool := gameengine.EnsureTypedPool(seat); pool.Total() != 0 {
		t.Errorf("pool not empty after the drain: %d", pool.Total())
	}
}

// Forest pays Izzet Signet's {1}: the Signet makes no {G} back.
func TestSignetFloatR19_SignetAndPayingLandUntap(t *testing.T) {
	signetFloatUnspent(t, "Forest", "Izzet Signet")
}

// A second Signet paid from the first one's mana unwinds too.
func TestSignetFloatR19_ChainedSignetsUntap(t *testing.T) {
	signetFloatUnspent(t, "Island", "Simic Signet", "Izzet Signet")
}

const signetFloatRows = `
{"name": "Izzet Signet", "oracle_text": "{1}, {T}: Add {U}{R}.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Izzet Signet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {u}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Simic Signet", "oracle_text": "{1}, {T}: Add {G}{U}.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Simic Signet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {g}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Island", "oracle_text": "({T}: Add {U}.)", "type_line": "Basic Land — Island", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Island", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forest", "oracle_text": "({T}: Add {G}.)", "type_line": "Basic Land — Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forest", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
