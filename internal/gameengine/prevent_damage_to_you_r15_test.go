package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod rows.
const preventToYouRows = `{"name": "Sphere of Law", "oracle_text": "If a red source would deal damage to you, prevent 2 of that damage.", "type_line": "Enchantment", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sphere of Law", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a red source would deal damage to you", "prevent 2 of that damage"], "layer": null}, "raw": "if a red source would deal damage to you, prevent 2 of that damage"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Orbs of Warding", "oracle_text": "You have hexproof. (You can't be the target of spells or abilities your opponents control.)\nIf a creature would deal damage to you, prevent 1 of that damage.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Orbs of Warding", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "player_keyword_grant", "args": ["hexproof"], "layer": null}, "raw": "you have hexproof"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a creature would deal damage to you", "prevent 1 of that damage"], "layer": null}, "raw": "if a creature would deal damage to you, prevent 1 of that damage"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r15 g1405 #1540, #1722, #1724: S3 controlled Orbs of Warding ("If
// a creature would deal damage to you, prevent 1 of that damage") and
// took Fearless Pup's 1 and Wolfbitten Captive's 3 combat damage in full;
// the unprevented 1 also handed S1 the monarchy.
func TestOrbsOfWardingR15_PreventsOneDamageFromEachCreature(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(preventToYouRows))
	if err != nil {
		t.Fatal(err)
	}
	orbsAST, _ := corpus.Get("Orbs of Warding")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 33, 1, "combat", "combat_damage"
	orbs := addBattlefieldWithAST(gs, 3, "Orbs of Warding", 0, 0, orbsAST, "artifact")
	RegisterReplacementsForPermanent(gs, orbs)
	pup := addBattlefield(gs, 1, "Fearless Pup", 1, 1, "creature", "dog")
	captive := addBattlefield(gs, 1, "Wolfbitten Captive", 3, 3, "creature", "human", "werewolf")
	SetAttackerDefender(pup, 3)
	SetAttackerDefender(captive, 3)
	life := gs.Seats[3].Life
	DealCombatDamageStep(gs, []*Permanent{pup, captive}, map[*Permanent][]*Permanent{}, false)
	if got := life - gs.Seats[3].Life; got != 2 {
		t.Fatalf("S3 lost %d life, want 2 (1 prevented from each creature: 0 + 2)", got)
	}
	// Damage to another player is not prevented.
	SetAttackerDefender(captive, 2)
	life2 := gs.Seats[2].Life
	DealCombatDamageStep(gs, []*Permanent{captive}, map[*Permanent][]*Permanent{}, false)
	if got := life2 - gs.Seats[2].Life; got != 3 {
		t.Fatalf("S2 lost %d life, want 3 (Orbs protects only its controller)", got)
	}
}

// Sphere of Law: "If a red source would deal damage to you, prevent 2 of
// that damage." Same shape, colour-scoped source.
func TestSphereOfLawR15_PreventsTwoFromRedSources(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(preventToYouRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sphere of Law")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 20, 1, "combat", "combat_damage"
	sphere := addBattlefieldWithAST(gs, 3, "Sphere of Law", 0, 0, ast, "enchantment")
	RegisterReplacementsForPermanent(gs, sphere)
	red := addBattlefield(gs, 1, "Red Beast", 3, 3, "creature")
	red.Card.Colors = []string{"R"}
	green := addBattlefield(gs, 1, "Green Beast", 3, 3, "creature")
	green.Card.Colors = []string{"G"}
	SetAttackerDefender(red, 3)
	SetAttackerDefender(green, 3)
	life := gs.Seats[3].Life
	DealCombatDamageStep(gs, []*Permanent{red, green}, map[*Permanent][]*Permanent{}, false)
	if got := life - gs.Seats[3].Life; got != 4 {
		t.Fatalf("S3 lost %d life, want 4 (red 3-2=1, green 3)", got)
	}
}
