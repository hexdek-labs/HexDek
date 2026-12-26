package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1280: filter lands. The land tapper models only free mana abilities, so
// Graven Cairns ("{T}: Add {C}. {B/R}, {T}: Add {B}{B}, {B}{R}, or {R}{R}.")
// only ever made {C} and Mossfire Valley ("{1}, {T}: Add {R}{G}.") never
// tapped. Rows are verbatim prod ast_dataset.jsonl entries.

func filterGame(t *testing.T, filter string, basic string, spellCost string) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(filterLandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(filter)
	if !ok {
		t.Fatalf("no row for %q", filter)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	add := func(c *gameengine.Card) *gameengine.Permanent {
		c.Owner = 0
		p := &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		return p
	}
	f := add(&gameengine.Card{Name: filter, AST: ast, Types: []string{"land"}, TypeLine: "land"})
	add(&gameengine.Card{Name: basic, Types: []string{"land", strings.ToLower(basic)}, TypeLine: "basic land — " + strings.ToLower(basic)})
	spell := &gameengine.Card{Name: "Spell " + spellCost, Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: spellCost}
	gs.Seats[0].Hand = []*gameengine.Card{spell}
	return gs, f, spell
}

func filtered(gs *gameengine.GameState) bool {
	for _, ev := range gs.EventLog {
		if ev.Kind == "filter_land" {
			return true
		}
	}
	return false
}

func TestFilterLands_GravenCairnsFiltersBlackIntoRed(t *testing.T) {
	gs, cairns, spell := filterGame(t, "Graven Cairns", "Swamp", "{R}{R}")
	runMainPhase(gs, 0, true)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("{R}{R} spell %q stayed in hand with Swamp + Graven Cairns ({B/R},{T}: Add {R}{R})", spell.Name)
	}
	if !cairns.Tapped || !filtered(gs) {
		t.Fatal("Graven Cairns did not filter")
	}
}

func TestFilterLands_MossfireValleyTaps(t *testing.T) {
	gs, valley, spell := filterGame(t, "Mossfire Valley", "Forest", "{R}{G}")
	runMainPhase(gs, 0, true)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("{R}{G} spell %q stayed in hand with Forest + Mossfire Valley ({1},{T}: Add {R}{G})", spell.Name)
	}
	if !valley.Tapped {
		t.Fatal("Mossfire Valley never tapped")
	}
}

func TestFilterLands_NoFilterWhenTheColourIsntNeeded(t *testing.T) {
	// {1}{B}: the Swamp's {B} and Cairns' free {C} pay it; filtering would
	// spend the {B} for nothing the hand needs.
	gs, _, _ := filterGame(t, "Graven Cairns", "Swamp", "{1}{B}")
	runMainPhase(gs, 0, true)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("{1}{B} spell stayed in hand")
	}
	if filtered(gs) {
		t.Fatal("Graven Cairns filtered although its {C} was enough")
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const filterLandRows = `
{"name": "Graven Cairns", "oracle_text": "{T}: Add {C}.\n{B/R}, {T}: Add {B}{B}, {B}{R}, or {R}{R}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Graven Cairns", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b/r}", "generic": 0, "color": ["B", "R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_effect", "args": ["add {b}{b}, {b}{r}, or {r}{r}"], "layer": null}, "timing_restriction": null, "raw": "{b/r}, {t}: add {b}{b}, {b}{r}, or {r}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mossfire Valley", "oracle_text": "{1}, {T}: Add {R}{G}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mossfire Valley", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {r}{g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
