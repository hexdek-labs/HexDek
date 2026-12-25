package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 g302 #665-666: Loyal Apprentice ("Lieutenant — At the beginning
// of combat on your turn, if you control your commander, create a 1/1
// colorless Thopter artifact creature token with flying") never triggered:
// the begin-combat walk did not unwrap ability-word triggers. Row is the
// verbatim prod ast_dataset.jsonl entry.
const loyalApprenticeRow = `
{"name": "Loyal Apprentice", "oracle_text": "Haste\nLieutenant — At the beginning of combat on your turn, if you control your commander, create a 1/1 colorless Thopter artifact creature token with flying. That token gains haste until end of turn.", "type_line": "Creature — Human Artificer", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Loyal Apprentice", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["lieutenant", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control your commander"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["thopter"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, if you control your commander, create a 1/1 colorless thopter artifact creature token with flying"}], "layer": null}, "raw": "lieutenant - at the beginning of combat on your turn, if you control your commander, create a 1/1 colorless thopter artifact creature token with flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that token gains haste until end of turn"], "layer": null}], "layer": null}, "raw": "that token gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func loyalApprenticeGame(t *testing.T, withCommander bool) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(loyalApprenticeRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Loyal Apprentice")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(15)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "beginning_of_combat"
	gs.CommanderFormat = true
	gs.Seats[0].CommanderNames = []string{"Ragost, Deft Gastronaut"}
	if withCommander {
		addCreature(gs, 0, "Ragost, Deft Gastronaut", 2, 2)
	}
	la := addCreature(gs, 0, "Loyal Apprentice", 2, 1)
	la.Card.AST = ast
	fireBeginningOfCombatTriggers(gs, 0)
	DrainStack(gs)
	return gs
}

func thopters(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestLoyalApprentice_LieutenantMakesThopter(t *testing.T) {
	if n := thopters(loyalApprenticeGame(t, true)); n != 1 {
		t.Fatalf("%d tokens at beginning of combat with the commander out, want 1 Thopter", n)
	}
}

func TestLoyalApprentice_NoCommanderNoThopter(t *testing.T) {
	if n := thopters(loyalApprenticeGame(t, false)); n != 0 {
		t.Fatalf("%d tokens without the commander, want 0", n)
	}
}
