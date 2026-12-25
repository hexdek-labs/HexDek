package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Prod invariant, 31 hits since Dec 19 (Krenko goblins, Marrow-Gnawer
// rats, human soldiers, mutants): "ZoneConservation: InstanceID ...
// (creature token goblin Token) is minted and not ceased but is absent
// from every zone". Reproduced with the prod decks (Krenko, Mob Boss vs
// Intruder Alarm): one resolution creates hundreds of tokens, each
// entering token triggers Intruder Alarm, the per-turn trigger cap ends
// the game as a loop draw MID-LOOP, CheckEnd removes every seat from the
// game (HandleSeatElimination ceases what is on the battlefield then),
// and the loop keeps appending freshly minted tokens to the departed
// controller's battlefield, which the census skips. Row is the verbatim
// prod ast_dataset.jsonl entry.
const zcLeftSeatRow = `{"name": "Intruder Alarm", "oracle_text": "Creatures don't untap during their controllers' untap steps.\nWhenever a creature enters, untap all creatures.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Intruder Alarm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_untap", "args": [], "layer": null}, "raw": "creatures don't untap during their controllers' untap steps"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_etb_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature enters, untap all creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestZoneConservation_TokensMintedAfterControllerLeftMidResolution(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(zcLeftSeatRow))
	if err != nil {
		t.Fatal(err)
	}
	alarmAST, ok := c.Get("Intruder Alarm")
	if !ok {
		t.Fatal("fixture missing Intruder Alarm")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Flags["instanceid_strict_census"] = 1
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	krenko := &Card{Name: "Krenko, Mob Boss", Owner: 0, Types: []string{"legendary", "creature", "goblin"}, BasePower: 3, BaseToughness: 3}
	MintOGInstanceID(gs, krenko)
	kp := &Permanent{Card: krenko, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, kp)
	alarm := &Card{Name: "Intruder Alarm", Owner: 1, Types: []string{"enchantment"}, AST: alarmAST}
	MintOGInstanceID(gs, alarm)
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &Permanent{Card: alarm, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	if err := checkZoneConservation(gs); err != nil {
		t.Fatalf("census before: %v", err)
	}

	// A small trigger cap stands in for the hundreds of Intruder Alarm
	// triggers a real Krenko activation queues.
	gs.Flags["_rollout_trigger_cap"] = 5
	pt := [2]int{1, 1}
	ResolveEffect(gs, kp, &gameast.CreateToken{
		Count: gameast.NumberOrRef{IsInt: true, Int: 12},
		PT:    &pt,
		Types: []string{"goblin"},
		Color: []string{"R"},
	})
	gs.CheckEnd()
	if !SeatHasLeftGame(gs, 0) {
		t.Fatal("setup: the loop-draw end did not remove seat 0 from the game")
	}
	if err := checkZoneConservation(gs); err != nil {
		t.Fatalf("census after: %v", err)
	}
}

func TestZoneConservation_TreasureForDepartedSeatIsNotMinted(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Flags["instanceid_strict_census"] = 1
	gs.Seats[2].Lost = true
	HandleSeatElimination(gs, 2)
	CreateTreasureToken(gs, 2)
	if err := checkZoneConservation(gs); err != nil {
		t.Fatalf("census after a Treasure for a departed seat: %v", err)
	}
}
