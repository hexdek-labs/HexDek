package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r14 g1302 #290: Soul Transfer was cast choosing "Return target
// creature or planeswalker card from your graveyard to your hand" with
// only Cloudshift in the graveyard and resolved doing nothing. Verbatim
// prod row.
const soulTransferRow = `{"name": "Soul Transfer", "oracle_text": "Choose one. If you control an artifact and an enchantment as you cast this spell, you may choose both instead.\n• Exile target creature or planeswalker.\n• Return target creature or planeswalker card from your graveyard to your hand.", "type_line": "Sorcery", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Soul Transfer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent", "args": ["an", "artifact and an enchantment as you cast this spell"], "layer": null}, "you may choose both instead"], "layer": null}, "raw": "if you control an artifact and an enchantment as you cast this spell, you may choose both instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "• exile target creature or planeswalker"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "• return target creature or planeswalker card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// lastModeHat always asks for the last mode it is offered.
type lastModeHat struct{ GreedyHatStub }

func (*lastModeHat) ChooseMode(_ *GameState, _ int, modes []gameast.Effect) int { return len(modes) - 1 }

func soulTransferGame(t *testing.T) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(soulTransferRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Soul Transfer")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 14, 0, "main", "precombat_main"
	gs.Seats[0].Hat = &lastModeHat{}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Cloudshift", Owner: 0, Types: []string{"instant"}})
	card := &Card{Name: "Soul Transfer", Owner: 0, Types: []string{"sorcery"}, AST: ast, CMC: 3, ManaCostString: "{1}{B}{B}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "B", 2, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	return gs, card
}

func TestSoulTransfer_NoLegalModeNoCast(t *testing.T) {
	gs, card := soulTransferGame(t)
	if err := CastSpell(gs, 0, card, nil); err == nil {
		t.Fatal("Soul Transfer was cast with no creature or planeswalker to exile and none in the graveyard")
	}
}

func TestSoulTransfer_ModeWithoutTargetIsNotChosen(t *testing.T) {
	gs, card := soulTransferGame(t)
	victim := addBattlefield(gs, 2, "Opposing Knight", 3, 3, "creature", "knight")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[2].Battlefield {
		if p == victim {
			t.Fatal("Soul Transfer chose the graveyard mode with no creature card there and exiled nothing")
		}
	}
}
