package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r15 g1401 / g1405: the pilot floats its mana base in upkeep
// (tapAllManaSources) and spends nothing. The filter land (Shadowblood
// Ridge, Mossfire Valley) and the land that paid its {1} must come back
// untapped when the pool empties, like every other unspent float; on main
// the filter land and (for a {C} payer) its payer stayed tapped all turn,
// so the player couldn't cast spells it had lands for. 4 seats; rows are
// verbatim prod ast_dataset.jsonl.

func filterFloatGame(t *testing.T, lands map[string][]string, hand ...*gameengine.Card) (*gameengine.GameState, map[string]*gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(filterFloatRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(15)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 5
	gs.Phase, gs.Step = "beginning", "upkeep"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	out := map[string]*gameengine.Permanent{}
	for name, types := range lands {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, TypeLine: "Land"},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		out[name] = p
	}
	for _, h := range hand {
		h.Owner = 0
	}
	gs.Seats[0].Hand = hand
	return gs, out
}

func filterFloatUnspent(t *testing.T, gs *gameengine.GameState, lands map[string]*gameengine.Permanent) {
	t.Helper()
	seat := gs.Seats[0]
	tapAllManaSources(gs, seat)
	tapped := 0
	for _, p := range lands {
		if p.Tapped {
			tapped++
		}
	}
	if tapped == 0 {
		t.Fatal("setup: the upkeep float tapped nothing")
	}
	gameengine.DrainAllPools(gs, "beginning", "upkeep")
	for name, p := range lands {
		if p.Tapped {
			t.Errorf("%s stayed tapped after its floated mana went unspent", name)
		}
	}
}

func filterFloatSpell(cost string) *gameengine.Card {
	return &gameengine.Card{Name: "Two-Colour Spell", Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: 2, ManaCostString: cost}
}

func TestFilterLandFloat_ShadowbloodRidgeAndPayerUntap(t *testing.T) {
	gs, lands := filterFloatGame(t, map[string][]string{
		"Shadowblood Ridge": {"land"},
		"Overgrown Tomb":    {"land", "swamp", "forest"},
	}, filterFloatSpell("{B}{R}"))
	filterFloatUnspent(t, gs, lands)
}

func TestFilterLandFloat_MossfireValleyAndColorlessPayerUntap(t *testing.T) {
	gs, lands := filterFloatGame(t, map[string][]string{
		"Mossfire Valley": {"land"},
		"Kessig Wolf Run": {"land"},
	}, filterFloatSpell("{R}{G}"))
	filterFloatUnspent(t, gs, lands)
}

const filterFloatRows = `
{"name": "Shadowblood Ridge", "oracle_text": "{1}, {T}: Add {B}{R}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Shadowblood Ridge", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {b}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mossfire Valley", "oracle_text": "{1}, {T}: Add {R}{G}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mossfire Valley", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {r}{g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Overgrown Tomb", "oracle_text": "({T}: Add {B} or {G}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped.", "type_line": "Land — Swamp Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Overgrown Tomb", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay 2 life"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may pay 2 life. if you don't, it enters tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kessig Wolf Run", "oracle_text": "{T}: Add {C}.\n{X}{R}{G}, {T}: Target creature gets +X/+0 and gains trample until end of turn.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Kessig Wolf Run", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{x}{r}{g}, {t}: target creature gets +x/+0 and gains trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
