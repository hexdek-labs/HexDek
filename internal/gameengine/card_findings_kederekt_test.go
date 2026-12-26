package gameengine

import (
	"github.com/hexdek/hexdek/internal/astload"
	"math/rand"
	"strings"
	"testing"
)

const auditKederektRow = `{"name": "Kederekt Parasite", "oracle_text": "Whenever an opponent draws a card, if you control a red permanent, you may have this creature deal 1 damage to that player.", "type_line": "Creature — Horror", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Kederekt Parasite", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you control a red permanent, you may have this creature deal 1 damage to that player"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent draws a card, if you control a red permanent, you may have this creature deal 1 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCardFindings_Kederekt(t *testing.T) {
	for _, tc := range []struct {
		name                                    string
		initiallyRed, finallyRed, phased, steal bool
		drawer, want                            int
	}{
		{"opponent_two_draws", true, true, false, false, 3, 2},
		{"own_draw", true, true, false, false, 0, 0},
		{"false_at_formation", false, true, false, false, 3, 0},
		{"false_at_resolution", true, false, false, false, 3, 0},
		{"phased_red", true, true, true, false, 3, 0},
		{"stack_controller", true, true, false, true, 3, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corpus, err := astload.LoadReader(strings.NewReader(auditKederektRow))
			if err != nil {
				t.Fatal(err)
			}
			ast, ok := corpus.Get("Kederekt Parasite")
			if !ok {
				t.Fatal("AST not found")
			}
			gs := NewGameState(4, rand.New(rand.NewSource(52)), nil)
			gs.EventPolicy = EventLogFull
			for _, s := range gs.Seats {
				s.Life = 40
			}
			src := &Permanent{Card: &Card{Name: "Kederekt Parasite", Owner: 0, TypeLine: "Creature — Horror", Types: []string{"creature", "horror"}, Colors: []string{"B"}, AST: ast, BasePower: 1, BaseToughness: 1}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
			red := &Permanent{Card: &Card{Name: "Red Enchantment", Owner: 0, TypeLine: "Enchantment", Types: []string{"enchantment"}, Colors: []string{"R"}}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}, PhasedOut: tc.phased}
			gs.Seats[0].Battlefield = []*Permanent{src}
			if tc.initiallyRed {
				gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, red)
			}
			for i := 0; i < 6; i++ {
				gs.Seats[tc.drawer].Library = append(gs.Seats[tc.drawer].Library, &Card{Name: "Draw card", Owner: tc.drawer, Types: []string{"land"}})
			}
			gs.InvalidateCharacteristicsCache()
			opened := BeginTriggerBatch(gs)
			DrawN(gs, tc.drawer, 2, nil)
			if gs.Seats[tc.drawer].Life != 40 {
				t.Error("AUDIT_MISMATCH: trigger resolved inside parent draw")
			}
			gs.Seats[0].Battlefield = []*Permanent{src}
			if tc.finallyRed {
				gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, red)
			}
			if tc.steal {
				src.Controller = 1
				gs.Seats[0].Battlefield = []*Permanent{red}
				gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, src)
			}
			gs.InvalidateCharacteristicsCache()
			EndTriggerBatch(gs, opened)
			for len(gs.Stack) > 0 {
				ResolveStackTop(gs)
			}
			for i, s := range gs.Seats {
				want := 40
				if i == tc.drawer {
					want -= tc.want
				}
				if s.Life != want {
					t.Errorf("AUDIT_MISMATCH: seat %d life=%d, want %d", i, s.Life, want)
				}
			}
			for _, e := range gs.EventLog {
				if e.Kind == "parser_gap" && e.Source == "Kederekt Parasite" {
					t.Error("AUDIT_MISMATCH: Kederekt emitted parser gap")
				}
			}
		})
	}
}
