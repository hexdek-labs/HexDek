package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g803: with Rhonas's Monument out, green creature spells cast
// from hand cost {1} less, but Ulrich of the Krallenhorde (a green
// creature) cast from the command zone paid its full 5. The command-zone
// path paid baseCMC + tax raw, skipping every cost modifier. Row is the
// verbatim prod ast_dataset.jsonl entry.
const rhonasMonumentRow = `
{"name": "Rhonas's Monument", "oracle_text": "Green creature spells you cast cost {1} less to cast.\nWhenever you cast a creature spell, target creature you control gets +2/+2 and gains trample until end of turn.", "type_line": "Legendary Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Rhonas's Monument", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["green creature", "{1}"], "layer": null}, "raw": "green creature spells you cast cost {1} less to cast"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a creature spell, target creature you control gets +2/+2 and gains trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func rhonasCommanderGame(t *testing.T) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(rhonasMonumentRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Rhonas's Monument")
	gs := newCommanderGame(t, 4, "A", "B", "Ulrich of the Krallenhorde", "D")
	cmdr := gs.Seats[2].CommandZone[0]
	cmdr.Colors = []string{"R", "G"}
	cmdr.Types = []string{"legendary", "creature", "human", "werewolf"}
	mon := addBattlefield(gs, 2, "Rhonas's Monument", 0, 0, "legendary", "artifact")
	mon.Card.AST = ast
	gs.Active = 2
	gs.Seats[2].ManaPool = 10
	return gs
}

func TestRhonasMonument_ReducesACommanderCastFromTheCommandZone(t *testing.T) {
	gs := rhonasCommanderGame(t)
	if err := CastCommanderFromCommandZone(gs, 2, "Ulrich of the Krallenhorde", 5); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	if got := 10 - gs.Seats[2].ManaPool; got != 4 {
		t.Fatalf("paid %d for a 5-mana green commander with Rhonas's Monument out, want 4", got)
	}
}

func TestRhonasMonument_CommanderTaxStillApplies(t *testing.T) {
	gs := rhonasCommanderGame(t)
	gs.Seats[2].CommanderCastCounts["Ulrich of the Krallenhorde"] = 1
	if err := CastCommanderFromCommandZone(gs, 2, "Ulrich of the Krallenhorde", 5); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	if got := 10 - gs.Seats[2].ManaPool; got != 6 {
		t.Fatalf("paid %d for the second cast (5 + 2 tax - 1), want 6", got)
	}
}

// A non-green commander gets no reduction from the Monument.
func TestRhonasMonument_DoesNotReduceAnotherSeatsCommander(t *testing.T) {
	gs := rhonasCommanderGame(t)
	gs.Seats[1].ManaPool = 10
	if err := CastCommanderFromCommandZone(gs, 1, "B", 5); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	if got := 10 - gs.Seats[1].ManaPool; got != 5 {
		t.Fatalf("seat 1 paid %d, want 5 (the Monument is seat 2's)", got)
	}
}
