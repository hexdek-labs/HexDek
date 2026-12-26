package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1003 #435 / g1004 #1675: Rise of the Dread Marn ("Create X
// 2/2 black Zombie Berserker creature tokens, where X is the number of
// nontoken creatures that died this turn") made a token with no creature
// dead that turn. "nontoken creatures that died this turn" was not a
// count phrase the engine read, so X fell to the 1-token default. Row is
// the verbatim prod entry.
const riseOfTheDreadMarnRow = `{"name": "Rise of the Dread Marn", "oracle_text": "Create X 2/2 black Zombie Berserker creature tokens, where X is the number of nontoken creatures that died this turn.\nForetell {B} (During your turn, you may pay {2} and exile this card from your hand face down. Cast it on a later turn for its foretell cost.)", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rise of the Dread Marn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [2, 2], "types": ["zombie", "berserker"], "color": ["B"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create x 2/2 black zombie berserker creature tokens, where x is the number of nontoken creatures that died this turn"}, {"__ast_type__": "Keyword", "name": "foretell", "args": ["{b}"], "raw": "foretell {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func riseCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(riseOfTheDreadMarnRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Rise of the Dread Marn")
	if !ok {
		t.Fatal("no Rise of the Dread Marn row")
	}
	return &Card{Name: "Rise of the Dread Marn", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{2}{B}", CMC: 3, Colors: []string{"B"}}
}

func countZombieBerserkers(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && hasType(p, "berserker") {
			n++
		}
	}
	return n
}

func castRise(t *testing.T, gs *GameState) {
	t.Helper()
	card := riseCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
}

func TestRiseOfTheDreadMarn_NoDeathsNoTokens(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 22, 1, "beginning", "draw"
	castRise(t, gs)
	if n := countZombieBerserkers(gs, 0); n != 0 {
		t.Fatalf("%d Zombie Berserkers with no creature dead this turn, want 0", n)
	}
}

func TestRiseOfTheDreadMarn_CountsOnlyNontokenDeaths(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 22, 0, "main", "precombat_main"
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	elk := addBattlefield(gs, 3, "Elk", 3, 3, "creature")
	spirit := addBattlefield(gs, 1, "Spirit", 1, 1, "creature", "token")
	DestroyPermanent(gs, bear, nil)
	DestroyPermanent(gs, elk, nil)
	DestroyPermanent(gs, spirit, nil)
	castRise(t, gs)
	if n := countZombieBerserkers(gs, 0); n != 2 {
		t.Fatalf("%d Zombie Berserkers after two nontoken and one token creature died, want 2", n)
	}
}
