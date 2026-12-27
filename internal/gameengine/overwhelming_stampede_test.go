package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r20 g1904 #2001 and r23 g2205 #906-#911: Overwhelming Stampede
// resolved with no buff and no trample (Ulrich hit for 4, Hinterland
// Logger for 2). Its sentence is exported as a typed_you_control_have
// static, which resolution logged and ignored. Verbatim prod row, 4 seats,
// cast through CastSpell.
func TestOverwhelmingStampedeResolves(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(overwhelmingStampedeRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(30)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 1, 30, "main", "precombat_main"
	for i := 0; i < 4; i++ {
		for j := 0; j < 3; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
	}
	creature := func(seat int, name string, p, tough int) *Permanent {
		c := &Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: p, BaseToughness: tough}
		perm := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
		return perm
	}
	ulrich := creature(1, "Ulrich", 4, 4)
	logger := creature(1, "Hinterland Logger", 2, 1)
	foe := creature(2, "Opposing Giant", 7, 7) // not "creatures you control"

	ast, _ := corpus.Get("Overwhelming Stampede")
	card := &Card{Name: "Overwhelming Stampede", AST: ast, Owner: 1, Types: []string{"sorcery"}, ManaCostString: "{3}{G}{G}", CMC: 5}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, card)
	AddMana(gs, gs.Seats[1], "G", 5, "probe")
	if err := CastSpell(gs, 1, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	// X = 4 (Ulrich is the greatest power among creatures seat 1 controls).
	if ulrich.Power() != 8 || ulrich.Toughness() != 8 {
		t.Errorf("Ulrich is %d/%d, want 8/8", ulrich.Power(), ulrich.Toughness())
	}
	if logger.Power() != 6 || logger.Toughness() != 5 {
		t.Errorf("Hinterland Logger is %d/%d, want 6/5", logger.Power(), logger.Toughness())
	}
	if !gs.HasKeywordOf(ulrich, "trample") || !gs.HasKeywordOf(logger, "trample") {
		t.Errorf("Overwhelming Stampede gave no trample")
	}
	if foe.Power() != 7 || gs.HasKeywordOf(foe, "trample") {
		t.Errorf("an opponent's creature was affected")
	}
}

const overwhelmingStampedeRows = `{"name": "Overwhelming Stampede", "oracle_text": "Until end of turn, creatures you control gain trample and get +X/+X, where X is the greatest power among creatures you control.", "type_line": "Sorcery", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Overwhelming Stampede", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["until end of turn, creatures", "trample and get +x/+x, where x is the greatest power among creatures you control"], "layer": null}, "raw": "until end of turn, creatures you control gain trample and get +x/+x, where x is the greatest power among creatures you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
