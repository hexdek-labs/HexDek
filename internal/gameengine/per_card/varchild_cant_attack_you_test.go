package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r20 g1905 #436-#448: five Survivor tokens that Varchild made for
// seat 2 attacked Varchild's controller (seat 0), dealt 5 and took the
// monarchy. "Survivors your opponents control can't block, and they can't
// attack you or planeswalkers you control." Verbatim prod row, 4 seats.
func TestVarchildSurvivorsCantAttackYou(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(varchildRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get(varchildName)
	gs := newGame(t, 4)
	gs.Active = 0
	v := addPerm(gs, 0, varchildName, "legendary", "creature")
	v.Card.BasePower, v.Card.BaseToughness = 3, 1
	v.Card.AST = ast
	gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
		"source_seat": 0, "source_card": varchildName, "defender_seat": 2, "amount": 3, "source_perm": v,
	})
	gameengine.DrainStack(gs)

	// Seat 2's turn: only seat 0 (Varchild's controller) is left alive
	// among its opponents, so its Survivors have nobody they may attack.
	for _, s := range []int{1, 3} {
		gs.Seats[s].Lost = true
	}
	survivors := 0
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card != nil && cardIsSurvivor(p.Card) {
			p.SummoningSick = false // a later turn: they could attack
			survivors++
		}
	}
	if survivors != 3 {
		t.Fatalf("seat 2 has %d Survivors, want 3", survivors)
	}
	gs.Active, gs.Turn = 2, 21
	gs.Phase, gs.Step = "combat", "declare_attackers"
	declared := gameengine.DeclareAttackers(gs, 2)
	for _, p := range declared {
		if p.Card != nil && cardIsSurvivor(p.Card) {
			t.Errorf("a Survivor attacked Varchild's controller")
		}
	}
	// Control: with seat 3 alive too, the Survivors do attack, seat 3.
	gs.Seats[3].Lost = false
	for _, p := range gs.Seats[2].Battlefield {
		p.Tapped = false
	}
	n := 0
	for _, p := range gameengine.DeclareAttackers(gs, 2) {
		if p.Card != nil && cardIsSurvivor(p.Card) {
			n++
			if d, ok := gameengine.AttackerDefender(p); !ok || d == 0 {
				t.Errorf("a Survivor attacked seat %d, Varchild's controller", d)
			}
		}
	}
	if n == 0 {
		t.Errorf("no Survivor attacked with a legal defender available (test is vacuous)")
	}

	// Once Varchild leaves, its controller takes the Survivors and the
	// restriction lifts.
	gameengine.DestroyPermanent(gs, v, nil)
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && cardIsSurvivor(p.Card) && p.Flags[gameengine.CantAttackSeatFlag(0)] > 0 {
			t.Errorf("a Survivor still can't attack seat 0 after Varchild left")
		}
	}
}

const varchildRows = `{"name": "Varchild, Betrayer of Kjeldor", "oracle_text": "Whenever Varchild deals combat damage to a player, that player creates that many 1/1 red Survivor creature tokens.\nSurvivors your opponents control can't block, and they can't attack you or planeswalkers you control.\nWhen Varchild leaves the battlefield, gain control of all Survivors.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Varchild, Betrayer of Kjeldor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["varchild_betrayer_of_kjeldor"], "layer": null}, "raw": "<long-tail:varchild_betrayer_of_kjeldor>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
