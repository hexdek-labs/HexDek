package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 (g306 #710/#912/#980, g305 #234/#241/#405): Witty Roastmaster
// ("Alliance — Whenever another creature you control enters, this
// creature deals 1 damage to each opponent") and Weftstalker Ardent
// ("Whenever another creature or artifact you control enters, ...") never
// triggered. Rows are verbatim prod ast_dataset.jsonl entries.
const observerAWRows = `
{"name": "Witty Roastmaster", "oracle_text": "Alliance — Whenever another creature you control enters, this creature deals 1 damage to each opponent.", "type_line": "Creature — Devil Citizen", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Witty Roastmaster", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["alliance - whenever another creature you control enters, this creature deals 1 damage to each opponent"], "layer": null}, "raw": "alliance - whenever another creature you control enters, this creature deals 1 damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Weftstalker Ardent", "oracle_text": "Whenever another creature or artifact you control enters, this creature deals 1 damage to each opponent.\nWarp {R} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)", "type_line": "Creature — Drix Artificer", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Weftstalker Ardent", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_or_artifact_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature or artifact you control enters, this creature deals 1 damage to each opponent"}, {"__ast_type__": "Keyword", "name": "warp", "args": ["{r}"], "raw": "warp {r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func observerAWGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(observerAWRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(3, rand.New(rand.NewSource(17)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	obs := addCreature(gs, 0, name, 2, 2)
	obs.Card.AST = ast
	return gs, obs
}

func enterNow(gs *GameState, p *Permanent) {
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
}

func TestObserverAbilityWord_WittyRoastmaster(t *testing.T) {
	gs, _ := observerAWGame(t, "Witty Roastmaster")
	enterNow(gs, addCreature(gs, 1, "Opponent's Bear", 2, 2))
	if gs.Seats[1].Life != 20 || gs.Seats[2].Life != 20 {
		t.Fatalf("an opponent's creature triggered Alliance (life %d/%d)", gs.Seats[1].Life, gs.Seats[2].Life)
	}
	enterNow(gs, addCreature(gs, 0, "Gremlin", 2, 2))
	if gs.Seats[1].Life != 19 || gs.Seats[2].Life != 19 {
		t.Fatalf("opponent life %d/%d after another creature entered under its controller, want 19/19", gs.Seats[1].Life, gs.Seats[2].Life)
	}
}

func TestObserverAbilityWord_WeftstalkerArtifact(t *testing.T) {
	gs, _ := observerAWGame(t, "Weftstalker Ardent")
	mox := addCreature(gs, 0, "Mox Opal", 0, 0)
	mox.Card.Types = []string{"artifact"}
	enterNow(gs, mox)
	if gs.Seats[1].Life != 19 || gs.Seats[2].Life != 19 {
		t.Fatalf("opponent life %d/%d after an artifact entered, want 19/19", gs.Seats[1].Life, gs.Seats[2].Life)
	}
	land := addCreature(gs, 0, "Forest", 0, 0)
	land.Card.Types = []string{"land"}
	enterNow(gs, land)
	if gs.Seats[1].Life != 19 {
		t.Fatalf("a land (neither creature nor artifact) triggered Weftstalker (life %d)", gs.Seats[1].Life)
	}
}
