package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1372 remainder: Yawgmoth, Thran Physician's per_card handler numbered
// his activated abilities from 0 (0 = sacrifice/draw, 1 = proliferate),
// but ActivateAbility passes the AST index, where "Protection from Humans"
// is 0. So "Pay 1 life, Sacrifice another creature: ..." (AST index 1) ran
// the handler's proliferate branch: it discarded a card and proliferated
// for free, on top of the parsed -1/-1 counter and draw. The proliferate
// ability (index 2) reached no handler branch. The parsed abilities do
// both jobs correctly, so the handler is gone.

func yawgmothGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(yawgmothRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Yawgmoth, Thran Physician")
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 4; s++ {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Library Card", Owner: s})
		}
	}
	add := func(seat int, c *gameengine.Card) *gameengine.Permanent {
		c.Owner = seat
		p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	y := add(0, &gameengine.Card{Name: "Yawgmoth, Thran Physician", AST: ast, Types: []string{"legendary", "creature", "human", "cleric"}, BasePower: 2, BaseToughness: 4})
	add(0, &gameengine.Card{Name: "Fodder", Types: []string{"creature"}, BasePower: 1, BaseToughness: 1})
	opp := add(1, &gameengine.Card{Name: "Opposing Bear", Types: []string{"creature"}, BasePower: 2, BaseToughness: 2})
	gs.Seats[0].Hand = []*gameengine.Card{{Name: "Hand Card A", Owner: 0}, {Name: "Hand Card B", Owner: 0}}
	return gs, y, opp
}

func TestYawgmoth_SacrificeAbilityDoesNotAlsoProliferate(t *testing.T) {
	gs, y, opp := yawgmothGame(t)
	// Floating mana the ability doesn't cost: the handler's proliferate
	// branch was gated on having {B}{B} in pool, and spent it.
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
	if err := gameengine.ActivateAbility(gs, 0, y, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	s := gs.Seats[0]
	if s.Life != 19 {
		t.Errorf("life %d, want 19 (pay 1 life)", s.Life)
	}
	if got := len(s.Hand); got != 3 {
		t.Errorf("hand %d, want 3: two cards plus the one drawn, none discarded", got)
	}
	if got := len(s.Graveyard); got != 1 {
		t.Errorf("graveyard %d, want 1 (the sacrificed creature only)", got)
	}
	if got := opp.Counters["-1/-1"]; got != 1 {
		t.Errorf("Opposing Bear has %d -1/-1 counters, want 1", got)
	}
	if got := s.Mana.Total(); got != 2 {
		t.Errorf("%d mana left, want the 2 floating (the ability costs no mana)", got)
	}
}

func TestYawgmoth_ProliferateAbilityCostsBBAndADiscard(t *testing.T) {
	gs, y, opp := yawgmothGame(t)
	opp.Counters["-1/-1"] = 1
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
	if err := gameengine.ActivateAbility(gs, 0, y, 2, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	s := gs.Seats[0]
	if got := len(s.Hand); got != 1 {
		t.Errorf("hand %d, want 1 (one card discarded)", got)
	}
	if got := s.Mana.Total(); got != 0 {
		t.Errorf("%d mana left, want 0 ({B}{B} paid)", got)
	}
	if got := opp.Counters["-1/-1"]; got != 2 {
		t.Errorf("Opposing Bear has %d -1/-1 counters, want 2 (proliferated)", got)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const yawgmothRow = `
{"name": "Yawgmoth, Thran Physician", "oracle_text": "Protection from Humans\nPay 1 life, Sacrifice another creature: Put a -1/-1 counter on up to one target creature and draw a card.\n{B}{B}, Discard a card: Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)", "type_line": "Legendary Creature — Human Cleric", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Yawgmoth, Thran Physician", "abilities": [{"__ast_type__": "Keyword", "name": "protection", "args": [], "raw": "protection from humans"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": 1, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "pay 1 life, sacrifice another creature: put a -1/-1 counter on up to one target creature and draw a card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "proliferate", "count": 1, "counter_kind": "any", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{b}{b}, discard a card: proliferate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
