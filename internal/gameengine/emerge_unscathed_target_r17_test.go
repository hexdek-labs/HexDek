package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod row.
const emergeUnscathedRow = `{"name": "Emerge Unscathed", "oracle_text": "Target creature you control gains protection from the color of your choice until end of turn.\nRebound (If you cast this spell from your hand, exile it as it resolves. At the beginning of your next upkeep, you may cast this card from exile without paying its mana cost.)", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Emerge Unscathed", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "protection_from_scope", "args": ["target creature you control", "the color of your choice"], "layer": null}, "raw": "target creature you control gains protection from the color of your choice until end of turn"}, {"__ast_type__": "Keyword", "name": "rebound", "args": [], "raw": "rebound"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func emergeUnscathedCard(t *testing.T, owner int) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(emergeUnscathedRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Emerge Unscathed")
	return &Card{Name: "Emerge Unscathed", Owner: owner, Types: []string{"instant"}, TypeLine: "instant",
		AST: ast, CMC: 1, ManaCostString: "{W}", Colors: []string{"W"}}
}

// Tapes r16 g1502 #9-#15 and r17 g1602 #26-#32: Emerge Unscathed
// ("Target creature you control gains protection from the color of your
// choice") was cast on T4 with no creature under S3's control, then cast
// again from rebound on T8 (#68-#73), still with none. Its body is a
// protection_from_scope Modification, which the cast target gate didn't
// read, and the cast-from-exile path never checked targets at all.
func TestEmergeUnscathedR17_NeedsACreatureYouControl(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 4, 3, "main", "precombat_main"
	addBattlefield(gs, 1, "Opposing Bear", 2, 2, "creature")
	card := emergeUnscathedCard(t, 3)
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, card)
	AddMana(gs, gs.Seats[3], "W", 1, "test")
	if err := CastSpell(gs, 3, card, nil); err == nil {
		t.Fatal("Emerge Unscathed was cast from hand with no creature its caster controls")
	}

	reb := emergeUnscathedCard(t, 3)
	gs.Seats[3].Exile = append(gs.Seats[3].Exile, reb)
	if _, err := CastFromZone(gs, 3, reb, ZoneExile, NewFreeCastFromExilePermission(3, "rebound"), nil); err == nil {
		t.Fatal("Emerge Unscathed was cast from rebound with no creature its caster controls")
	}

	addBattlefield(gs, 3, "Lyse Hext", 2, 2, "creature", "human", "cleric")
	if err := CastSpell(gs, 3, card, nil); err != nil {
		t.Fatalf("Emerge Unscathed refused with a creature its caster controls: %v", err)
	}
}
