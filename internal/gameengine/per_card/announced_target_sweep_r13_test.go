package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Same defect as Swords to Plowshares (tape r13): these per_card target
// spells ignored the announced target and re-picked the highest-power
// opposing creature at resolution. Verbatim prod rows.
const announcedSweepRows = `{"name": "Cyber Conversion", "oracle_text": "Turn target creature face down. It's a 2/2 Cyberman artifact creature.", "type_line": "Instant", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cyber Conversion", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["cyber_conversion"], "layer": null}, "raw": "<per-card:cyber_conversion>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Anoint with Affliction", "oracle_text": "Exile target creature if it has mana value 3 or less.\nCorrupted — Exile that creature instead if its controller has three or more poison counters.", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Anoint with Affliction", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature if it has mana value 3 or less"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["corrupted - exile that creature instead if its controller has three or more poison counters"], "layer": null}, "raw": "corrupted - exile that creature instead if its controller has three or more poison counters"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func announcedSweepCast(t *testing.T, name string, mana []string) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(announcedSweepRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 20, 0, "main", "precombat_main"
	for seat := 0; seat < 4; seat++ {
		addLibrary(gs, seat, "A", "B", "C", "D")
	}
	big := stampCreaturePT(addPerm(gs, 1, "Big Brute", "creature", "giant"), 6, 6)
	big.Card.CMC = 2
	small := stampCreaturePT(addPerm(gs, 3, "Small Fry", "creature", "goblin"), 1, 1)
	small.Card.CMC = 1
	card := &gameengine.Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: ast, CMC: len(mana)}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	for _, c := range mana {
		gameengine.AddMana(gs, gs.Seats[0], c, 1, "test")
	}
	targets := []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: small, Seat: 3}}
	if err := gameengine.CastSpell(gs, 0, card, targets); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	return gs, big, small
}

func sweepOnBattlefield(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestAnnouncedTargetSweep_AnointWithAffliction(t *testing.T) {
	gs, big, small := announcedSweepCast(t, "Anoint with Affliction", []string{"B", "C"})
	if !sweepOnBattlefield(gs, big) {
		t.Fatal("Anoint with Affliction exiled Big Brute, which it did not target")
	}
	if sweepOnBattlefield(gs, small) {
		t.Fatal("Anoint with Affliction did not exile its target")
	}
}

func TestAnnouncedTargetSweep_CyberConversion(t *testing.T) {
	_, big, small := announcedSweepCast(t, "Cyber Conversion", []string{"U", "C", "C"})
	if big.Card.FaceDown {
		t.Fatal("Cyber Conversion turned Big Brute face down, which it did not target")
	}
	if !small.Card.FaceDown {
		t.Fatal("Cyber Conversion did not turn its target face down")
	}
}
