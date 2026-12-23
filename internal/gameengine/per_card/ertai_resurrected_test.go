package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Ertai Resurrected's modal ETB, verbatim prod ast_dataset.jsonl row.
const ertaiRow = `
{"name": "Ertai Resurrected", "oracle_text": "Flash\nWhen Ertai Resurrected enters, choose up to one —\n• Counter target spell, activated ability, or triggered ability. Its controller draws a card.\n• Destroy another target creature or planeswalker. Its controller draws a card.", "type_line": "Legendary Creature — Phyrexian Human Wizard", "mana_cost": "{2}{U}{B}", "cmc": 4.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Ertai Resurrected", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": ["up_to", 1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, choose up to one -"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "• counter target spell, activated ability, or triggered ability"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "its_controller_draws", "args": [], "layer": null}, "raw": "its controller draws a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["destroy another target creature or planeswalker"], "layer": null}], "layer": null}, "raw": "• destroy another target creature or planeswalker"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "its_controller_draws", "args": [], "layer": null}, "raw": "its controller draws a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func ertaiCard(t *testing.T) *gameengine.Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ertaiRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Ertai Resurrected")
	return &gameengine.Card{Name: "Ertai Resurrected", AST: ast, Owner: 0,
		Types: []string{"legendary", "creature", "human", "cleric"}, BasePower: 3, BaseToughness: 2, CMC: 4}
}

func ertaiGame(t *testing.T) *gameengine.GameState {
	gs := newGame(t, 2)
	for s := 0; s < 2; s++ {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Filler", Owner: s, Types: []string{"sorcery"}})
		}
	}
	return gs
}

func TestErtai_DestroysBestOpposingCreatureAndItsControllerDraws(t *testing.T) {
	gs := ertaiGame(t)
	big := addPerm(gs, 1, "Big Threat", "creature")
	big.Card.BasePower, big.Card.BaseToughness = 6, 6
	small := addPerm(gs, 1, "Small", "creature")
	small.Card.BasePower, small.Card.BaseToughness = 1, 1
	card := ertaiCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 4
	oppHand := len(gs.Seats[1].Hand)
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == big {
			t.Errorf("Ertai should destroy the 6/6")
		}
	}
	if got := len(gs.Seats[1].Hand) - oppHand; got != 1 {
		t.Errorf("the destroyed creature's controller drew %d, want 1", got)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card && p.Flags["parser_gap"] != 0 {
			t.Errorf("parser_gap flag = %d, want 0", p.Flags["parser_gap"])
		}
	}
}

func TestErtai_NoTargetsChoosesNothing(t *testing.T) {
	gs := ertaiGame(t)
	card := ertaiCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 4
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if len(gs.Seats[0].Hand) != 0 || len(gs.Seats[1].Hand) != 0 {
		t.Errorf("with nothing to counter or destroy, no one should draw (hands %d/%d)",
			len(gs.Seats[0].Hand), len(gs.Seats[1].Hand))
	}
}

func TestErtai_CountersOpposingSpellOnTheStack(t *testing.T) {
	gs := ertaiGame(t)
	opp := &gameengine.Card{Name: "Opposing Spell", Owner: 1, Types: []string{"sorcery"}}
	item := &gameengine.StackItem{Controller: 1, Card: opp}
	gameengine.PushStackItem(gs, item)
	perm := addPerm(gs, 0, "Ertai Resurrected", "legendary", "creature")
	perm.Card = ertaiCard(t)
	ertaiResurrectedETB(gs, perm)
	if !item.Countered {
		t.Errorf("Ertai should counter the opposing spell on the stack")
	}
	if got := len(gs.Seats[1].Hand); got != 1 {
		t.Errorf("the countered spell's controller drew %d, want 1", got)
	}
}
