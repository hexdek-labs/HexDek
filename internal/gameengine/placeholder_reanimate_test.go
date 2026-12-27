package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Return target creature card from your graveyard to the battlefield.
// That creature gains haste. Exile it at the beginning of the next end
// step." The exporter wrote these spells as a lone <per-card:…> /
// <long-tail:…> placeholder with no handler, so they resolved and did
// nothing. astload placeholder_sentences.go rebuilds them from the nodes
// the engine already runs (Reanimate + the delayed rider). 4 seats;
// verbatim prod ast_dataset.jsonl rows.

func placeholderReanimateCast(t *testing.T, name string, graveyard []*Card) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderReanimateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(23)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		// Every opponent has a creature in their graveyard too: the
		// spell returns only from its caster's graveyard.
		if i != 0 {
			gs.Seats[i].Graveyard = []*Card{{Name: "Opponent Giant", Owner: i, Types: []string{"legendary", "creature"}, BasePower: 7, BaseToughness: 7}}
		}
	}
	gs.Seats[0].Graveyard = graveyard
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 2}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 6, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs
}

func reanimatedPerm(gs *GameState, c *Card) *Permanent {
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == c {
			return p
		}
	}
	return nil
}

func cardIn(zone []*Card, c *Card) bool {
	for _, x := range zone {
		if x == c {
			return true
		}
	}
	return false
}

func TestPlaceholderReanimate_ReturnsWithHasteAndLeavesAtTheEndStep(t *testing.T) {
	cases := []struct {
		name      string
		legendary bool   // the spell needs a legendary creature card
		top       bool   // "the top creature card of your graveyard"
		leavesTo  string // "exile" or "graveyard"
		haste     bool
	}{
		{"Goryo's Vengeance", true, false, "exile", true},
		{"Shallow Grave", false, true, "exile", true},
		{"Corpse Dance", false, true, "exile", true},
		{"Footsteps of the Goryo", false, false, "graveyard", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := &Card{Name: "Wanted Dragon", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5}
			if tc.legendary {
				want.Types = []string{"legendary", "creature"}
			}
			other := &Card{Name: "Other Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}
			land := &Card{Name: "Swamp", Owner: 0, Types: []string{"land"}}
			gy := []*Card{want, land}
			if tc.top {
				// The top creature card is the last creature put there;
				// a land above it doesn't count.
				gy = []*Card{other, want, land}
			} else if tc.legendary {
				// A nonlegendary creature is not a legal target.
				gy = []*Card{other, want, land}
			}
			gs := placeholderReanimateCast(t, tc.name, gy)
			p := reanimatedPerm(gs, want)
			if p == nil {
				t.Fatalf("%s did not return Wanted Dragon to the battlefield (battlefield %d perms)", tc.name, len(gs.Seats[0].Battlefield))
			}
			if reanimatedPerm(gs, other) != nil {
				t.Errorf("%s returned the wrong creature card too", tc.name)
			}
			for i := 1; i < 4; i++ {
				if len(gs.Seats[i].Battlefield) != 0 {
					t.Errorf("%s returned a card from seat %d's graveyard", tc.name, i)
				}
			}
			if got := gs.HasKeywordOf(p, "haste"); got != tc.haste {
				t.Errorf("%s: haste = %v, want %v", tc.name, got, tc.haste)
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			if reanimatedPerm(gs, want) != nil {
				t.Fatalf("%s: the creature is still on the battlefield after the end step", tc.name)
			}
			switch tc.leavesTo {
			case "exile":
				if !cardIn(gs.Seats[0].Exile, want) {
					t.Errorf("%s: the creature was not exiled at the end step", tc.name)
				}
			case "graveyard":
				if !cardIn(gs.Seats[0].Graveyard, want) {
					t.Errorf("%s: the creature was not sacrificed at the end step", tc.name)
				}
			}
		})
	}
}

// Corpse Dance keeps its buyback.
func TestPlaceholderReanimate_CorpseDanceKeepsBuyback(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderReanimateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Corpse Dance")
	card := &Card{Name: "Corpse Dance", AST: ast, Owner: 0, Types: []string{"instant"}}
	if !cardHasKeywordByName(card, "buyback") {
		t.Errorf("Corpse Dance lost its buyback")
	}
}

const placeholderReanimateRows = `
{"name": "Goryo's Vengeance", "oracle_text": "Return target legendary creature card from your graveyard to the battlefield. That creature gains haste. Exile it at the beginning of the next end step.\nSplice onto Arcane {2}{B} (As you cast an Arcane spell, you may reveal this card from your hand and pay its splice cost. If you do, add this card's effects to that spell.)", "type_line": "Instant — Arcane", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Goryo's Vengeance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["goryo_s_vengeance"], "layer": null}, "raw": "<long-tail:goryo_s_vengeance>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shallow Grave", "oracle_text": "Return the top creature card of your graveyard to the battlefield. That creature gains haste until end of turn. Exile it at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Shallow Grave", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["shallow_grave"], "layer": null}, "raw": "<long-tail:shallow_grave>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Corpse Dance", "oracle_text": "Buyback {2} (You may pay an additional {2} as you cast this spell. If you do, put this card into your hand as it resolves.)\nReturn the top creature card of your graveyard to the battlefield. That creature gains haste until end of turn. Exile it at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Corpse Dance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["corpse_dance"], "layer": null}, "raw": "<long-tail:corpse_dance>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Footsteps of the Goryo", "oracle_text": "Return target creature card from your graveyard to the battlefield. Sacrifice that creature at the beginning of the next end step.", "type_line": "Sorcery — Arcane", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Footsteps of the Goryo", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["footsteps_of_the_goryo"], "layer": null}, "raw": "<per-card:footsteps_of_the_goryo>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
