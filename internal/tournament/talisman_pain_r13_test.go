package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r13: a Talisman that pays a coloured pip in a real main phase deals
// its 1 damage to its controller. Row is verbatim prod ast_dataset.jsonl.
func TestTalisman_MainPhaseColoredSpendDealsDamage(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(talismanHierarchyRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Talisman of Hierarchy")
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Life = 40
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	add := func(c *gameengine.Card) {
		c.Owner = 0
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{Card: c, Controller: 0, Owner: 0,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	add(&gameengine.Card{Name: "Talisman of Hierarchy", AST: ast, Types: []string{"artifact"}, TypeLine: "Artifact"})
	add(&gameengine.Card{Name: "Swamp", Types: []string{"land", "swamp"}, TypeLine: "basic land — swamp"})
	gs.Seats[0].Hand = []*gameengine.Card{{Name: "Double Black", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{B}{B}"}}
	runMainPhase(gs, 0, true)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("{B}{B} spell stayed in hand with Swamp + Talisman of Hierarchy")
	}
	gameengine.ReleaseSpeculativeMana(gs) // the step ends; spent pain is due
	if gs.Seats[0].Life != 39 {
		t.Fatalf("life %d, want 39 (Talisman's {B} deals 1 damage)", gs.Seats[0].Life)
	}
}

const talismanHierarchyRow = `
{"name": "Talisman of Hierarchy", "oracle_text": "{T}: Add {C}.\n{T}: Add {W} or {B}. This artifact deals 1 damage to you.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Talisman of Hierarchy", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {b}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "painland_tail", "args": [], "layer": null}, "raw": "this artifact deals 1 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
