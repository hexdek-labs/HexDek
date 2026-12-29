package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Commander ninjutsu (CR §702.49d) works from the hand and from the
// command zone. The live 2026-12-29 export writes Yuriko's keyword as
// "commander ninjutsu" with the cost "{u}{b}" (the old stub wrote
// "commander_ninjutsu"), and the engine matched neither the spelling nor
// the hand. Verbatim live row, 4 seats: an unblocked attacker on seat 0,
// two mana; Yuriko comes in from the hand and from the command zone, and
// the {U}{B} cost is read from the keyword (her card is given mana value
// 5 so the old "mana value - 1" fallback could not pay).
func TestCommanderNinjutsu_LiveRowFromHandAndCommandZone(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(yurikoRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Yuriko, the Tiger's Shadow")
	for _, zone := range []string{"hand", "command_zone"} {
		gs := NewGameState(4, rand.New(rand.NewSource(17)), nil)
		gs.Active, gs.Phase, gs.Step = 0, "combat", "declare_blockers"
		atk := &Permanent{Card: &Card{Name: "Ninja Bait", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		setPermFlag(atk, flagAttacking, true)
		setAttackerDefender(atk, 1)
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, atk)
		yuriko := &Card{Name: "Yuriko, the Tiger's Shadow", AST: ast, Owner: 0, Types: []string{"legendary", "creature", "ninja"},
			BasePower: 1, BaseToughness: 3, CMC: 5}
		if zone == "hand" {
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, yuriko)
		} else {
			gs.Seats[0].CommandZone = append(gs.Seats[0].CommandZone, yuriko)
		}
		gs.Seats[0].ManaPool = 2
		CheckNinjutsuRefactored(gs, 0, []*Permanent{atk}, map[*Permanent][]*Permanent{})
		found := false
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == yuriko {
				found = true
			}
		}
		if !found {
			t.Errorf("Yuriko did not enter by commander ninjutsu from the %s", zone)
		}
	}
}

const yurikoRow = `{"name": "Yuriko, the Tiger's Shadow", "oracle_text": "Commander ninjutsu {U}{B} ({U}{B}, Return an unblocked attacker you control to hand: Put this card onto the battlefield from your hand or the command zone tapped and attacking.)\nWhenever a Ninja you control deals combat damage to a player, reveal the top card of your library and put that card into your hand. Each opponent loses life equal to that card's mana value.", "type_line": "Legendary Creature — Human Ninja", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Yuriko, the Tiger's Shadow", "abilities": [{"__ast_type__": "Keyword", "name": "commander ninjutsu", "args": ["{u}{b}"], "raw": "commander ninjutsu {u}{b}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "top_of_library", "count": 1, "actor": "controller"}, {"__ast_type__": "Modification", "kind": "put_card_into_hand", "args": ["revealed_card"], "layer": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a ninja you control deals combat damage to a player, reveal the top card of your library and put that card into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": ["each opponent loses"], "layer": null}, "raw": "each opponent loses life equal to that card's mana value"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ninja_combat_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "UnknownEffect", "kind": "unknown", "raw_text": "<per-card:yuriko_ninja_combat_damage_reveal_drain>"}, "intervening_if": null, "timing_restriction": null, "raw": "<yield:per-card:yuriko_ninja_combat_damage_reveal_drain>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
