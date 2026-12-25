package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r7 g605: Deadly Dispute cast free from exile (Rashmi and Ragavan's
// grant) paid no additional cost: nothing was sacrificed. CastFromZone
// never paid a printed mandatory additional cost. Row from the prod
// ast_dataset.jsonl.
const deadlyDisputeRow = `{"name": "Deadly Dispute", "oracle_text": "As an additional cost to cast this spell, sacrifice an artifact or creature.\nDraw two cards and create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Deadly Dispute", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, sacrifice an artifact or creature"], "layer": null}, "raw": "as an additional cost to cast this spell, sacrifice an artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}]}], "layer": null}, "raw": "draw two cards and create a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func deadlyDisputeInExile(t *testing.T) (*GameState, *Card, *ZoneCastPermission) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(deadlyDisputeRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Deadly Dispute")
	if !ok {
		t.Fatal("no AST row for Deadly Dispute")
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	c := &Card{Name: "Deadly Dispute", Owner: 0, Types: []string{"instant"}, CMC: 2, ManaCostString: "{1}{B}", AST: ast}
	gs.Seats[0].Exile = append(gs.Seats[0].Exile, c)
	for i := 0; i < 4; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0, Types: []string{"land"}})
	}
	perm := NewFreeCastFromExilePermission(0, "Rashmi and Ragavan")
	RegisterZoneCastGrant(gs, c, perm)
	return gs, c, perm
}

func TestDeadlyDispute_FreeCastFromExileStillSacrifices(t *testing.T) {
	gs, c, perm := deadlyDisputeInExile(t)
	treasure := addBattlefield(gs, 0, "Treasure", 0, 0, "artifact", "treasure")
	if _, err := CastFromZone(gs, 0, c, ZoneExile, perm, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p == treasure {
			t.Fatal("Deadly Dispute was cast free from exile without sacrificing an artifact or creature")
		}
	}
}

func TestDeadlyDispute_FreeCastNeedsSomethingToSacrifice(t *testing.T) {
	gs, c, perm := deadlyDisputeInExile(t)
	if _, err := CastFromZone(gs, 0, c, ZoneExile, perm, nil); err == nil {
		t.Fatal("Deadly Dispute was cast with no artifact or creature to sacrifice")
	}
	found := false
	for _, x := range gs.Seats[0].Exile {
		if x == c {
			found = true
		}
	}
	if !found {
		t.Fatal("a refused cast must leave the card in exile")
	}
}
