package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Deathtouch and lifelink apply to any damage their source deals, not only
// combat damage (CR 702.2b, 702.15b). The generic Damage resolver skipped
// both, so a pinger with deathtouch and lifelink (an equipped Prodigal
// Pyromancer) left a 6/4 alive and gained nothing. Real row, production
// ActivateAbility, four seats; the pinger's keywords are granted the way
// an Equipment grants them.
func TestNoncombatDamage_DeathtouchAndLifelink(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(noncombatKeywordRows))
	if err != nil {
		t.Fatal(err)
	}
	pyroAST, _ := corpus.Get("Prodigal Pyromancer")
	wurmAST, _ := corpus.Get("Craw Wurm")
	ping := -1
	for i, ab := range pyroAST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(strings.ToLower(a.Raw), "damage") {
			ping = i
		}
	}
	if ping < 0 {
		t.Fatal("no ping ability in the row")
	}
	for _, kws := range [][]string{{"deathtouch", "lifelink"}, nil} {
		gs := NewGameState(4, rand.New(rand.NewSource(31)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		for i := range gs.Seats {
			gs.Seats[i].Life = 40
		}
		pyro := &Permanent{Card: &Card{Name: "Prodigal Pyromancer", AST: pyroAST, Owner: 0, Types: []string{"creature", "human", "wizard"}, BasePower: 1, BaseToughness: 1},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}, GrantedAbilities: kws}
		wurm := &Permanent{Card: &Card{Name: "Craw Wurm", AST: wurmAST, Owner: 1, Types: []string{"creature", "wurm"}, BasePower: 6, BaseToughness: 4},
			Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, pyro)
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, wurm)
		gs.InvalidateCharacteristicsCache()
		if err := ActivateAbility(gs, 0, pyro, ping, []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1}}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		DrainStack(gs)
		StateBasedActions(gs)
		dead := true
		for _, p := range gs.Seats[1].Battlefield {
			if p == wurm {
				dead = false
			}
		}
		if kws != nil {
			if !dead {
				t.Errorf("deathtouch ping: Craw Wurm still alive with %d damage", wurm.MarkedDamage)
			}
			if gs.Seats[0].Life != 41 {
				t.Errorf("lifelink ping: seat 0 at %d life, want 41", gs.Seats[0].Life)
			}
		} else {
			if dead || wurm.MarkedDamage != 1 {
				t.Errorf("plain ping: Craw Wurm dead=%v damage=%d, want alive with 1", dead, wurm.MarkedDamage)
			}
			if gs.Seats[0].Life != 40 {
				t.Errorf("plain ping: seat 0 at %d life, want 40", gs.Seats[0].Life)
			}
		}
	}
}

const noncombatKeywordRows = `{"name": "Prodigal Pyromancer", "oracle_text": "{T}: This creature deals 1 damage to any target.", "type_line": "Creature — Human Wizard", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Prodigal Pyromancer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Craw Wurm", "oracle_text": "", "type_line": "Creature — Wurm", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Craw Wurm", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
