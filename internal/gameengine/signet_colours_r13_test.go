package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 (g1204 Izzet Signet, Boros Signet): "{1}, {T}: Add {U}{R}"
// added two mana of ANY colour (logged color=ANY), so a Signet paid for
// pips of colours it can't make.

func signetGame(t *testing.T, name string) (*GameState, *Seat, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(signetRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
	seat := gs.Seats[2]
	sig := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 2, Types: []string{"artifact"}, TypeLine: "Artifact"},
		Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, sig)
	return gs, seat, sig
}

func TestSignet_AddsItsTwoColours(t *testing.T) {
	for name, want := range map[string][2]string{"Izzet Signet": {"U", "R"}, "Boros Signet": {"R", "W"}} {
		gs, seat, sig := signetGame(t, name)
		AddMana(gs, seat, "C", 1, "test") // the {1}
		if n, ok := ApplyArtifactMana(gs, seat, sig); !ok || n != 2 {
			t.Fatalf("%s: tap = %d, %v", name, n, ok)
		}
		p := seat.Mana
		got := map[string]int{"W": p.W, "U": p.U, "B": p.B, "R": p.R, "G": p.G}
		if p.Any != 0 || got[want[0]] != 1 || got[want[1]] != 1 || p.Total() != 2 {
			t.Errorf("%s: pool %+v, want one {%s} and one {%s}, no wildcard", name, *p, want[0], want[1])
		}
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const signetRows = `
{"name": "Izzet Signet", "oracle_text": "{1}, {T}: Add {U}{R}.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Izzet Signet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {u}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Boros Signet", "oracle_text": "{1}, {T}: Add {R}{W}.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Boros Signet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{1}, {t}: add {r}{w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
