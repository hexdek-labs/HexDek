package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The Baldur's Gate lands' "As this land enters, choose a color other than
// X" parsed to an unhandled `choose` node: a parser_gap on every entry and
// no recorded colour. Row is verbatim prod ast_dataset.jsonl (2026-10-16).
const manorGateRow = `
{"name": "Manor Gate", "oracle_text": "This land enters tapped.\nAs this land enters, choose a color other than green.\n{T}: Add {G} or one mana of the chosen color.", "type_line": "Land — Gate", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Manor Gate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["color"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, choose a color other than green"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {g} or one mana of the chosen color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestChooseColor_ManorGateNamesDemandedNonGreenColor(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(manorGateRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Manor Gate")
	gs := newFixtureGame(t)
	// Green is the most demanded colour, blue second: the gate must pick
	// blue because it already makes green ("other than green").
	for i := 0; i < 5; i++ {
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "G spell", ManaCostString: "{G}{G}"})
	}
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "U spell", ManaCostString: "{1}{U}{U}"},
		&Card{Name: "R spell", ManaCostString: "{R}"})
	gate := &Permanent{Card: &Card{Name: "Manor Gate", AST: ast, Types: []string{"land"}, Owner: 0},
		Controller: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, gate)
	FirePermanentETBTriggers(gs, gate)
	DrainStack(gs)
	if gate.ChosenColor != "U" {
		t.Errorf("Manor Gate chose %q, want U (most-demanded colour other than green)", gate.ChosenColor)
	}
	if n := gate.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestChooseColorForSeat_FallbackAndExclusion(t *testing.T) {
	gs := newFixtureGame(t)
	if got := ChooseColorForSeat(gs, 0, "W"); got != "U" {
		t.Errorf("no demand, exclude W: got %q, want U (first non-excluded)", got)
	}
	gs.Seats[0].Hand = []*Card{{ManaCostString: "{B}{B}{B}"}}
	if got := ChooseColorForSeat(gs, 0, ""); got != "B" {
		t.Errorf("black demand: got %q, want B", got)
	}
	if got := ChooseColorForSeat(gs, 0, "B"); got == "B" {
		t.Errorf("excluded colour must never be chosen")
	}
}
