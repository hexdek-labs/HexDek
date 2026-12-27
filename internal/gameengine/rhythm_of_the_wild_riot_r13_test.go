package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod rows.
const rhythmOfTheWildRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rhythm of the Wild", "oracle_text": "Creature spells you control can't be countered.\nNontoken creatures you control have riot. (They enter with your choice of a +1/+1 counter or haste.)", "type_line": "Enchantment", "mana_cost": "{1}{R}{G}", "cmc": 3.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Rhythm of the Wild", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "your_spells_uncounterable", "args": ["creature"], "layer": null}, "raw": "creature spells you control can't be countered"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["nontoken creatures you control have riot"], "layer": null}, "raw": "nontoken creatures you control have riot"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r13 g1205: Rhythm of the Wild ("Nontoken creatures you control have
// riot") was on S0's battlefield, but Ulrich, Wolfbitten Captive and Weaver
// of Blossoms all entered summoning sick with no +1/+1 counter. Each
// nontoken creature its controller casts must enter with a counter or
// haste; an opponent's creature and a token get neither.
func TestRhythmOfTheWildR13_NontokenCreaturesEnterWithRiot(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(rhythmOfTheWildRows))
	if err != nil {
		t.Fatal(err)
	}
	rotwAST, _ := corpus.Get("Rhythm of the Wild")
	bearAST, _ := corpus.Get("Grizzly Bears")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 29, 0, "main", "precombat_main"
	rotw := addBattlefieldWithAST(gs, 0, "Rhythm of the Wild", 0, 0, rotwAST, "enchantment")
	RegisterContinuousEffectsForPermanent(gs, rotw)

	castBear := func(seat int) *Permanent {
		t.Helper()
		bear := &Card{Name: "Grizzly Bears", Owner: seat, Types: []string{"creature", "bear"}, TypeLine: "creature — bear",
			AST: bearAST, CMC: 2, ManaCostString: "{1}{G}", BasePower: 2, BaseToughness: 2}
		gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, bear)
		AddMana(gs, gs.Seats[seat], "G", 2, "test")
		if err := CastSpell(gs, seat, bear, nil); err != nil {
			t.Fatalf("cast: %v", err)
		}
		DrainStack(gs)
		for _, p := range gs.Seats[seat].Battlefield {
			if p.Card == bear {
				return p
			}
		}
		t.Fatal("the Bears did not enter")
		return nil
	}
	rioted := func(p *Permanent) bool {
		return p.Counters["+1/+1"] > 0 || !p.SummoningSick
	}

	mine := castBear(0)
	if !rioted(mine) {
		t.Fatalf("S0's Grizzly Bears entered with no +1/+1 counter and summoning sick; Rhythm of the Wild gives nontoken creatures riot")
	}
	gs.Active = 2
	theirs := castBear(2)
	if theirs.Counters["+1/+1"] > 0 {
		t.Fatalf("an opponent's creature got a riot counter from S0's Rhythm of the Wild")
	}
}
