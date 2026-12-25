package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 / #1428: a triggered ability behind a flavor-word prefix ("Fire
// Breath — When this creature enters, it deals 4 damage to each opponent",
// "Siege Monster — When this creature enters, roll a d20") was exported as
// a bare Static{parsed_tail}, which never triggers. Rows are verbatim prod
// ast_dataset.jsonl entries.
const abilityWordTailRows = `
{"name": "Earth-Cult Elemental", "oracle_text": "Siege Monster — When this creature enters, roll a d20.\n1—9 | Each player sacrifices a permanent of their choice.\n10—19 | Each opponent sacrifices a permanent of their choice.\n20 | Each opponent sacrifices two permanents of their choice.", "type_line": "Creature — Elemental", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Earth-Cult Elemental", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["siege monster - when this creature enters, roll a d20"], "layer": null}, "raw": "siege monster - when this creature enters, roll a d20"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "1-9 | each player sacrifices a permanent of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "10-19 | each opponent sacrifices a permanent of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "20 | each opponent sacrifices two permanents of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Endrider Spikespitter", "oracle_text": "Reach\nStart your engines! (If you have no speed, it starts at 1. It increases once on each of your turns when an opponent loses life. Max speed is 4.)\nMax speed — At the beginning of your upkeep, exile the top card of your library. You may play that card this turn.", "type_line": "Creature — Human Mercenary", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Endrider Spikespitter", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Keyword", "name": "start your engines!", "args": [], "raw": "start your engines!"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["max speed - at the beginning of your upkeep, exile the top card of your library"], "layer": null}, "raw": "max speed - at the beginning of your upkeep, exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_exiled", "args": ["this_turn"], "layer": null}], "layer": null}, "raw": "you may play that card this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Red Dragon", "oracle_text": "Flying\nFire Breath — When this creature enters, it deals 4 damage to each opponent.", "type_line": "Creature — Dragon", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Red Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["fire breath - when this creature enters, it deals 4 damage to each opponent"], "layer": null}, "raw": "fire breath - when this creature enters, it deals 4 damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func abilityWordTailPerm(t *testing.T, gs *GameState, name string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(abilityWordTailRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	p := addCreature(gs, 0, name, 4, 4)
	p.Card.AST = ast
	return p
}

func TestAbilityWordTail_RedDragonFireBreath(t *testing.T) {
	gs := NewGameState(3, rand.New(rand.NewSource(2)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	dragon := abilityWordTailPerm(t, gs, "Red Dragon")
	FirePermanentETBTriggers(gs, dragon)
	DrainStack(gs)
	if gs.Seats[1].Life != 16 || gs.Seats[2].Life != 16 {
		t.Fatalf("opponent life %d/%d after Fire Breath, want 16/16", gs.Seats[1].Life, gs.Seats[2].Life)
	}
	if gs.Seats[0].Life != 20 {
		t.Fatalf("controller life %d, want 20", gs.Seats[0].Life)
	}
}

func TestAbilityWordTail_EarthCultElementalRollsItsTable(t *testing.T) {
	gs := NewGameState(2, nil, nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	// Seed whose first d20 is in 10-19: each opponent sacrifices a permanent.
	for seed := int64(1); ; seed++ {
		if r := rand.New(rand.NewSource(seed)).Intn(20) + 1; r >= 10 && r <= 19 {
			gs.Rng = rand.New(rand.NewSource(seed))
			break
		}
	}
	elemental := abilityWordTailPerm(t, gs, "Earth-Cult Elemental")
	addCreature(gs, 1, "Grizzly Bears", 2, 2)
	FirePermanentETBTriggers(gs, elemental)
	DrainStack(gs)
	if n := len(gs.Seats[1].Battlefield); n != 0 {
		t.Fatalf("opponent still controls %d permanents after a 10-19 roll, want 0", n)
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p == elemental {
			found = true
		}
	}
	if !found {
		t.Fatal("a 10-19 roll made Earth-Cult Elemental's controller sacrifice (that is the 1-9 row)")
	}
}
