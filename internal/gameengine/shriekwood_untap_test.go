package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1206 #693: Shriekwood Devourer's "Whenever you attack with one
// or more creatures, untap up to X lands, where X is the greatest power
// among those creatures" resolved as parsed_effect_residual and untapped
// nothing. Verbatim prod row.
const shriekwoodRow = `{"name": "Shriekwood Devourer", "oracle_text": "Trample\nWhenever you attack with one or more creatures, untap up to X lands, where X is the greatest power among those creatures.", "type_line": "Creature — Treefolk", "mana_cost": "{5}{G}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Shriekwood Devourer", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack_with", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["untap up to x lands, where x is the greatest power among those creatures"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack with one or more creatures, untap up to x lands, where x is the greatest power among those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestShriekwoodDevourer_UntapsLandsEqualToGreatestAttackerPower(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(shriekwoodRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Shriekwood Devourer")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 26, 0, "combat", "declare_attackers"
	sw := addBattlefield(gs, 0, "Shriekwood Devourer", 7, 5, "creature", "treefolk")
	sw.Card.AST = ast
	small := addBattlefield(gs, 0, "Small Attacker", 3, 3, "creature")
	big := addBattlefield(gs, 0, "Big Attacker", 5, 5, "creature")
	setPermFlag(small, flagAttacking, true)
	setPermFlag(big, flagAttacking, true)
	var lands []*Permanent
	for i := 0; i < 7; i++ {
		l := addBattlefield(gs, 0, "Forest", 0, 0, "land")
		l.Tapped = true
		lands = append(lands, l)
	}
	oppLand := addBattlefield(gs, 1, "Island", 0, 0, "land")
	oppLand.Tapped = true
	// Shriekwood stays home; the 5-power attacker sets X.
	fireYouAttackTriggers(gs, 0, []*Permanent{small, big})
	DrainStack(gs)
	untapped := 0
	for _, l := range lands {
		if !l.Tapped {
			untapped++
		}
	}
	if untapped != 5 {
		t.Fatalf("untapped %d lands, want 5 (greatest power among the attackers)", untapped)
	}
	if !oppLand.Tapped {
		t.Fatal("an opponent's land untapped")
	}
}
