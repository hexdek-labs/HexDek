package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// A leveler's banded mana ability is an ability only while the creature is
// in that band (CR 711.2a). Since mana creatures are tapped for mana, a
// level-0 Joraga Treespeaker made {G}{G} from its "LEVEL 1-4 {T}: Add
// {G}{G}". Row is the verbatim prod ast_dataset.jsonl entry.
func TestLevelerBandMana_JoragaNeedsALevel(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(levelerBandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Joraga Treespeaker")
	for _, tc := range []struct {
		level int
		want  bool
	}{{0, false}, {1, true}} {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
		gs.Active, gs.Turn = 0, 3
		gs.Phase, gs.Step = "main", "precombat_main"
		for i, s := range gs.Seats {
			s.Hat = &hat.GreedyHat{}
			s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
		}
		j := &gameengine.Permanent{Card: &gameengine.Card{Name: "Joraga Treespeaker", AST: ast, Owner: 0, Types: []string{"creature", "elf", "druid"}, BasePower: 1, BaseToughness: 1},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"level": tc.level}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, j)
		spell := &gameengine.Card{Name: "Green Two-Drop", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{G}{G}"}
		gs.Seats[0].Hand = []*gameengine.Card{spell}
		runMainPhase(gs, 0, true)
		cast := len(gs.Seats[0].Hand) == 0
		if cast != tc.want || j.Tapped != tc.want {
			t.Errorf("level %d: Joraga tapped=%v, {G}{G} spell cast=%v; want %v (its {T}: Add {G}{G} is LEVEL 1-4)", tc.level, j.Tapped, cast, tc.want)
		}
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const levelerBandRows = `
{"name": "Joraga Treespeaker", "oracle_text": "Level up {1}{G} ({1}{G}: Put a level counter on this. Level up only as a sorcery.)\nLEVEL 1-4\n1/2\n{T}: Add {G}{G}.\nLEVEL 5+\n1/4\nElves you control have \"{T}: Add {G}{G}.\"", "type_line": "Creature — Elf Druid", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Joraga Treespeaker", "abilities": [{"__ast_type__": "Keyword", "name": "level up", "args": ["{1}{g}"], "raw": "level up {1}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "class_level_band", "args": [1, 4], "layer": null}, "raw": "level 1-4"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "becomes_pt", "args": [1, 2], "layer": "7b"}], "layer": null}, "raw": "1/2"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "class_level_band", "args": [5, null], "layer": null}, "raw": "level 5+"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "becomes_pt", "args": [1, 4], "layer": "7b"}], "layer": null}, "raw": "1/4"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["elves you control have \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "elves you control have \"{t}: add {g}{g}.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
