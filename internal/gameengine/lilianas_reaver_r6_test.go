package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g503 #1902: Liliana's Reaver's combat-damage trigger ("that
// player discards a card and you create a tapped 2/2 black Zombie creature
// token") resolved as a residual doing nothing. Row as exported by
// scripts/export_ast_dataset.py.
const reaverRow = `{"name": "Liliana's Reaver", "oracle_text": "Deathtouch\nWhenever this creature deals combat damage to a player, that player discards a card and you create a tapped 2/2 black Zombie creature token.", "type_line": "Creature \u2014 Zombie", "ast": {"__ast_type__": "CardAST", "name": "Liliana's Reaver", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player discards a card and you create a tapped 2/2 black zombie creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, that player discards a card and you create a tapped 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestLilianasReaver_DamagedPlayerDiscardsAndYouGetAZombie(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	corpus, err := astload.LoadReader(strings.NewReader(reaverRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Liliana's Reaver")
	if !ok {
		t.Fatal("row not loaded")
	}
	reaver := addBattlefield(gs, 0, "Liliana's Reaver", 4, 3, "creature", "zombie")
	reaver.Card.AST = ast
	for _, n := range []string{"H1", "H2", "H3"} {
		gs.Seats[1].Hand = append(gs.Seats[1].Hand, &Card{Name: n, Owner: 1, Types: []string{"sorcery"}})
	}
	attackers := DeclareAttackers(gs, 0)
	if len(attackers) != 1 {
		t.Fatalf("%d attackers, want the Reaver", len(attackers))
	}
	DealCombatDamageStep(gs, attackers, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := len(gs.Seats[1].Hand); got != 2 {
		t.Fatalf("damaged player's hand %d, want 2 (discarded one)", got)
	}
	zombies := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p != reaver && p.IsToken() && cardHasType(p.Card, "zombie") {
			zombies++
			if !p.Tapped {
				t.Fatal("the Zombie token should enter tapped")
			}
		}
	}
	if zombies != 1 {
		t.Fatalf("%d Zombie tokens, want 1", zombies)
	}
}
