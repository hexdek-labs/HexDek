package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g804: Diregraf Colossus ("Whenever you cast a Zombie spell,
// create a tapped 2/2 black Zombie creature token") made nothing when
// Varina, a Zombie, was cast. The raw cast-trigger reader knew only
// card-type and colour spell filters. Row from the prod ast_dataset.jsonl.
const diregrafColossusRow = `{"name": "Diregraf Colossus", "oracle_text": "This creature enters with a +1/+1 counter on it for each Zombie card in your graveyard.\nWhenever you cast a Zombie spell, create a tapped 2/2 black Zombie creature token.", "type_line": "Creature — Zombie Giant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Diregraf Colossus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "+1/+1", "for_each:zombie card in your graveyard"], "layer": null}, "raw": "this creature enters with a +1/+1 counter on it for each zombie card in your graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["zombie"], "color": ["B"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": true}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a zombie spell, create a tapped 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestDiregrafColossus_ZombieSpellMakesAZombie(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(diregrafColossusRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Diregraf Colossus")
	if !ok {
		t.Fatal("no Diregraf Colossus row")
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 5, 0, "main"
	dc := addBattlefield(gs, 0, "Diregraf Colossus", 2, 2, "creature", "zombie", "giant")
	dc.Card.AST = ast
	zombies := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && p.Tapped && cardHasType(p.Card, "zombie") {
				n++
			}
		}
		return n
	}
	fireObserverCastTriggers(gs, 0, &Card{Name: "Elvish Visionary", Owner: 0, Types: []string{"creature", "elf"}})
	DrainStack(gs)
	if n := zombies(); n != 0 {
		t.Fatalf("an Elf spell made %d Zombies", n)
	}
	fireObserverCastTriggers(gs, 0, &Card{Name: "Varina, Lich Queen", Owner: 0, Types: []string{"legendary", "creature", "zombie", "wizard"}})
	DrainStack(gs)
	if n := zombies(); n != 1 {
		t.Fatalf("a Zombie spell made %d tapped Zombies, want 1", n)
	}
	fireObserverCastTriggers(gs, 1, &Card{Name: "Opp Zombie", Owner: 1, Types: []string{"creature", "zombie"}})
	DrainStack(gs)
	if n := zombies(); n != 1 {
		t.Fatal("an opponent's Zombie spell must not trigger 'whenever you cast'")
	}
}
