package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1138 — instants/sorceries whose whole body is a bare Static anthem /
// parsed_tail resolved with no effect. Rows are verbatim prod
// ast_dataset.jsonl entries (export 2026-10-16), cast through CastSpell.
const bareBodyRows = `
{"name": "Overrun", "oracle_text": "Creatures you control get +3/+3 and gain trample until end of turn. (Each of those creatures can deal excess combat damage to the player or planeswalker it's attacking.)", "type_line": "Sorcery", "mana_cost": "{2}{G}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Overrun", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [3, 3], "layer": null}, "raw": "creatures you control get +3/+3 and gain trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Infest", "oracle_text": "All creatures get -2/-2 until end of turn.", "type_line": "Sorcery", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Infest", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [-2, -2, "all", "until_eot"], "layer": null}, "raw": "all creatures get -2/-2 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Parch", "oracle_text": "Choose one —\n• Parch deals 2 damage to any target.\n• Parch deals 4 damage to target blue creature.", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Parch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • ~ deals 2 damage to any target. ; • ~ deals 4 damage to target blue creature"], "layer": null}, "raw": "choose one — • ~ deals 2 damage to any target. ; • ~ deals 4 damage to target blue creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func castBare(t *testing.T, gs *GameState, name string, types ...string) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(bareBodyRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	card := &Card{Name: name, AST: ast, Types: types, Owner: 0, CMC: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 10
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
}

func TestBareBody_OverrunPumpsYourTeam(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	opp := addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
	castBare(t, gs, "Overrun", "sorcery")
	if p := gs.PowerOf(bear); p != 5 {
		t.Errorf("your creature after Overrun = %d power, want 5", p)
	}
	if p := gs.PowerOf(opp); p != 2 {
		t.Errorf("opponent's creature must not be pumped, power %d", p)
	}
}

func TestBareBody_InfestKillsTwoTwos(t *testing.T) {
	gs := newFixtureGame(t)
	addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
	big := addBattlefield(gs, 1, "Big", 5, 5, "creature")
	castBare(t, gs, "Infest", "sorcery")
	StateBasedActions(gs)
	if len(gs.Seats[0].Battlefield) != 0 || len(gs.Seats[1].Battlefield) != 1 || gs.Seats[1].Battlefield[0] != big {
		t.Errorf("Infest (-2/-2 to all) should kill both 2/2s and leave the 5/5")
	}
}

func TestBareBody_ParchModalDealsTwo(t *testing.T) {
	gs := newFixtureGame(t)
	life := gs.Seats[1].Life
	castBare(t, gs, "Parch", "instant")
	if got := life - gs.Seats[1].Life; got != 2 {
		t.Errorf("Parch (modal: 2 damage to any target) dealt %d to the opponent, want 2", got)
	}
}
