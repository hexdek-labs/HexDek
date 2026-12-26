package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g902 #8-13: Galadriel's Dismissal ("Target creature phases
// out.") was cast on turn 1 with no creature on any battlefield. Its body
// is a phase_out_typed Modification, which the cast target gate didn't
// read (CR 601.2c). Row is the verbatim prod entry.
const galadrielsDismissalRow = `{"name": "Galadriel's Dismissal", "oracle_text": "Kicker {2}{W} (You may pay an additional {2}{W} as you cast this spell.)\nTarget creature phases out. If this spell was kicked, each creature target player controls phases out instead. (Treat phased-out creatures and anything attached to them as though they don't exist until their controller's next turn.)", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Galadriel's Dismissal", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{2}{w}"], "raw": "kicker {2}{w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "phase_out_typed", "args": ["creature"], "layer": null}], "layer": null}, "raw": "target creature phases out"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "each creature target player controls phases out instead"], "layer": null}, "raw": "if this spell was kicked, each creature target player controls phases out instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func galadrielCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(galadrielsDismissalRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Galadriel's Dismissal")
	if !ok {
		t.Fatal("no Galadriel's Dismissal row")
	}
	return &Card{Name: "Galadriel's Dismissal", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{W}", CMC: 1, Colors: []string{"W"}}
}

func TestModificationSpellTarget_GaladrielsDismissalNeedsACreature(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 1, 0, "main", "precombat_main"
	card := galadrielCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	err := CastSpell(gs, 0, card, nil)
	if err == nil {
		t.Fatal("Galadriel's Dismissal was cast with no creature on any battlefield")
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != card {
		t.Fatal("the refused cast did not leave the card in hand")
	}
	if got := EnsureTypedPool(gs.Seats[0]).Total(); got != 1 {
		t.Fatalf("pool %d after a refused cast, want 1 (nothing paid)", got)
	}
}

func TestModificationSpellTarget_GaladrielsDismissalWithACreature(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	card := galadrielCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("Galadriel's Dismissal refused with a creature on the battlefield: %v", err)
	}
	_ = bear
}

// Kicked, it targets a player instead, so an affordable kicker keeps the
// spell castable on an empty board.
func TestModificationSpellTarget_GaladrielsDismissalKickerAffordable(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 5, 0, "main", "precombat_main"
	card := galadrielCard(t)
	if !kickedInsteadAffordable(gs, 0, card) {
		AddMana(gs, gs.Seats[0], "W", 2, "test")
		AddMana(gs, gs.Seats[0], "C", 2, "test")
	}
	if !kickedInsteadAffordable(gs, 0, card) {
		t.Fatal("{W}{W}+{2} does not cover Galadriel's Dismissal plus kicker")
	}
	if !requiredCastTargetsExist(gs, 0, card, nil) {
		t.Fatal("gate refused Galadriel's Dismissal although its kicked mode (target player) is affordable")
	}
}
