package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220: True-Name Nemesis ("As this creature enters, choose a player.
// This creature has protection from the chosen player.") kept no choice
// and its protection static had no reader. Row is the verbatim prod
// ast_dataset.jsonl entry.
const trueNameNemesisRow = `
{"name": "True-Name Nemesis", "oracle_text": "As this creature enters, choose a player.\nThis creature has protection from the chosen player.", "type_line": "Creature — Merfolk Rogue", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "True-Name Nemesis", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_player", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a player"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_protection_from_chosen_player", "args": [], "layer": null}, "raw": "this creature has protection from the chosen player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestTrueNameNemesis_ProtectionFromChosenPlayer(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(trueNameNemesisRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("True-Name Nemesis")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(3, rand.New(rand.NewSource(13)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	addCreature(gs, 1, "Grizzly Bears", 2, 2)
	giant := addCreature(gs, 2, "Craw Wurm", 6, 4)
	bear1 := gs.Seats[1].Battlefield[0]
	tnn := addCreature(gs, 0, "True-Name Nemesis", 3, 1)
	tnn.Card.AST = ast
	FirePermanentETBTriggers(gs, tnn)
	DrainStack(gs)

	if got := chosenPlayerOf(tnn); got != 2 {
		t.Fatalf("chose seat %d, want 2 (the opponent with the most creature power)", got)
	}
	if CanBeTargetedBy(gs, tnn, 2) {
		t.Fatal("the chosen player can target True-Name Nemesis")
	}
	if !CanBeTargetedBy(gs, tnn, 1) {
		t.Fatal("a player who was not chosen cannot target True-Name Nemesis")
	}
	if !attackerHasProtectionFromGS(gs, tnn, giant) {
		t.Fatal("the chosen player's creature is not stopped by the protection (blocking / damage)")
	}
	if attackerHasProtectionFromGS(gs, tnn, bear1) {
		t.Fatal("protection applied to a creature of a player who was not chosen")
	}
	if got := PreventDamageToPermanent(gs, tnn, 6, giant); got != 0 {
		t.Fatalf("%d damage from the chosen player's creature got through, want 0", got)
	}
}
