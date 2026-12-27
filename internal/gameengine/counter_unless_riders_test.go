package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The sentences after "Counter target spell unless its controller pays
// {N}" (counter_unless_riders.go): "If they do, ..." (Divert Disaster,
// Assimilate Essence), "If that player doesn't, ..." (Power Sink), and
// "deals X damage to that spell's controller" (Mindswipe). 4 seats; the
// targeted spell belongs to seat 2; verbatim prod ast_dataset.jsonl rows.

func counterRiderRun(t *testing.T, name string, x, islands int) (*GameState, *Card, []*Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterRiderRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1913)), nil)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{
			{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i},
		}
	}
	var lands []*Permanent
	for i := 0; i < islands; i++ {
		lands = append(lands, addBattlefield(gs, 2, "Island", 0, 0, "land", "basic", "island"))
	}
	victim := &Card{Name: "Victim Bear", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: victim})
	spell := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"instant"}, CMC: 2}
	gs.Stack = append(gs.Stack, &StackItem{ID: 2, Controller: 0, Card: spell, ChosenX: x, Effect: collectSpellEffect(spell)})
	DrainStack(gs)
	return gs, victim, lands
}

func seatHasPermanentNamed(gs *GameState, seat int, sub string) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), sub) {
			return true
		}
	}
	return false
}

func TestCounterUnlessRiders_IfTheyDo(t *testing.T) {
	for _, tc := range []struct {
		name, token string
		cost        int
	}{
		{"Divert Disaster", "lander", 2},
		{"Assimilate Essence", "incubator", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs, victim, _ := counterRiderRun(t, tc.name, 0, tc.cost)
			if !victimResolved(gs, victim) {
				t.Fatalf("the spell was countered although its controller could pay {%d}", tc.cost)
			}
			if !seatHasPermanentNamed(gs, 0, tc.token) {
				t.Errorf("they paid, but the caster got no %s token", tc.token)
			}
			gs, victim, _ = counterRiderRun(t, tc.name, 0, 0)
			if victimResolved(gs, victim) {
				t.Fatalf("the spell resolved although its controller could not pay")
			}
			if seatHasPermanentNamed(gs, 0, tc.token) {
				t.Errorf("they did not pay, but the caster got a %s token", tc.token)
			}
		})
	}
}

func TestCounterUnlessRiders_PowerSinkIfThatPlayerDoesnt(t *testing.T) {
	// X=2 against one Island: can't pay, so every land is tapped.
	gs, victim, lands := counterRiderRun(t, "Power Sink", 2, 1)
	if victimResolved(gs, victim) {
		t.Fatalf("Power Sink did not counter the spell")
	}
	for _, l := range lands {
		if !l.Tapped {
			t.Errorf("the player who didn't pay kept an untapped land")
		}
	}
	// X=2 against three Islands: they pay with two; the third stays untapped.
	gs, victim, lands = counterRiderRun(t, "Power Sink", 2, 3)
	if !victimResolved(gs, victim) {
		t.Fatalf("the spell was countered although its controller could pay {2}")
	}
	untapped := 0
	for _, l := range lands {
		if !l.Tapped {
			untapped++
		}
	}
	if untapped != 1 {
		t.Errorf("%d lands untapped after paying {2} with three, want 1 (the rider fired although they paid)", untapped)
	}
}

func TestCounterUnlessRiders_MindswipeDamagesThatSpellsController(t *testing.T) {
	for _, islands := range []int{0, 3} {
		gs, _, _ := counterRiderRun(t, "Mindswipe", 3, islands)
		base := gs.Seats[1].Life // seat 1 is uninvolved
		for seat := range gs.Seats {
			want := base
			if seat == 2 {
				want -= 3
			}
			if gs.Seats[seat].Life != want {
				t.Errorf("islands=%d: seat %d life %d, want %d", islands, seat, gs.Seats[seat].Life, want)
			}
		}
	}
}

const counterRiderRows = `
{"name": "Power Sink", "oracle_text": "Counter target spell unless its controller pays {X}. If that player doesn't, they tap all lands with mana abilities they control and lose all unspent mana.", "type_line": "Instant", "mana_cost": "{X}{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Power Sink", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {x}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["that_player", "deny"], "layer": null}, "they tap all lands with mana abilities they control and lose all unspent mana"], "layer": null}, "raw": "if that player doesn't, they tap all lands with mana abilities they control and lose all unspent mana"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mindswipe", "oracle_text": "Counter target spell unless its controller pays {X}. Mindswipe deals X damage to that spell's controller.", "type_line": "Instant", "mana_cost": "{X}{U}{R}", "cmc": 2.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Mindswipe", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {x}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals x damage to that spell's controller"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Divert Disaster", "oracle_text": "Counter target spell unless its controller pays {2}. If they do, you create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Divert Disaster", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["they", "affirm"], "layer": null}, "you create a lander token"], "layer": null}, "raw": "if they do, you create a lander token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Assimilate Essence", "oracle_text": "Counter target creature or battle spell unless its controller pays {4}. If they do, you incubate 2. (Create an Incubator token with two +1/+1 counters on it and \"{2}: Transform this token.\" It transforms into a 0/0 Phyrexian artifact creature.)", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Assimilate Essence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target creature or battle spell unless its controller pays {4}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["they", "affirm"], "layer": null}, "you incubate 2"], "layer": null}, "raw": "if they do, you incubate 2"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Don't Make a Sound", "oracle_text": "Counter target spell unless its controller pays {2}. If they do, surveil 2. (Look at the top two cards of your library, then put any number of them into your graveyard and the rest on top of your library in any order.)", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Don't Make a Sound", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell unless its controller pays {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["they", "affirm"], "layer": null}, "surveil 2"], "layer": null}, "raw": "if they do, surveil 2"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
