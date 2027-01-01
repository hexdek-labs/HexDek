package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Spells whose sentences are all "If <you compared with an opponent>,
// <effect>." had no spell body and did nothing. Rows from a candidate
// export of main; 4 seats.
const compareRows = `
{"name": "Gift of Estates", "oracle_text": "If an opponent controls more lands than you, search your library for up to three Plains cards, reveal them, put them into your hand, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Gift of Estates", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an opponent controls more lands than you", "search your library for up to three plains cards, reveal them, put them into your hand, then shuffle"], "layer": null}, "raw": "if an opponent controls more lands than you, search your library for up to three plains cards, reveal them, put them into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Timely Reinforcements", "oracle_text": "If you have less life than an opponent, you gain 6 life. If you control fewer creatures than an opponent, create three 1/1 white Soldier creature tokens.", "type_line": "Sorcery", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Timely Reinforcements", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you have less life than an opponent", "you gain 6 life"], "layer": null}, "raw": "if you have less life than an opponent, you gain 6 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you control fewer creatures than an opponent", "create three 1/1 white soldier creature tokens"], "layer": null}, "raw": "if you control fewer creatures than an opponent, create three 1/1 white soldier creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sunset Revelry", "oracle_text": "If an opponent has more life than you, you gain 4 life.\nIf an opponent controls more creatures than you, create two 1/1 white Human creature tokens.\nIf an opponent has more cards in hand than you, draw a card.", "type_line": "Sorcery", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sunset Revelry", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an opponent has more life than you", "you gain 4 life"], "layer": null}, "raw": "if an opponent has more life than you, you gain 4 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an opponent controls more creatures than you", "create two 1/1 white human creature tokens"], "layer": null}, "raw": "if an opponent controls more creatures than you, create two 1/1 white human creature tokens"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an opponent has more cards in hand than you", "draw a card"], "layer": null}, "raw": "if an opponent has more cards in hand than you, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func compareCast(t *testing.T, name string, setup func(gs *GameState)) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(compareRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(909)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
	}
	setup(gs)
	card := &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card)})
	ResolveStackTop(gs)
	return gs
}

func tokensOf(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

// Timely Reinforcements: "If you have less life than an opponent, you gain
// 6 life. If you control fewer creatures than an opponent, create three
// 1/1 white Soldier creature tokens."
func TestCompareOpponent_TimelyReinforcements(t *testing.T) {
	gs := compareCast(t, "Timely Reinforcements", func(gs *GameState) {
		gs.Seats[0].Life = 10
		addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	})
	if gs.Seats[0].Life != 16 || tokensOf(gs, 0) != 3 {
		t.Fatalf("behind on both: life %d (want 16), tokens %d (want 3)", gs.Seats[0].Life, tokensOf(gs, 0))
	}
	gs = compareCast(t, "Timely Reinforcements", func(gs *GameState) {
		addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	})
	if gs.Seats[0].Life != 40 || tokensOf(gs, 0) != 0 {
		t.Fatalf("ahead on both: life %d (want 40), tokens %d (want 0)", gs.Seats[0].Life, tokensOf(gs, 0))
	}
}

// Sibling: Sunset Revelry, "If an opponent has more life than you, you
// gain 4 life." (its other sentences are not read here).
func TestCompareOpponent_SunsetRevelryLife(t *testing.T) {
	gs := compareCast(t, "Sunset Revelry", func(gs *GameState) { gs.Seats[0].Life = 20 })
	if gs.Seats[0].Life != 24 {
		t.Fatalf("life %d, want 24", gs.Seats[0].Life)
	}
}
