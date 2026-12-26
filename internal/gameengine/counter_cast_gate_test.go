package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1202 #2008: Buster Sword's free cast cast Mana Drain ("Counter
// target spell") with an empty stack. Verbatim prod row.
const manaDrainRow = `{"name": "Mana Drain", "oracle_text": "Counter target spell. At the beginning of your next main phase, add an amount of {C} equal to that spell's mana value.", "type_line": "Instant", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mana Drain", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{C}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your next main phase, add an amount of {c} equal to that spell's mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func manaDrainCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(manaDrainRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Mana Drain")
	if !ok {
		t.Fatal("no Mana Drain row")
	}
	return &Card{Name: "Mana Drain", Owner: 3, Types: []string{"instant"}, AST: ast, CMC: 2, ManaCostString: "{U}{U}", Colors: []string{"U"}}
}

func TestCounterCastGate_NoSpellNoCast(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 45, 3, "main", "precombat_main"
	md := manaDrainCard(t)
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, md)
	AddMana(gs, gs.Seats[3], "U", 2, "test")
	if err := CastSpell(gs, 3, md, nil); err == nil {
		t.Fatal("Mana Drain was cast with no spell on the stack")
	}
	perm := &ZoneCastPermission{Zone: ZoneHand, Keyword: "free_cast", ManaCost: 0, RequireController: 3}
	if _, err := CastFromZone(gs, 3, md, ZoneHand, perm, nil); err == nil {
		t.Fatal("Mana Drain was cast for free with no spell on the stack")
	}
}

func TestCounterCastGate_SpellOnStackCasts(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 45, 1, "main", "precombat_main"
	gs.Stack = append(gs.Stack, &StackItem{Controller: 1, Card: &Card{Name: "Opposing Sorcery", Owner: 1, Types: []string{"sorcery"}, CMC: 4}})
	md := manaDrainCard(t)
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, md)
	AddMana(gs, gs.Seats[3], "U", 2, "test")
	if err := CastSpell(gs, 3, md, nil); err != nil {
		t.Fatalf("Mana Drain refused with a spell on the stack: %v", err)
	}
}
