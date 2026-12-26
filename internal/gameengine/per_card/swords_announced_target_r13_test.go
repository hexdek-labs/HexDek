package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r13 g1202 #757 / g1206 #433: Swords to Plowshares was cast at Esper
// Sentinel / Reckless Fireweaver and exiled King of the Oathbreakers
// instead (phased out and hexproof at the time): the handler re-picked the
// highest-power opposing creature at resolution. Verbatim prod row.
const swordsRow = `{"name": "Swords to Plowshares", "oracle_text": "Exile target creature. Its controller gains life equal to its power.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Swords to Plowshares", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "its controller gains life equal to its power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func swordsGame(t *testing.T) (*gameengine.GameState, *gameengine.Card, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(swordsRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Swords to Plowshares")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 29, 2, "main", "precombat_main"
	for seat := 0; seat < 4; seat++ {
		addLibrary(gs, seat, "A", "B", "C", "D")
	}
	king := stampCreaturePT(addPerm(gs, 0, "King of the Oathbreakers", "legendary", "creature", "spirit", "noble"), 3, 3)
	sentinel := stampCreaturePT(addPerm(gs, 3, "Esper Sentinel", "artifact", "creature", "human", "soldier"), 1, 1)
	card := &gameengine.Card{Name: "Swords to Plowshares", Owner: 2, Types: []string{"instant"}, AST: ast, CMC: 1, Colors: []string{"W"}, ManaCostString: "{W}"}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	gameengine.AddMana(gs, gs.Seats[2], "W", 1, "test")
	return gs, card, king, sentinel
}

func swordsOnBattlefield(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestSwordsR13_ExilesTheAnnouncedTarget(t *testing.T) {
	gs, card, king, sentinel := swordsGame(t)
	lifeBefore := gs.Seats[3].Life
	targets := []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: sentinel, Seat: 3}}
	if err := gameengine.CastSpell(gs, 2, card, targets); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if !swordsOnBattlefield(gs, king) {
		t.Fatal("Swords to Plowshares exiled King of the Oathbreakers, which it did not target")
	}
	if swordsOnBattlefield(gs, sentinel) {
		t.Fatal("Swords to Plowshares did not exile its target, Esper Sentinel")
	}
	if got := gs.Seats[3].Life - lifeBefore; got != 1 {
		t.Fatalf("Esper Sentinel's controller gained %d life, want 1 (its power)", got)
	}
}

func TestSwordsR13_PhasedOutTargetIsNotExiled(t *testing.T) {
	gs, card, king, _ := swordsGame(t)
	targets := []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: king, Seat: 0}}
	if err := gameengine.CastSpell(gs, 2, card, targets); err != nil {
		t.Fatal(err)
	}
	gameengine.PhaseOut(gs, king)
	gameengine.DrainStack(gs)
	if !swordsOnBattlefield(gs, king) {
		t.Fatal("Swords to Plowshares exiled a phased-out King of the Oathbreakers")
	}
}
