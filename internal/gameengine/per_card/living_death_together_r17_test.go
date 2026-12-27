package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const livingDeathTogetherR17Rows = `{"name": "Essence Warden", "oracle_text": "Whenever another creature enters, you gain 1 life.", "type_line": "Creature — Elf Shaman", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Essence Warden", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature enters, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Living Death", "oracle_text": "Each player exiles all creature cards from their graveyard, then sacrifices all creatures they control, then puts all cards they exiled this way onto the battlefield.", "type_line": "Sorcery", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Living Death", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each player exiles all creature cards from their graveyard, then sacrifices all creatures they control, then puts all cards they exiled this way onto the battlefield"], "layer": null}, "raw": "each player exiles all creature cards from their graveyard, then sacrifices all creatures they control, then puts all cards they exiled this way onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r17 g1601 #760-#773: Living Death returned seven creatures at once,
// Essence Warden ("Whenever another creature enters, you gain 1 life")
// among them. Essence Warden should see the other six enter and gain 6;
// it triggered once (the creature returned after it) because the cards
// came back one at a time with their ETBs in between.
func TestLivingDeathR17_ReturnedCreaturesEnterTogether(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(livingDeathTogetherR17Rows))
	if err != nil {
		t.Fatal(err)
	}
	ldAST, _ := corpus.Get("Living Death")
	ewAST, _ := corpus.Get("Essence Warden")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 25, 0, "main", "precombat_main"
	// S3's graveyard: six creatures, then Essence Warden.
	for i := 0; i < 6; i++ {
		gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, &gameengine.Card{Name: "Bear " + string(rune('A'+i)), Owner: 3,
			Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2})
	}
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, &gameengine.Card{Name: "Essence Warden", Owner: 3,
		Types: []string{"creature", "elf", "shaman"}, AST: ewAST, BasePower: 1, BaseToughness: 1})
	life := gs.Seats[3].Life
	ld := &gameengine.Card{Name: "Living Death", Owner: 0, Types: []string{"sorcery"}, TypeLine: "sorcery", AST: ldAST, CMC: 5, ManaCostString: "{3}{B}{B}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, ld)
	gameengine.AddMana(gs, gs.Seats[0], "B", 5, "probe")
	if err := gameengine.CastSpell(gs, 0, ld, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[3].Battlefield); got != 7 {
		t.Fatalf("S3 has %d permanents after Living Death, want 7", got)
	}
	if got := gs.Seats[3].Life - life; got != 6 {
		t.Fatalf("Essence Warden gained %d life, want 6 (one per other creature entering with it)", got)
	}
}
