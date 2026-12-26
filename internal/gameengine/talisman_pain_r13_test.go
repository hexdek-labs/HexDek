package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 (g1202, g1206): Talisman of Hierarchy and Talisman of Progress
// always added one mana of ANY colour and never dealt their 1 damage.
// Oracle: "{T}: Add {C}. {T}: Add {W} or {B}. This artifact deals 1
// damage to you."

func talismanGame(t *testing.T, name, handCost string) (*GameState, *Seat, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(talismanRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
	gs.EventPolicy = EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	seat := gs.Seats[1]
	tal := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 1, Types: []string{"artifact"}, TypeLine: "Artifact"},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, tal)
	seat.Hand = []*Card{{Name: "Want", Owner: 1, Types: []string{"creature"}, ManaCostString: handCost}}
	return gs, seat, tal
}

func TestTalisman_ColoredTapDealsOneDamage(t *testing.T) {
	gs, seat, tal := talismanGame(t, "Talisman of Hierarchy", "{B}")
	if _, ok := ApplyArtifactMana(gs, seat, tal); !ok {
		t.Fatal("tap failed")
	}
	if seat.Mana.B != 1 || seat.Mana.Total() != 1 {
		t.Errorf("pool B=%d total=%d, want one {B}", seat.Mana.B, seat.Mana.Total())
	}
	if seat.Life != 39 {
		t.Errorf("life %d, want 39 (1 damage for coloured mana)", seat.Life)
	}
	for i, s := range gs.Seats {
		if i != 1 && s.Life != 40 {
			t.Errorf("seat %d lost life", i)
		}
	}
}

func TestTalisman_OnlyItsOwnColours(t *testing.T) {
	gs, seat, tal := talismanGame(t, "Talisman of Progress", "{W}")
	ApplyArtifactMana(gs, seat, tal)
	if seat.Mana.W != 1 || seat.Mana.Any != 0 {
		t.Errorf("pool W=%d any=%d, want one {W} and no wildcard", seat.Mana.W, seat.Mana.Any)
	}
	if seat.Life != 39 {
		t.Errorf("life %d, want 39", seat.Life)
	}
}

func TestTalisman_ColorlessWhenNoColourIsNeeded(t *testing.T) {
	gs, seat, tal := talismanGame(t, "Talisman of Hierarchy", "{3}")
	ApplyArtifactMana(gs, seat, tal)
	if seat.Mana.C != 1 || seat.Mana.Total() != 1 {
		t.Errorf("pool C=%d total=%d, want one {C}", seat.Mana.C, seat.Mana.Total())
	}
	if seat.Life != 40 {
		t.Errorf("life %d, want 40 (the {C} ability is painless)", seat.Life)
	}
}

func TestTalisman_SpeculativeUnspentTapIsFree(t *testing.T) {
	gs, seat, tal := talismanGame(t, "Talisman of Hierarchy", "{B}")
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	SpeculativeManaTap(gs, seat, tal, func() bool {
		_, ok := ApplyArtifactMana(gs, seat, tal)
		return ok
	})
	if seat.Life != 40 {
		t.Fatalf("life %d right after a speculative tap, want 40 (charged only if spent)", seat.Life)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const talismanRows = `
{"name": "Talisman of Progress", "oracle_text": "{T}: Add {C}.\n{T}: Add {W} or {U}. This artifact deals 1 damage to you.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Talisman of Progress", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {u}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "painland_tail", "args": [], "layer": null}, "raw": "this artifact deals 1 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Talisman of Hierarchy", "oracle_text": "{T}: Add {C}.\n{T}: Add {W} or {B}. This artifact deals 1 damage to you.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Talisman of Hierarchy", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {b}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "painland_tail", "args": [], "layer": null}, "raw": "this artifact deals 1 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
