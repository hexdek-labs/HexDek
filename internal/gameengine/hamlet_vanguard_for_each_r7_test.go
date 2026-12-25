package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r7 g606: Hamlet Vanguard ("enters with two +1/+1 counters on it for
// each other nontoken Human you control") entered with 3 counters beside
// three other nontoken Humans; it should get 6. The exporter stamps the
// count as "var" with a for_each phrase and drops the "two". Row from the
// prod ast_dataset.jsonl.
const hamletVanguardRow = `{"name": "Hamlet Vanguard", "oracle_text": "Ward {2} (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)\nThis creature enters with two +1/+1 counters on it for each other nontoken Human you control.", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hamlet Vanguard", "abilities": [{"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "+1/+1", "for_each:other nontoken human you control"], "layer": null}, "raw": "this creature enters with two +1/+1 counters on it for each other nontoken human you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestHamletVanguard_TwoCountersPerHuman(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(hamletVanguardRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Hamlet Vanguard")
	if !ok {
		t.Fatal("no AST row for Hamlet Vanguard")
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	for _, n := range []string{"Veteran Ice Climber", "Rafiq", "Faramir"} {
		addBattlefield(gs, 0, n, 2, 2, "creature", "human")
	}
	tok := addBattlefield(gs, 0, "Human Soldier Token", 1, 1, "creature", "human")
	tok.Card.Types = append(tok.Card.Types, "token")
	addBattlefield(gs, 0, "Elf", 1, 1, "creature", "elf")
	hv := addBattlefield(gs, 0, "Hamlet Vanguard", 1, 1, "creature", "human")
	hv.Card.AST = ast
	ApplyStaticETBCounters(gs, hv)
	if got := hv.Counters["+1/+1"]; got != 6 {
		t.Fatalf("Hamlet Vanguard entered with %d +1/+1 counters, want 6 (two for each of three other nontoken Humans)", got)
	}
}
