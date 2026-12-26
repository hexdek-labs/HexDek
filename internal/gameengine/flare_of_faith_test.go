package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1102 #590: Flare of Faith on Lyse Hext (a Human) gave +2/+2
// and no indestructible; the "If it's a Human, instead it gets +3/+3 and
// gains indestructible" rider never ran. Verbatim prod row.
const flareOfFaithRow = `{"name": "Flare of Faith", "oracle_text": "Target creature gets +2/+2 until end of turn. If it's a Human, instead it gets +3/+3 and gains indestructible until end of turn.", "type_line": "Instant", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Flare of Faith", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +2/+2 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "card_type_check", "args": ["subtype:human"], "layer": null}, "instead it gets +3/+3 and gains indestructible until end of turn"], "layer": null}, "raw": "if it's a human, instead it gets +3/+3 and gains indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func castFlareOn(t *testing.T, subtype string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(flareOfFaithRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Flare of Faith")
	if !ok {
		t.Fatal("no Flare of Faith row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 23, 3, "main", "precombat_main"
	lyse := addBattlefield(gs, 3, "Lyse Hext", 3, 3, "creature", subtype, "rebel")
	card := &Card{Name: "Flare of Faith", Owner: 3, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{1}{W}", CMC: 2, Colors: []string{"W"}}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, card)
	AddMana(gs, gs.Seats[3], "W", 1, "test")
	AddMana(gs, gs.Seats[3], "C", 1, "test")
	if err := CastSpell(gs, 3, card, []Target{{Kind: TargetKindPermanent, Permanent: lyse, Seat: 3}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	return gs, lyse
}

func TestFlareOfFaith_HumanGetsThreeAndIndestructible(t *testing.T) {
	gs, lyse := castFlareOn(t, "human")
	if p, tg := gs.PowerOf(lyse), gs.ToughnessOf(lyse); p != 6 || tg != 6 {
		t.Fatalf("Human Lyse is %d/%d, want 6/6 (+3/+3 instead of +2/+2)", p, tg)
	}
	if !gs.HasKeywordOf(lyse, "indestructible") {
		t.Fatal("Human Lyse did not gain indestructible")
	}
}

func TestFlareOfFaith_NonHumanGetsTwo(t *testing.T) {
	gs, lyse := castFlareOn(t, "elf")
	if p := gs.PowerOf(lyse); p != 5 {
		t.Fatalf("non-Human power %d, want 5 (+2/+2)", p)
	}
	if gs.HasKeywordOf(lyse, "indestructible") {
		t.Fatal("a non-Human gained indestructible")
	}
}
