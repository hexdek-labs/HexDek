package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r20 g1903 #223-#237 (and four later activations): Solphim, Mayhem
// Dominus's "{1}{R/P}{R/P}, Discard two cards" was paid with Mountain (R),
// City of Brass (U) and Glimmervoid (G) and no life. Each Phyrexian pip is
// paid with mana of its colour or 2 life (CR 107.4f). Verbatim prod row,
// 4 seats.
func TestPhyrexianActivationCost(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(phyrexianActivationRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Solphim, Mayhem Dominus")
	cases := []struct {
		name     string
		pool     map[string]int
		life     int
		wantOK   bool
		wantLife int
		wantLeft int
	}{
		// One R for one pip, 2 life for the other, {1} from U or G.
		{"one red", map[string]int{"R": 1, "U": 1, "G": 1}, 37, true, 35, 1},
		// No red: both pips cost life; {1} from any.
		{"no red", map[string]int{"U": 1, "G": 2}, 20, true, 16, 2},
		// Two red: no life paid.
		{"two red", map[string]int{"R": 2, "U": 1}, 20, true, 20, 0},
		// No red and 3 life: paying 4 life is impossible.
		{"no red, low life", map[string]int{"U": 1, "G": 2}, 3, false, 3, 3},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(20)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 3, 15, "main", "precombat_main"
		gs.Seats[3].Life = tc.life
		p := &Permanent{Card: &Card{Name: "Solphim, Mayhem Dominus", AST: ast, Owner: 3, Types: []string{"legendary", "creature"}, BasePower: 5, BaseToughness: 5},
			Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, p)
		gs.Seats[3].Hand = append(gs.Seats[3].Hand, &Card{Name: "A", Owner: 3}, &Card{Name: "B", Owner: 3})
		for c, n := range tc.pool {
			AddMana(gs, gs.Seats[3], c, n, "probe")
		}
		err := ActivateAbility(gs, 3, p, 1, nil)
		if (err == nil) != tc.wantOK {
			t.Errorf("%s: activation ok=%v (%v), want %v", tc.name, err == nil, err, tc.wantOK)
			continue
		}
		if got := gs.Seats[3].Life; got != tc.wantLife {
			t.Errorf("%s: life %d, want %d", tc.name, got, tc.wantLife)
		}
		if got := EnsureTypedPool(gs.Seats[3]).Total(); got != tc.wantLeft {
			t.Errorf("%s: %d mana left in the pool, want %d", tc.name, got, tc.wantLeft)
		}
	}
}

const phyrexianActivationRows = `{"name": "Solphim, Mayhem Dominus", "oracle_text": "If a source you control would deal noncombat damage to an opponent or a permanent an opponent controls, it deals double that damage to that player or permanent instead.\n{1}{R/P}{R/P}, Discard two cards: Put an indestructible counter on Solphim. ({R/P} can be paid with either {R} or 2 life.)", "type_line": "Legendary Creature — Phyrexian Horror", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Solphim, Mayhem Dominus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a source you control would deal noncombat damage to an opponent or a permanent an opponent controls", "it deals double that damage to that player or permanent instead"], "layer": null}, "raw": "if a source you control would deal noncombat damage to an opponent or a permanent an opponent controls, it deals double that damage to that player or permanent instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r/p}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": true, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r/p}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": true, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": 2, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "indestructible", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{r/p}{r/p}, discard two cards: put an indestructible counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
