package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1136 — Nessian Wilds Ravager, Ulrich and Polukranos recorded fight
// damage as an unread "damage_marked" counter, so the fights dealt
// nothing. Nessian row is verbatim prod ast_dataset.jsonl (2026-10-16).
const fightDamageRows = `
{"name": "Nessian Wilds Ravager", "oracle_text": "Tribute 6 (As this creature enters, an opponent of your choice may put six +1/+1 counters on it.)\nWhen this creature enters, if tribute wasn't paid, you may have this creature fight another target creature. (Each deals damage equal to its power to the other.)", "type_line": "Creature — Hydra", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Nessian Wilds Ravager", "abilities": [{"__ast_type__": "Keyword", "name": "tribute", "args": [6], "raw": "tribute 6"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if tribute wasn't paid, you may have this creature fight another target creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if tribute wasn't paid, you may have this creature fight another target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestFightDamage_NessianKillsItsTarget(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(fightDamageRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := newGame(t, 2)
	victim := addPerm(gs, 1, "Hill Giant", "creature", "giant")
	victim.Card.BasePower, victim.Card.BaseToughness = 3, 3
	ast, _ := corpus.Get("Nessian Wilds Ravager")
	card := &gameengine.Card{Name: "Nessian Wilds Ravager", AST: ast, Types: []string{"creature", "hydra"},
		Owner: 0, BasePower: 6, BaseToughness: 6, CMC: 6}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 10
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == victim {
			t.Fatalf("Hill Giant survived a fight with a 6/6 (marked damage %d)", victim.MarkedDamage)
		}
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card && p.MarkedDamage != 3 {
			t.Errorf("Nessian marked damage = %d, want 3 (the Giant hits back)", p.MarkedDamage)
		}
	}
}

func TestFightDamage_UlrichBackFaceFightDealsDamage(t *testing.T) {
	gs := newGame(t, 2)
	ulrich := addPerm(gs, 0, "Ulrich, Uncontested Alpha", "legendary", "creature", "werewolf")
	ulrich.Card.BasePower, ulrich.Card.BaseToughness = 6, 6
	victim := addPerm(gs, 1, "Hill Giant", "creature", "giant")
	victim.Card.BasePower, victim.Card.BaseToughness = 3, 3
	ulrichBackFight(gs, ulrich)
	if victim.MarkedDamage != 6 || ulrich.MarkedDamage != 3 {
		t.Errorf("after Ulrich's fight: Giant marked %d (want 6), Ulrich marked %d (want 3)",
			victim.MarkedDamage, ulrich.MarkedDamage)
	}
}
