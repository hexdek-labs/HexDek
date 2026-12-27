package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1716 / #1642: the orphan sweep ceased a card that was in transit, and
// the card then landed in a zone ceased (prod: a Plains "ceased on turn 49
// (combat/combat_damage) by the orphan sweep (card in no zone); no zone
// move recorded", then present on the battlefield). Reproduced in a real
// 4-seat game (Finneas / Ral / Edgar Markov / Ayula, seed 1431): Buster
// Sword cast Planar Engineering free in the combat damage step after a
// lethal hit. Its search took four basics out of the library and put them
// onto the battlefield one at a time; the first land's entry ran the
// state-based check that eliminated the dead player, whose orphan sweep
// ceased the three basics still in flight. Verbatim prod rows, 4 seats.
func TestOrphanSweepWaitsForInFlightSearch(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(orphanSweepHoldRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(name string) *Card {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		return &Card{Name: name, AST: ast, Owner: 3}
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1431)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 3, 57, "main", "precombat_main"
	for i := 0; i < 4; i++ {
		for j := 0; j < 3; j++ {
			c := &Card{Name: "Filler", Owner: i, Types: []string{"artifact"}}
			MintOGInstanceID(gs, c)
			gs.Seats[i].Library = append(gs.Seats[i].Library, c)
		}
	}
	add := func(c *Card, types ...string) *Permanent {
		c.Types = types
		MintOGInstanceID(gs, c)
		p := &Permanent{Card: c, Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, p)
		return p
	}
	add(get("Icetill Explorer"), "creature")
	add(get("Plains"), "land", "basic", "plains")
	add(get("Plains"), "land", "basic", "plains")
	var basics []*Card
	for i := 0; i < 4; i++ {
		c := get("Forest")
		c.Types = []string{"land", "basic", "forest"}
		MintOGInstanceID(gs, c)
		basics = append(basics, c)
		gs.Seats[3].Library = append(gs.Seats[3].Library, c)
	}
	spell := get("Planar Engineering")
	spell.Types = []string{"sorcery"}
	spell.ManaCostString = "{3}{G}"
	spell.CMC = 4
	MintOGInstanceID(gs, spell)
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, spell)
	AddMana(gs, gs.Seats[3], "G", 4, "probe")
	// Seat 1 took lethal combat damage; the state-based check hasn't run.
	gs.Seats[1].Life = -53

	if err := CastSpell(gs, 3, spell, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	onBattlefield := 0
	for _, c := range basics {
		for _, p := range gs.Seats[3].Battlefield {
			if p.Card == c {
				onBattlefield++
			}
		}
	}
	if onBattlefield == 0 {
		t.Fatalf("Planar Engineering put no Forest onto the battlefield")
	}
	if !gs.Seats[1].LeftGame {
		t.Fatalf("seat 1 at -53 life was not eliminated during the resolution")
	}
	if err := checkZoneConservationByInstanceID(gs); err != nil {
		t.Fatalf("zone conservation after the search: %v", err)
	}
}

// A sweep requested while an operation is in progress runs when it ends,
// and still ceases a card that really is in no zone.
func TestOrphanSweepDeferredUnderHold(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(2)), nil)
	inFlight := &Card{Name: "Forest", Owner: 2, Types: []string{"land"}}
	lost := &Card{Name: "Island", Owner: 2, Types: []string{"land"}}
	MintOGInstanceID(gs, inFlight)
	MintOGInstanceID(gs, lost)
	beginSweepHold(gs)
	if n := SweepOrphanedInstanceIDs(gs); n != 0 {
		t.Fatalf("sweep under a hold ceased %d IDs", n)
	}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, &Permanent{Card: inFlight, Controller: 2, Owner: 2, Counters: map[string]int{}, Flags: map[string]int{}})
	endSweepHold(gs)
	if _, ceased := gs.CeasedInstanceIDs[inFlight.InstanceID]; ceased {
		t.Errorf("the card that landed was ceased")
	}
	if _, ceased := gs.CeasedInstanceIDs[lost.InstanceID]; !ceased {
		t.Errorf("the deferred sweep did not cease the card in no zone")
	}
}

const orphanSweepHoldRows = `{"name": "Planar Engineering", "oracle_text": "Sacrifice two lands. Search your library for four basic land cards, put them onto the battlefield tapped, then shuffle.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Planar Engineering", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "self"}], "layer": null}, "raw": "sacrifice two lands"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for four basic land cards, put them onto the battlefield tapped, then shuffle"], "layer": null}], "layer": null}, "raw": "search your library for four basic land cards, put them onto the battlefield tapped, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Icetill Explorer", "oracle_text": "You may play an additional land on each of your turns.\nYou may play lands from your graveyard.\nLandfall — Whenever a land you control enters, mill a card.", "type_line": "Creature — Insect Scout", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Icetill Explorer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_per_turn", "args": [1], "layer": null}], "layer": null}, "raw": "you may play an additional land on each of your turns"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_lands_from_zone", "args": ["graveyard"], "layer": null}, "raw": "you may play lands from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Mill", "kind": "mill", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, mill a card"}], "layer": null}, "raw": "landfall - whenever a land you control enters, mill a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forest", "oracle_text": "({T}: Add {G}.)", "type_line": "Basic Land — Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forest", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Plains", "oracle_text": "({T}: Add {W}.)", "type_line": "Basic Land — Plains", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Plains", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
