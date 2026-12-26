package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g801: Cosmogrand Zenith ("Whenever you cast your second spell
// each turn, choose one — create two 1/1 white Human Soldier creature
// tokens; or put a +1/+1 counter on each creature you control") never
// triggered. Row from the prod ast_dataset.jsonl.
const cosmograndZenithRow = `{"name": "Cosmogrand Zenith", "oracle_text": "Whenever you cast your second spell each turn, choose one —\n• Create two 1/1 white Human Soldier creature tokens.\n• Put a +1/+1 counter on each creature you control.", "type_line": "Creature — Human Soldier", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Cosmogrand Zenith", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your second spell each turn, choose one — • create two 1/1 white human soldier creature tokens. ; • put a +1/+1 counter on each creature you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast your second spell each turn, choose one — • create two 1/1 white human soldier creature tokens. ; • put a +1/+1 counter on each creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCosmograndZenith_SecondSpellEachTurn(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(cosmograndZenithRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Cosmogrand Zenith")
	if !ok {
		t.Fatal("no Cosmogrand Zenith row")
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 5, 0, "main"
	z := addBattlefield(gs, 0, "Cosmogrand Zenith", 2, 4, "creature", "human", "soldier")
	z.Card.AST = ast
	tokens := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() {
				n++
			}
		}
		return n
	}
	cast := func(name string) {
		gs.Seats[0].Turn.SpellsCast++
		fireObserverCastTriggers(gs, 0, &Card{Name: name, Owner: 0, Types: []string{"sorcery"}})
		DrainStack(gs)
	}
	cast("First")
	if n := tokens(); n != 0 {
		t.Fatalf("the first spell made %d tokens", n)
	}
	cast("Second")
	if n := tokens(); n != 2 {
		t.Fatalf("the second spell made %d tokens, want 2 Human Soldiers", n)
	}
	cast("Third")
	if n := tokens(); n != 2 {
		t.Fatalf("the third spell triggered Zenith again (%d tokens)", n)
	}
}
