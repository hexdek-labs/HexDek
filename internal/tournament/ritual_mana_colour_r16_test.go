package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	_ "github.com/hexdek/hexdek/internal/gameengine/per_card"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r16 g1506: Dark Ritual's per_card handler added its {B}{B}{B} as
// mana of ANY colour (ManaPool += 3), so Consider's {U} was paid with
// black. A real main phase in a 4-seat game: a Swamp, Dark Ritual and
// Consider; Consider must stay in hand. Rows are verbatim prod
// ast_dataset.jsonl.

func TestRitualMana_DarkRitualCantPayConsider(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ritualManaRows)))
	if err != nil {
		t.Fatal(err)
	}
	ritualAST, _ := corpus.Get("Dark Ritual")
	considerAST, _ := corpus.Get("Consider")
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(16)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 5
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Swamp", Owner: 0, Types: []string{"basic", "land", "swamp"}, TypeLine: "Basic Land — Swamp"},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	ritual := &gameengine.Card{Name: "Dark Ritual", AST: ritualAST, Owner: 0, Types: []string{"instant"}, TypeLine: "Instant", CMC: 1, ManaCostString: "{B}", Colors: []string{"B"}}
	consider := &gameengine.Card{Name: "Consider", AST: considerAST, Owner: 0, Types: []string{"instant"}, TypeLine: "Instant", CMC: 1, ManaCostString: "{U}", Colors: []string{"U"}}
	gs.Seats[0].Hand = []*gameengine.Card{ritual, consider}
	runMainPhase(gs, 0, true)
	ritualCast := true
	for _, c := range gs.Seats[0].Hand {
		if c == ritual {
			ritualCast = false
		}
	}
	if !ritualCast {
		t.Fatal("setup: Dark Ritual wasn't cast")
	}
	for _, c := range gs.Seats[0].Hand {
		if c == consider {
			return
		}
	}
	t.Fatal("Consider ({U}) was cast with Dark Ritual's black mana")
}

const ritualManaRows = `
{"name": "Consider", "oracle_text": "Surveil 1. (Look at the top card of your library. You may put it into your graveyard.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Consider", "abilities": [{"__ast_type__": "Keyword", "name": "surveil", "args": ["1"], "raw": "surveil 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dark Ritual", "oracle_text": "Add {B}{B}{B}.", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Dark Ritual", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "layer": null}, "raw": "add {b}{b}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
