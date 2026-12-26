package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g805: Werewolf Pack Leader's {3}{G} ability resolved as a
// parsed_effect_residual doing nothing; the 3/3 kept attacking for 3.
// Row is the verbatim prod ast_dataset.jsonl entry.
const werewolfPackLeaderRow = `{"name": "Werewolf Pack Leader", "oracle_text": "Pack tactics \u2014 Whenever this creature attacks, if you attacked with creatures with total power 6 or greater this combat, draw a card.\n{3}{G}: Until end of turn, this creature has base power and toughness 5/3, gains trample, and isn't a Human.", "type_line": "Creature \u2014 Human Werewolf", "mana_cost": "{G}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Werewolf Pack Leader", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["pack tactics"], "layer": null}, "raw": "pack tactics - whenever this creature attacks, if you attacked with creatures with total power 6 or greater this combat, draw a card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, this creature has base power and toughness 5/3, gains trample, and isn't a human"], "layer": null}, "timing_restriction": null, "raw": "{3}{g}: until end of turn, this creature has base power and toughness 5/3, gains trample, and isn't a human"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestWerewolfPackLeader_BecomesFiveThreeTrampleNonHuman(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(werewolfPackLeaderRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Werewolf Pack Leader")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 2, "main", "precombat_main"
	wpl := addBattlefieldWithAST(gs, 2, "Werewolf Pack Leader", 3, 3, ast, "creature", "human", "werewolf")
	gs.Seats[2].ManaPool = 4
	if err := ActivateAbility(gs, 2, wpl, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	ch := GetEffectiveCharacteristics(gs, wpl)
	if ch.Power != 5 || ch.Toughness != 3 {
		t.Fatalf("Pack Leader is %d/%d, want 5/3", ch.Power, ch.Toughness)
	}
	if gs.PowerOf(wpl) != 5 {
		t.Fatalf("combat power %d, want 5", gs.PowerOf(wpl))
	}
	if !gs.HasKeywordOf(wpl, "trample") {
		t.Fatal("Pack Leader didn't gain trample")
	}
	for _, ty := range append(append([]string{}, ch.Types...), ch.Subtypes...) {
		if ty == "human" {
			t.Fatal("Pack Leader is still a Human")
		}
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	ch = GetEffectiveCharacteristics(gs, wpl)
	if ch.Power != 3 || ch.Toughness != 3 {
		t.Fatalf("after end of turn Pack Leader is %d/%d, want 3/3", ch.Power, ch.Toughness)
	}
}
