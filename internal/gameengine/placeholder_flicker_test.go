package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Exile target creature. Return that card to the battlefield under its
// owner's control at the beginning of the next end step." The exporter
// wrote these spells as a lone <per-card:…> / <long-tail:…> placeholder
// with no handler: they resolved, did nothing and logged nothing (lane 28
// corpus probe, #1847). astload placeholder_flicker.go rebuilds them on the
// existing delayed-flicker part. 4 seats; verbatim prod ast_dataset.jsonl.

func placeholderFlickerCast(t *testing.T, name string, types []string, setup func(gs *GameState)) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderFlickerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	if setup != nil {
		setup(gs)
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: types, CMC: 2}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 6, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs
}

func flickerCardOnBattlefield(gs *GameState, seat int, c *Card) *Permanent {
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == c {
			return p
		}
	}
	return nil
}

func flickerCardInExile(gs *GameState, seat int, c *Card) bool {
	for _, e := range gs.Seats[seat].Exile {
		if e == c {
			return true
		}
	}
	return false
}

func TestPlaceholderFlicker_ExileNowReturnAtEndStep(t *testing.T) {
	cases := []struct {
		name  string
		types []string
		seat  int // where the creature sits (its owner)
	}{
		{"Turn to Mist", []string{"instant"}, 2},
		{"Voidwalk", []string{"sorcery"}, 3},
		{"Eerie Interlude", []string{"instant"}, 0},
		{"Ghostway", []string{"instant"}, 0},
		{"Teferi's Time Twist", []string{"instant"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bear *Permanent
			gs := placeholderFlickerCast(t, tc.name, tc.types, func(gs *GameState) {
				bear = addBattlefield(gs, tc.seat, "Grizzly Bears", 2, 2, "creature")
			})
			if flickerCardOnBattlefield(gs, tc.seat, bear.Card) != nil {
				t.Fatalf("%s left the creature on the battlefield", tc.name)
			}
			if !flickerCardInExile(gs, tc.seat, bear.Card) {
				t.Fatalf("%s did not exile the creature", tc.name)
			}
			FireDelayedTriggers(gs, "ending", "end")
			back := flickerCardOnBattlefield(gs, tc.seat, bear.Card)
			if back == nil {
				t.Fatalf("%s: the creature did not return at the next end step", tc.name)
			}
			if back == bear {
				t.Errorf("%s: returned as the same object, want a new one", tc.name)
			}
			want := 0
			if tc.name == "Teferi's Time Twist" {
				want = 1
			}
			if got := back.Counters["+1/+1"]; got != want {
				t.Errorf("%s: +1/+1 counters = %d, want %d", tc.name, got, want)
			}
		})
	}
}

// Ghostway exiles EACH creature its caster controls, and nobody else's.
func TestPlaceholderFlicker_GhostwayTakesOnlyYourCreatures(t *testing.T) {
	var a, b, opp *Permanent
	gs := placeholderFlickerCast(t, "Ghostway", []string{"instant"}, func(gs *GameState) {
		a = addBattlefield(gs, 0, "Bear A", 2, 2, "creature")
		b = addBattlefield(gs, 0, "Bear B", 2, 2, "creature")
		opp = addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	})
	if flickerCardOnBattlefield(gs, 0, a.Card) != nil || flickerCardOnBattlefield(gs, 0, b.Card) != nil {
		t.Errorf("Ghostway left one of its caster's creatures on the battlefield")
	}
	if !permOnBattlefield(gs, opp) {
		t.Errorf("Ghostway exiled an opponent's creature")
	}
}

// Teferi's Time Twist on a noncreature permanent: it returns, with no
// +1/+1 counter.
func TestPlaceholderFlicker_TimeTwistNoncreatureGetsNoCounter(t *testing.T) {
	var relic *Permanent
	gs := placeholderFlickerCast(t, "Teferi's Time Twist", []string{"instant"}, func(gs *GameState) {
		relic = addBattlefield(gs, 0, "Mind Stone", 0, 0, "artifact")
	})
	FireDelayedTriggers(gs, "ending", "end")
	back := flickerCardOnBattlefield(gs, 0, relic.Card)
	if back == nil {
		t.Fatal("the artifact did not return")
	}
	if back.Counters["+1/+1"] != 0 {
		t.Errorf("a noncreature returned with a +1/+1 counter")
	}
}

// Hide on the Ceiling: "Exile X target artifacts and/or creatures. Return
// the exiled cards …" — X targets (the picker reads the locked X), all
// back at the end step.
func TestPlaceholderFlicker_HideOnTheCeilingTakesXTargets(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderFlickerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Hide on the Ceiling")
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	var opp []*Permanent
	for s := 1; s <= 3; s++ {
		opp = append(opp, addBattlefield(gs, s, "Opp Bear", 2, 2, "creature"))
	}
	card := &Card{Name: "Hide on the Ceiling", AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 1}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, ChosenX: 2, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
	DrainStack(gs)
	gone := 0
	for _, p := range opp {
		if !permOnBattlefield(gs, p) {
			gone++
		}
	}
	if gone != 2 {
		t.Fatalf("X=2 exiled %d permanents, want 2", gone)
	}
	FireDelayedTriggers(gs, "ending", "end")
	for i, p := range opp {
		if flickerCardOnBattlefield(gs, i+1, p.Card) == nil {
			t.Errorf("seat %d's creature did not come back at the end step", i+1)
		}
	}
}

const placeholderFlickerRows = `
{"name": "Turn to Mist", "oracle_text": "Exile target creature. Return that card to the battlefield under its owner's control at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{1}{W/U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Turn to Mist", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["turn_to_mist"], "layer": null}, "raw": "<per-card:turn_to_mist>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Voidwalk", "oracle_text": "Exile target creature. Return it to the battlefield under its owner's control at the beginning of the next end step.\nCipher (Then you may exile this spell card encoded on a creature you control. Whenever that creature deals combat damage to a player, its controller may cast a copy of the encoded card without paying its mana cost.)", "type_line": "Sorcery", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Voidwalk", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["voidwalk"], "layer": null}, "raw": "<per-card:voidwalk>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eerie Interlude", "oracle_text": "Exile any number of target creatures you control. Return those cards to the battlefield under their owner's control at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Eerie Interlude", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["eerie_interlude"], "layer": null}, "raw": "<per-card:eerie_interlude>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghostway", "oracle_text": "Exile each creature you control. Return those cards to the battlefield under their owner's control at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ghostway", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["ghostway"], "layer": null}, "raw": "<per-card:ghostway>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Teferi's Time Twist", "oracle_text": "Exile target permanent you control. Return that card to the battlefield under its owner's control at the beginning of the next end step. If it enters as a creature, it enters with an additional +1/+1 counter on it.", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Teferi's Time Twist", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["teferis_time_twist"], "layer": null}, "raw": "<per-card:teferis_time_twist>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hide on the Ceiling", "oracle_text": "Exile X target artifacts and/or creatures. Return the exiled cards to the battlefield under their owners' control at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{X}{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Hide on the Ceiling", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["hide_on_the_ceiling"], "layer": null}, "raw": "<long-tail:hide_on_the_ceiling>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
