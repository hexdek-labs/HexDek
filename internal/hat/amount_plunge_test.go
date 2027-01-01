package hat

// Plunge into Darkness was an inert placeholder. Its modes need both
// halves of the amount decision: "sacrifice any number of creatures. You
// gain 3 life for each creature sacrificed this way" and "pay any amount
// of life, then look at that many cards ... put one into your hand and
// exile the rest". The row is from a candidate export without its
// per-card stub (not yet live); four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// secondModeHat picks the second mode of a fixed "choose one".
type secondModeHat struct{ GreedyHat }

func (*secondModeHat) ChooseMode(_ *gameengine.GameState, _ int, modes []gameast.Effect) int {
	if len(modes) > 1 {
		return 1
	}
	return 0
}

func plungeCast(t *testing.T, gs *gameengine.GameState, extraB int) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(plungeRow))
	if err != nil {
		t.Fatal(err)
	}
	gameengine.AddMana(gs, gs.Seats[0], "B", 1+extraB, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, c, "Plunge into Darkness", "{1}{B}", 2, []string{"instant"})
}

func TestAmount_PlungeSacrificesTokensForLife(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	a, b := tokenPerm(gs, 0, "Spirit"), tokenPerm(gs, 0, "Saproling")
	bear := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	life := gs.Seats[0].Life
	plungeCast(t, gs, 0)
	if modeSetOnBF(gs, a) || modeSetOnBF(gs, b) || !modeSetOnBF(gs, bear) {
		t.Errorf("sacrificed the wrong creatures (spirit alive=%v saproling alive=%v bear alive=%v)", modeSetOnBF(gs, a), modeSetOnBF(gs, b), modeSetOnBF(gs, bear))
	}
	if got := gs.Seats[0].Life - life; got != 6 {
		t.Errorf("gained %d life, want 6 (3 per creature)", got)
	}
}

func TestAmount_PlungePaysLifeLooksAndExilesTheRest(t *testing.T) {
	gs := modeSetGame(t, &secondModeHat{})
	life, hand, lib := gs.Seats[0].Life, len(gs.Seats[0].Hand), len(gs.Seats[0].Library)
	plungeCast(t, gs, 0)
	paid := life - gs.Seats[0].Life
	if paid <= 0 || paid > 5 {
		t.Fatalf("paid %d life, want 1-5 (a handful of cards is all the look is worth)", paid)
	}
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Errorf("put %d cards into hand, want 1", got)
	}
	if got := len(gs.Seats[0].Exile); got != paid-1 {
		t.Errorf("exiled %d, want the other %d looked-at cards", got, paid-1)
	}
	if got := lib - len(gs.Seats[0].Library); got != paid {
		t.Errorf("library lost %d cards, want %d", got, paid)
	}
}

const plungeRow = `{"name": "Plunge into Darkness", "oracle_text": "Choose one —\n• Sacrifice any number of creatures. You gain 3 life for each creature sacrificed this way.\n• Pay any amount of life, then look at that many cards from the top of your library. Put one of those cards into your hand and exile the rest.\nEntwine {B} (Choose both if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Plunge into Darkness", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "sacrifice_effect", "args": ["sacrifice any number of creatures. you gain 3 life for each creature sacrificed this way"], "layer": null}, {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "pay_any_amount_life", "args": [], "layer": null}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["look at that many cards from the top of your library. put one of those cards into your hand"], "layer": null}]}, {"__ast_type__": "Modification", "kind": "exile_effect", "args": ["exile the rest"], "layer": null}]}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • sacrifice any number of creatures. you gain 3 life for each creature sacrificed this way. ; • pay any amount of life, then look at that many cards from the top of your library. put one of those cards into your hand and exile the rest"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{b}"], "raw": "entwine {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
