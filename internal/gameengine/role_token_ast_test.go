package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "create a Monster Role token attached to another target creature you
// control" (Syr Armont, the Redeemer) exported as CreateToken{types:
// ["monster role"]} with the attachment dropped, so a plain token entered
// attached to nothing. Row is the verbatim prod entry.
const syrArmontRow = `{"name": "Syr Armont, the Redeemer", "oracle_text": "When Syr Armont enters, create a Monster Role token attached to another target creature you control. (If you control another Role on it, put that one into the graveyard. Enchanted creature gets +1/+1 and has trample.)\nEnchanted creatures you control get +1/+1.", "type_line": "Legendary Creature \u2014 Human Knight", "mana_cost": "{3}{G}{W}", "cmc": 5.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Syr Armont, the Redeemer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["monster role"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when syr armont enters, create a monster role token attached to another target creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribal_anthem_get", "args": ["enchanted creature", 1, 1], "layer": null}, "raw": "enchanted creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestRoleToken_SyrArmontAttachesMonsterToAnotherCreature(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(syrArmontRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Syr Armont, the Redeemer")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 2, "main", "precombat_main"
	bear := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	addBattlefield(gs, 3, "Opposing Bears", 5, 5, "creature")
	armont := addBattlefield(gs, 2, "Syr Armont, the Redeemer", 4, 4, "legendary", "creature")
	armont.Card.AST = ast
	FirePermanentETBTriggers(gs, armont)
	DrainStack(gs)

	var role *Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsToken() {
			if role != nil {
				t.Fatal("more than one token created")
			}
			role = p
		}
	}
	if role == nil || !role.IsRole() || role.Card.Name != "Monster" {
		t.Fatalf("no Monster Role created (got %+v)", role)
	}
	if role.AttachedTo != bear {
		t.Fatalf("Monster Role attached to %v, want the other creature (Grizzly Bears)", role.AttachedTo)
	}
	if !gs.HasKeywordOf(bear, "trample") {
		t.Fatal("the Bears don't have trample from the Monster Role")
	}
}
