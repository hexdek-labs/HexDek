package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r13 (g1204, g1206): bounce lands made one mana. Azorius Chancery +
// Plains is three mana ({W}{U} + {W}); a three-mana spell must be cast
// from them in a real main phase. Row is verbatim prod ast_dataset.jsonl.

func TestBounceLand_MainPhaseCastsThreeDropFromChanceryAndPlains(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(chanceryRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Azorius Chancery")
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
	add(&gameengine.Card{Name: "Azorius Chancery", AST: ast, Types: []string{"land"}, TypeLine: "land"})
	add(&gameengine.Card{Name: "Plains", Types: []string{"land", "plains"}, TypeLine: "basic land — plains"})
	spell := &gameengine.Card{Name: "Three Drop", Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3, CMC: 3, ManaCostString: "{1}{W}{U}"}
	gs.Seats[0].Hand = []*gameengine.Card{spell}
	runMainPhase(gs, 0, true)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("{1}{W}{U} spell stayed in hand with Azorius Chancery ({W}{U}) + Plains")
	}
}

const chanceryRow = `
{"name": "Azorius Chancery", "oracle_text": "This land enters tapped.\nWhen this land enters, return a land you control to its owner's hand.\n{T}: Add {W}{U}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Azorius Chancery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, return a land you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
