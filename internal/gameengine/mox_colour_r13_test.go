package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The Power Nine Moxen ("{T}: Add {W}.") added one mana of ANY colour, so
// Mox Pearl paid for a blue pip. Each adds only its own colour; the
// any-colour Moxen (Mox Diamond) are unchanged.

func moxGame(t *testing.T, name string) (*GameState, *Seat, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(moxRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(27)), nil)
	seat := gs.Seats[1]
	mox := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 1, Types: []string{"artifact"}, TypeLine: "Artifact"},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, mox)
	return gs, seat, mox
}

func TestMox_AddsOnlyItsColour(t *testing.T) {
	for name, want := range map[string]string{"Mox Pearl": "W", "Mox Jet": "B"} {
		gs, seat, mox := moxGame(t, name)
		if n, ok := ApplyArtifactMana(gs, seat, mox); !ok || n != 1 {
			t.Fatalf("%s: tap = %d, %v", name, n, ok)
		}
		p := seat.Mana
		got := map[string]int{"W": p.W, "U": p.U, "B": p.B, "R": p.R, "G": p.G}
		if p.Any != 0 || got[want] != 1 || p.Total() != 1 {
			t.Errorf("%s: pool %+v, want one {%s} and no wildcard", name, *p, want)
		}
	}
}

func TestMoxDiamond_StillAnyColour(t *testing.T) {
	gs, seat, mox := moxGame(t, "Mox Diamond")
	if n, ok := ApplyArtifactMana(gs, seat, mox); !ok || n != 1 {
		t.Fatalf("tap = %d, %v", n, ok)
	}
	if seat.Mana.Any != 1 {
		t.Errorf("Mox Diamond pool %+v, want one mana of any colour", *seat.Mana)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const moxRows = `
{"name": "Mox Jet", "oracle_text": "{T}: Add {B}.", "type_line": "Artifact", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mox Jet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mox Pearl", "oracle_text": "{T}: Add {W}.", "type_line": "Artifact", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mox Pearl", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mox Diamond", "oracle_text": "If this artifact would enter, you may discard a land card instead. If you do, put this artifact onto the battlefield. If you don't, put it into its owner's graveyard.\n{T}: Add one mana of any color.", "type_line": "Artifact", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mox Diamond", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["if this artifact would enter, you may discard a land card instead. if you do, put this artifact onto the battlefield. if you don't, put it into its owner's graveyard"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if this artifact would enter, you may discard a land card instead. if you do, put this artifact onto the battlefield. if you don't, put it into its owner's graveyard"], "layer": null}, "raw": "if this artifact would enter, you may discard a land card instead. if you do, put this artifact onto the battlefield. if you don't, put it into its owner's graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
