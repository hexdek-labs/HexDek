package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g802 #1538-1544: V.A.T.S. resolved doing nothing
// (parsed_effect_residual on "choose any number of target creatures with
// equal toughness", destroy_chosen_set unhandled) while its opponent had a
// board of 1-toughness tokens. Row is the verbatim prod entry.
const vatsRow = `{"name": "V.A.T.S.", "oracle_text": "Split second (As long as this spell is on the stack, players can't cast spells or activate abilities that aren't mana abilities.)\nChoose any number of target creatures with equal toughness. Destroy the chosen creatures.", "type_line": "Instant", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "V.A.T.S.", "abilities": [{"__ast_type__": "Keyword", "name": "split", "args": [], "raw": "split second"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose any number of target creatures with equal toughness"], "layer": null}], "layer": null}, "raw": "choose any number of target creatures with equal toughness"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "destroy_chosen_set", "args": [], "layer": null}, "raw": "destroy the chosen creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestVATSR9_DestroysOpponentsCreaturesOfOneToughness(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(vatsRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("V.A.T.S.")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	mk := func(seat int, name string, p, tg int) *gameengine.Permanent {
		c := addPerm(gs, seat, name, "creature")
		c.Card.BasePower, c.Card.BaseToughness = p, tg
		return c
	}
	mine := mk(0, "My Assassin", 1, 1)
	a1 := mk(1, "Assassin Token", 1, 1)
	a2 := mk(1, "Knight Token", 2, 1)
	a3 := mk(3, "Goblin Token", 1, 1)
	big := mk(2, "Big Wall", 0, 6)
	two := mk(3, "Bear", 2, 2)

	vats := addCard(gs, 0, "V.A.T.S.", "instant")
	vats.AST = ast
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, vats)
	gs.Seats[0].ManaPool = 4
	if err := gameengine.CastSpell(gs, 0, vats, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)

	for _, p := range []*gameengine.Permanent{a1, a2, a3} {
		if announcedPermStillOnBattlefield(gs, p) {
			t.Errorf("%s (toughness 1) survived V.A.T.S.", p.Card.Name)
		}
	}
	for _, p := range []*gameengine.Permanent{mine, big, two} {
		if !announcedPermStillOnBattlefield(gs, p) {
			t.Errorf("V.A.T.S. destroyed %s", p.Card.Name)
		}
	}
}
