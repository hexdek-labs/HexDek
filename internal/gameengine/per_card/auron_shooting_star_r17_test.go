package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod row.
const auronR17Row = `{"name": "Auron, Venerated Guardian", "oracle_text": "Vigilance\nShooting Star — Whenever Auron attacks, put a +1/+1 counter on it. When you do, exile target creature defending player controls with power less than Auron's power until Auron leaves the battlefield.", "type_line": "Legendary Creature — Human Spirit Samurai", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Auron, Venerated Guardian", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["shooting star - whenever ~ attacks, put a +1/+1 counter on it"], "layer": null}, "raw": "shooting star - whenever ~ attacks, put a +1/+1 counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, exile target creature defending player controls with power less than ~'s power until ~ leaves the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r17 g1601 #1825-#1829: Auron, Venerated Guardian attacked and its
// "put a +1/+1 counter on it. When you do, exile target creature defending
// player controls with power less than Auron's power until Auron leaves
// the battlefield" logged parsed_tail resolved=false: no counter, no
// exile.
func TestAuronR17_AttackCounterThenExileUntilItLeaves(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(auronR17Row))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Auron, Venerated Guardian")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 37, 0, "combat", "declare_attackers"
	auron := addPerm(gs, 0, "Auron, Venerated Guardian", "legendary", "creature", "human", "monk")
	auron.Card.AST = ast
	auron.Card.BasePower, auron.Card.BaseToughness = 2, 2
	two := addPerm(gs, 3, "Gremlin Pal", "creature", "gremlin")
	two.Card.BasePower, two.Card.BaseToughness = 2, 2
	big := addPerm(gs, 3, "Big Beast", "creature", "beast")
	big.Card.BasePower, big.Card.BaseToughness = 5, 5
	elsewhere := addPerm(gs, 1, "Other Seat Bear", "creature", "bear")
	elsewhere.Card.BasePower, elsewhere.Card.BaseToughness = 2, 2
	declare(auron)
	gameengine.SetAttackerDefender(auron, 3)
	fireAttack(gs, auron)
	gameengine.DrainStack(gs)
	if got := auron.Counters["+1/+1"]; got != 1 {
		t.Fatalf("Auron has %d +1/+1 counters after attacking, want 1", got)
	}
	inExile := func(c *gameengine.Card) bool {
		for _, e := range gs.Seats[3].Exile {
			if e == c {
				return true
			}
		}
		return false
	}
	if !inExile(two.Card) {
		t.Fatal("Auron (power 3 after its counter) did not exile the defending player's 2-power creature")
	}
	for _, p := range gs.Seats[1].Battlefield {
		if p == elsewhere {
			goto ok
		}
	}
	t.Fatal("a creature of a player Auron wasn't attacking was exiled")
ok:
	gameengine.DestroyPermanent(gs, auron, nil)
	gameengine.DrainStack(gs)
	back := false
	for _, p := range gs.Seats[3].Battlefield {
		back = back || p.Card == two.Card
	}
	if !back {
		t.Fatal("the exiled creature did not return when Auron left the battlefield")
	}
}
