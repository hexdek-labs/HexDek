package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1703 #1442-#1456: Sin's attack trigger (a per_card handler that
// runs inside the attack dispatch) created a Horizon Explorer token, which
// then fired "whenever you attack a player" for that same declaration and
// made a Lander. A permanent that enters after attackers are declared
// never saw the declaration (CR 508.1m, 603.2). Verbatim prod row, 4 seats.
func TestEnteredAfterAttackDeclarationNoYouAttack(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(youAttackSnapshotRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Horizon Explorer")
	explorer := func(gs *GameState) *Permanent {
		p := &Permanent{Card: &Card{Name: "Horizon Explorer", AST: ast, Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		return p
	}
	fired := func(gs *GameState) int {
		n := 0
		for _, e := range gs.EventLog {
			if e.Kind == "trigger_fires" && e.Source == "Horizon Explorer" && e.Details["event"] == "you_attack" {
				n++
			}
		}
		return n
	}
	for _, already := range []bool{true, false} {
		gs := NewGameState(4, rand.New(rand.NewSource(18)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 40, "combat", "declare_attackers"
		if already {
			explorer(gs) // on the battlefield when attackers are declared
		}
		sin := &Permanent{Card: &Card{Name: "Sin, Spira's Punishment", Owner: 0, Types: []string{"creature"}, BasePower: 7, BaseToughness: 7},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, sin)
		setPermFlag(sin, flagAttacking, true)
		setAttackerDefender(sin, 2)
		oldHook := TriggerHook
		made := false
		TriggerHook = func(gs *GameState, event string, ctx map[string]interface{}) {
			if event == "creature_attacks" && !made {
				made = true
				explorer(gs) // the attack handler makes a Horizon Explorer
			}
		}
		fireAttackTriggers(gs, 0, []*Permanent{sin})
		TriggerHook = oldHook
		want := 0
		if already {
			want = 1
		}
		if got := fired(gs); got != want {
			t.Errorf("Explorer on the battlefield before the declaration=%v: you_attack fired %d times, want %d", already, got, want)
		}
	}
}

const youAttackSnapshotRows = `{"name": "Horizon Explorer", "oracle_text": "Lands you control enter untapped.\nWhenever you attack a player, create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")", "type_line": "Creature — Insect Scout", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Horizon Explorer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "lands_enter_untapped", "args": [], "layer": null}, "raw": "lands you control enter untapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["lander"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack a player, create a lander token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
