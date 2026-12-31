package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "For each {B} in a cost, you may pay 2 life rather than pay that mana."
// (K'rrik, Son of Yawgmoth) was never read: with no black mana, Dark
// Ritual couldn't be cast. K'rrik is the only card with this text, so the
// companion case is another spell. Rows are verbatim; four seats.
const krrikRows = `{"name": "Dark Ritual", "oracle_text": "Add {B}{B}{B}.", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Dark Ritual", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "layer": null}, "raw": "add {b}{b}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "K'rrik, Son of Yawgmoth", "oracle_text": "({B/P} can be paid with either {B} or 2 life.)\nLifelink\nFor each {B} in a cost, you may pay 2 life rather than pay that mana.\nWhenever you cast a black spell, put a +1/+1 counter on K'rrik.", "type_line": "Legendary Creature — Phyrexian Horror Minion", "mana_cost": "{4}{B/P}{B/P}{B/P}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "K'rrik, Son of Yawgmoth", "abilities": [{"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["{b} in a cost"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["{b} in a cost", "you may pay 2 life rather than pay that mana"], "layer": null}, "raw": "for each {b} in a cost, you may pay 2 life rather than pay that mana"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_color_spell", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a black spell, put a +1/+1 counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sign in Blood", "oracle_text": "Target player draws two cards and loses 2 life.", "type_line": "Sorcery", "mana_cost": "{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sign in Blood", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "target player draws two cards and loses 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func krrikGame(t *testing.T, withKrrik bool) (*GameState, *Permanent, func(string, string) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(krrikRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1074)), nil)
	gs.Active, gs.Phase, gs.Step = 3, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		for j := 0; j < 3; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
		}
	}
	var k *Permanent
	if withKrrik {
		a, _ := corpus.Get("K'rrik, Son of Yawgmoth")
		k = addBattlefieldWithAST(gs, 3, "K'rrik, Son of Yawgmoth", 2, 2, a, "legendary", "creature")
	}
	return gs, k, func(n, cost string) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		c := &Card{Name: n, Owner: 3, AST: a, Types: []string{"instant"}, ManaCostString: cost, CMC: len(strings.Split(cost, "{")) - 1, Colors: []string{"B"}}
		gs.Seats[3].Hand = append(gs.Seats[3].Hand, c)
		return c
	}
}

func TestKrrik_DarkRitualForLife(t *testing.T) {
	gs, _, card := krrikGame(t, true)
	dr := card("Dark Ritual", "{B}")
	if err := CastSpell(gs, 3, dr, nil); err != nil {
		t.Fatalf("with K'rrik, Dark Ritual is castable for 2 life: %v", err)
	}
	DrainStack(gs)
	if gs.Seats[3].Life != 38 || EnsureTypedPool(gs.Seats[3]).B != 3 {
		t.Fatalf("2 life paid and {B}{B}{B} added: life=%d B=%d", gs.Seats[3].Life, EnsureTypedPool(gs.Seats[3]).B)
	}
	gs, _, card = krrikGame(t, false)
	if err := CastSpell(gs, 3, card("Dark Ritual", "{B}"), nil); err == nil {
		t.Fatal("without K'rrik, Dark Ritual needs {B}")
	}
}

func TestKrrik_SignInBloodMixedPayment(t *testing.T) {
	gs, _, card := krrikGame(t, true)
	AddMana(gs, gs.Seats[3], "B", 1, "probe")
	sib := card("Sign in Blood", "{B}{B}")
	sib.Types = []string{"sorcery"}
	if err := CastSpell(gs, 3, sib, []Target{{Kind: TargetKindSeat, Seat: 3}}); err != nil {
		t.Fatalf("Sign in Blood with one {B} and K'rrik: %v", err)
	}
	DrainStack(gs)
	// One {B} from the pool, one paid with 2 life; then Sign in Blood's
	// own 2 life.
	if gs.Seats[3].Life != 36 || EnsureTypedPool(gs.Seats[3]).Total() != 0 {
		t.Fatalf("one {B} paid with mana, one with 2 life: life=%d pool=%d", gs.Seats[3].Life, EnsureTypedPool(gs.Seats[3]).Total())
	}
}
