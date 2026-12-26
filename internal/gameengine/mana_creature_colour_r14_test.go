package gameengine

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 (g1301, g1305): mana creatures made one mana of ANY colour
// (Noble Hierarch, Scorned Villager), and Millikin's "{T}, Mill a card:
// Add {C}" made ANY mana without milling. Rows are verbatim prod
// ast_dataset.jsonl.

func dorkGame(t *testing.T, name string, types ...string) (*GameState, *Seat, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(dorkRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(14)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 5, "main", "precombat_main"
	seat := gs.Seats[2]
	for i := 0; i < 5; i++ {
		seat.Library = append(seat.Library, &Card{Name: fmt.Sprint("Library ", i), Owner: 2})
	}
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 2, Types: append([]string{"creature"}, types...), BasePower: 1, BaseToughness: 1},
		Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, p)
	return gs, seat, p
}

func poolColour(p *ColoredManaPool) string {
	for _, b := range []struct {
		c string
		n int
	}{{"W", p.W}, {"U", p.U}, {"B", p.B}, {"R", p.R}, {"G", p.G}, {"C", p.C}, {"ANY", p.Any}} {
		if b.n > 0 {
			return fmt.Sprintf("%s:%d", b.c, b.n)
		}
	}
	return "empty"
}

func TestManaCreature_FixedColourDorks(t *testing.T) {
	for _, name := range []string{"Llanowar Elves", "Scorned Villager // Moonscarred Werewolf"} {
		gs, seat, p := dorkGame(t, name)
		if !TapNonlandManaSource(gs, seat, p) {
			t.Fatalf("%s didn't tap", name)
		}
		if got := poolColour(seat.Mana); got != "G:1" || seat.Mana.Total() != 1 {
			t.Errorf("%s: pool %+v, want one {G}", name, *seat.Mana)
		}
	}
}

func TestManaCreature_NobleHierarchAddsANeededColourOfItsThree(t *testing.T) {
	gs, seat, p := dorkGame(t, "Noble Hierarch")
	seat.Hand = []*Card{{Name: "Blue Spell", Owner: 2, Types: []string{"instant"}, ManaCostString: "{U}"}}
	if !TapNonlandManaSource(gs, seat, p) {
		t.Fatal("Noble Hierarch didn't tap")
	}
	if got := poolColour(seat.Mana); got != "U:1" || seat.Mana.Total() != 1 {
		t.Errorf("pool %+v, want one {U}", *seat.Mana)
	}
}

func TestManaCreature_MillikinMillsAndAddsColorless(t *testing.T) {
	gs, seat, p := dorkGame(t, "Millikin", "artifact")
	if err := ActivateAbility(gs, 2, p, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	for i := 0; i < 10 && len(gs.Stack) > 0; i++ {
		ResolveStackTop(gs)
	}
	if len(seat.Library) != 4 || len(seat.Graveyard) != 1 {
		t.Errorf("library %d graveyard %d (%v), want 4 and 1 (mill a card is the cost)", len(seat.Library), len(seat.Graveyard), cardNames(seat.Graveyard))
	}
	if got := poolColour(seat.Mana); got != "C:1" || seat.Mana.Total() != 1 {
		t.Errorf("pool %+v, want one {C}", *seat.Mana)
	}
	gs2, seat2, p2 := dorkGame(t, "Millikin", "artifact")
	seat2.Library = nil
	if err := ActivateAbility(gs2, 2, p2, 0, nil); err == nil {
		t.Error("Millikin activated with an empty library (can't pay mill a card)")
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const dorkRows = `
{"name": "Scorned Villager // Moonscarred Werewolf", "oracle_text": "{T}: Add {G}.\nAt the beginning of each upkeep, if no spells were cast last turn, transform this creature.\nVigilance\n{T}: Add {G}{G}.\nAt the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature.", "type_line": "Creature — Human Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Scorned Villager // Moonscarred Werewolf", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "no_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if no spells were cast last turn, transform this creature"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}{g}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "two_plus_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Llanowar Elves", "oracle_text": "{T}: Add {G}.", "type_line": "Creature — Elf Druid", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Llanowar Elves", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Noble Hierarch", "oracle_text": "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\n{T}: Add {G}, {W}, or {U}.", "type_line": "Creature — Human Druid", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Noble Hierarch", "abilities": [{"__ast_type__": "Keyword", "name": "exalted", "args": [], "raw": "exalted"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {g}, {w}, or {u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Millikin", "oracle_text": "{T}, Mill a card: Add {C}. (Activate only as an instant. To mill a card, put the top card of your library into your graveyard.)", "type_line": "Artifact Creature — Construct", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Millikin", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["mill a card"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}, mill a card: add {c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
