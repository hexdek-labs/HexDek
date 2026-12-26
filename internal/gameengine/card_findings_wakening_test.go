package gameengine

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"math/rand"
	"strings"
	"testing"
)

// Verbatim row from the corpus used by the gameplay audit.
const auditWakeningRow = `{"name": "Wakening Sun's Avatar", "oracle_text": "When this creature enters, if you cast it from your hand, destroy all non-Dinosaur creatures.", "type_line": "Creature — Dinosaur Avatar", "mana_cost": "{5}{W}{W}{W}", "cmc": 8.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wakening Sun's Avatar", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you cast it from your hand"]}, "body": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "non", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if you cast it from your hand, destroy all non-dinosaur creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCardFindings_Wakening(t *testing.T) {
	for _, castFromHand := range []bool{true, false} {
		t.Run(map[bool]string{true: "cast_from_hand", false: "not_cast_from_hand"}[castFromHand], func(t *testing.T) {
			corpus, err := astload.LoadReader(strings.NewReader(auditWakeningRow))
			if err != nil {
				t.Fatal(err)
			}
			ast, ok := corpus.Get("Wakening Sun's Avatar")
			if !ok {
				t.Fatal("AST not found")
			}
			gs := NewGameState(4, rand.New(rand.NewSource(51)), nil)
			gs.EventPolicy = EventLogFull
			for _, s := range gs.Seats {
				s.Life = 40
			}
			add := func(seat int, name, line string, types []string) *Permanent {
				p := &Permanent{Card: &Card{Name: name, Owner: seat, TypeLine: line, Types: types, BasePower: 4, BaseToughness: 4}, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
				gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
				return p
			}
			src := add(0, "Wakening Sun's Avatar", "Creature — Dinosaur Avatar", []string{"creature", "dinosaur", "avatar"})
			src.Card.AST = ast
			// Both were cast, but only one was cast from the hand.
			src.Flags["was_cast"] = 1
			if castFromHand {
				src.Flags["cast_from_hand"] = 1
			}
			bear := add(1, "Bear", "Creature — Bear", []string{"creature", "bear"})
			own := add(0, "Own Bear", "Creature — Bear", []string{"creature", "bear"})
			dino := add(2, "Dinosaur", "Creature — Dinosaur", []string{"creature", "dinosaur"})
			land := add(1, "Forest", "Land — Forest", []string{"land", "forest"})
			rock := add(3, "Rock", "Artifact", []string{"artifact"})
			walker := add(2, "Walker", "Planeswalker", []string{"planeswalker"})
			walker.Counters["loyalty"] = 3
			phased := add(3, "Phased Bear", "Creature — Bear", []string{"creature", "bear"})
			phased.PhasedOut = true
			changeling := add(2, "Changeling", "Creature — Shapeshifter", []string{"creature", "shapeshifter"})
			changeling.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "changeling"}}}
			gs.InvalidateCharacteristicsCache()
			var trig *gameast.Triggered
			for _, a := range ast.Abilities {
				if tr, ok := a.(*gameast.Triggered); ok {
					trig = tr
					break
				}
			}
			if trig == nil {
				t.Fatal("missing ETB trigger")
			}
			opened := BeginTriggerBatch(gs)
			PushTriggeredAbilityNode(gs, src, trig)
			EndTriggerBatch(gs, opened)
			for len(gs.Stack) > 0 {
				ResolveStackTop(gs)
			}
			present := func(p *Permanent) bool {
				for _, q := range gs.Seats[p.Controller].Battlefield {
					if q == p {
						return true
					}
				}
				return false
			}
			for _, p := range []*Permanent{src, dino, land, rock, walker, phased, changeling} {
				if !present(p) {
					t.Errorf("AUDIT_MISMATCH: %s incorrectly removed", p.Card.Name)
				}
			}
			for _, p := range []*Permanent{bear, own} {
				if present(p) == castFromHand {
					t.Errorf("AUDIT_MISMATCH: %s presence=%t, cast from hand=%t", p.Card.Name, present(p), castFromHand)
				}
			}
		})
	}
}
