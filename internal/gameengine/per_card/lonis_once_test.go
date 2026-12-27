package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Lonis, Cryptozoologist was registered twice on enters events
// (nonland_permanent_etb here and permanent_etb in
// investigate_consumers_r60.go): one nontoken creature entering made two
// Clues. 4 seats; verbatim prod row.

func lonisOnceClues(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if isClueCard(p.Card) {
			n++
		}
	}
	return n
}

func TestLonisOnce_OneCluePerCreature(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lonisOnceRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Lonis, Cryptozoologist")
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	lonis := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Lonis, Cryptozoologist", Owner: 0, AST: ast, Types: []string{"legendary", "creature", "snake", "elf", "scout"}, BasePower: 1, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, lonis)
	enter := func(seat int) {
		p := &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: seat, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{},
		}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		gameengine.FirePermanentETBTriggers(gs, p)
		gameengine.DrainStack(gs)
	}
	enter(0)
	if got := lonisOnceClues(gs, 0); got != 1 {
		t.Fatalf("one creature entering made %d Clues, want 1", got)
	}
	enter(2) // an opponent's creature: no investigate
	if got := lonisOnceClues(gs, 0); got != 1 {
		t.Errorf("an opponent's creature entering changed the Clue count to %d", got)
	}
	enter(0)
	if got := lonisOnceClues(gs, 0); got != 2 {
		t.Errorf("a second creature brought the Clue count to %d, want 2", got)
	}
}

const lonisOnceRows = `
{"name": "Lonis, Cryptozoologist", "oracle_text": "Whenever another nontoken creature you control enters, investigate.\n{T}, Sacrifice X Clues: Target opponent reveals the top X cards of their library. You may put a nonland permanent card with mana value X or less from among them onto the battlefield under your control. That player puts the rest on the bottom of their library in a random order.", "type_line": "Legendary Creature — Snake Elf Scout", "mana_cost": "{G}{U}", "cmc": 2.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Lonis, Cryptozoologist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another nontoken creature you control enters, investigate"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "clues", "quantifier": "one", "count": "x", "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target opponent reveals the top x cards of their library"], "layer": null}, "timing_restriction": null, "raw": "{t}, sacrifice x clues: target opponent reveals the top x cards of their library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may put a nonland permanent card with mana value x or less from among them onto the battlefield under your control"], "layer": null}], "layer": null}, "raw": "you may put a nonland permanent card with mana value x or less from among them onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player puts the rest on the bottom of their library in a random order"], "layer": null}], "layer": null}, "raw": "that player puts the rest on the bottom of their library in a random order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
