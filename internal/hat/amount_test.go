package hat

// "Sacrifice any number of ..." and "discard any number of cards" had no
// player decision: the residual text dispatcher left "sacrifice any number
// of permanents" unresolved (Renounce gained nothing, Pitiless Carnage did
// nothing) and a typed "discard any number of cards" discarded exactly
// one. The player now chooses how many (gameengine.AmountChooser) and the
// follow-up ("you gain 2 life for each permanent sacrificed this way",
// "then draw that many cards") reads the number. Live rows; four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func amountCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(amountRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func tokenPerm(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	p := modeSetPerm(gs, seat, name, []string{"creature", "token"}, 1, 1)
	return p
}

// Renounce: Greedy gives up its two tokens (not its real creature) and
// gains 2 life for each.
func TestAmount_RenounceSacrificesTokensForLife(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	a, b := tokenPerm(gs, 0, "Spirit"), tokenPerm(gs, 0, "Saproling")
	bear := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	life := gs.Seats[0].Life
	gameengine.AddMana(gs, gs.Seats[0], "W", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, amountCorpus(t), "Renounce", "{1}{W}", 2, []string{"instant"})
	if modeSetOnBF(gs, a) || modeSetOnBF(gs, b) {
		t.Errorf("the tokens were not sacrificed")
	}
	if !modeSetOnBF(gs, bear) {
		t.Errorf("the nontoken creature was sacrificed")
	}
	if got := gs.Seats[0].Life - life; got != 4 {
		t.Errorf("gained %d life, want 4 (2 per permanent sacrificed)", got)
	}
}

// Pitiless Carnage (not on the benchmark): sacrifice the tokens, draw that
// many.
func TestAmount_PitilessCarnageDrawsThatMany(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	tokenPerm(gs, 0, "Spirit")
	tokenPerm(gs, 0, "Saproling")
	hand := len(gs.Seats[0].Hand)
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	modeSetCast(t, gs, amountCorpus(t), "Pitiless Carnage", "{2}{B}", 3, []string{"sorcery"})
	if got := len(gs.Seats[0].Hand) - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
}

// Illuminate History: with four lands out, Greedy pitches the spare lands
// in hand and draws that many.
func TestAmount_IlluminateHistoryRummagesSpareLands(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	for i := 0; i < 4; i++ {
		modeSetPerm(gs, 0, "Mountain", []string{"land", "basic", "mountain"}, 0, 0)
	}
	for i := 0; i < 3; i++ {
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, &gameengine.Card{Name: "Mountain", Owner: 0, Types: []string{"land", "basic", "mountain"}})
	}
	keep := &gameengine.Card{Name: "Bolt", Owner: 0, Types: []string{"instant"}, CMC: 1}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, keep)
	gameengine.AddMana(gs, gs.Seats[0], "R", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	modeSetCast(t, gs, amountCorpus(t), "Illuminate History", "{2}{R}{R}", 4, []string{"sorcery"})
	discarded := 0
	for _, c := range gs.Seats[0].Graveyard {
		if c.Name == "Mountain" {
			discarded++
		}
	}
	if discarded != 2 {
		t.Errorf("discarded %d lands, want 2 (all but one spare land)", discarded)
	}
	if got := len(gs.Seats[0].Hand); got != 4 {
		t.Errorf("hand %d after, want 4 (1 land + Bolt + 2 drawn)", got)
	}
	for _, c := range gs.Seats[0].Graveyard {
		if c == keep {
			t.Errorf("discarded the spell")
		}
	}
}

// Necrodominance: "you may pay any amount of life. If you do, draw that
// many cards" paid nothing (the optional cost had no reader). Greedy pays
// what the draw is worth, keeping half its life.
func TestAmount_NecrodominancePaysLifeToDraw(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(necroRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Necrodominance")
	gs := modeSetGame(t, &GreedyHat{})
	necro := modeSetPerm(gs, 0, "Necrodominance", []string{"legendary", "enchantment"}, 0, 0)
	necro.Card.AST = ast
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
		}
	}
	life, hand := gs.Seats[0].Life, len(gs.Seats[0].Hand)
	gameengine.PushTriggeredAbilityNode(gs, necro, trig)
	gameengine.DrainStack(gs)
	paid := life - gs.Seats[0].Life
	drew := len(gs.Seats[0].Hand) - hand
	if paid <= 0 || paid != drew {
		t.Errorf("paid %d life and drew %d, want a positive amount drawn for each life paid", paid, drew)
	}
	if gs.Seats[0].Life < life/2 {
		t.Errorf("paid down to %d from %d, want at least half kept", gs.Seats[0].Life, life)
	}
}

const necroRow = `{"name": "Necrodominance", "oracle_text": "Skip your draw step.\nAt the beginning of your end step, you may pay any amount of life. If you do, draw that many cards.\nYour maximum hand size is five.\nIf a card or token would be put into your graveyard from anywhere, exile it instead.", "type_line": "Legendary Enchantment", "mana_cost": "{B}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necrodominance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "skip_phase", "args": ["draw"], "layer": null}, "raw": "skip your draw step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay any amount of life"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, you may pay any amount of life. if you do, draw that many cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "max_hand_size", "args": [], "layer": null}, "raw": "your maximum hand size is five"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a card or token would be put into your graveyard from anywhere", "exile it instead"], "layer": null}, "raw": "if a card or token would be put into your graveyard from anywhere, exile it instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const amountRows = `{"name": "Renounce", "oracle_text": "Sacrifice any number of permanents. You gain 2 life for each permanent sacrificed this way.", "type_line": "Instant", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Renounce", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["sacrifice any number of permanents"], "layer": null}], "layer": null}, "raw": "sacrifice any number of permanents"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 2 life for each permanent sacrificed this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pitiless Carnage", "oracle_text": "Sacrifice any number of permanents you control, then draw that many cards.\nPlot {1}{B}{B} (You may pay {1}{B}{B} and exile this card from your hand. Cast it as a sorcery on a later turn without paying its mana cost. Plot only as a sorcery.)", "type_line": "Sorcery", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Pitiless Carnage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["sacrifice any number of permanents you control, then draw that many cards"], "layer": null}], "layer": null}, "raw": "sacrifice any number of permanents you control, then draw that many cards"}, {"__ast_type__": "Keyword", "name": "plot", "args": ["{1}{b}{b}"], "raw": "plot {1}{b}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Illuminate History", "oracle_text": "Discard any number of cards, then draw that many cards. Then if there are seven or more cards in your graveyard, create a 3/2 red and white Spirit creature token.", "type_line": "Sorcery — Lesson", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Illuminate History", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Discard", "kind": "discard", "count": "any", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, {"__ast_type__": "Draw", "kind": "draw", "count": "that_many", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are seven or more cards in your graveyard"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 2], "types": ["red", "and", "white", "spirit"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}]}], "layer": null}, "raw": "discard any number of cards, then draw that many cards. then if there are seven or more cards in your graveyard, create a 3/2 red and white spirit creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
