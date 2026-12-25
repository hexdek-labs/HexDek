package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g702 #1115-#1121: Clever Concealment ({2}{W}{W}, convoke) was
// cast with 6 mana floating, only 2 was spent, and no creature was tapped.
// Convoke was a free reduction of one per untapped creature: the creatures
// that paid were never tapped. Row is the verbatim prod ast_dataset.jsonl
// entry.
const cleverConcealmentRow = `{"name": "Clever Concealment", "oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nAny number of target nonland permanents you control phase out. (Treat them and anything attached to them as though they don't exist until your next turn.)", "type_line": "Instant", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Clever Concealment", "abilities": [{"__ast_type__": "Keyword", "name": "convoke", "args": [], "raw": "Convoke"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["clever_concealment_phase_out_nonland_yours"], "layer": null}, "raw": "<per-card:clever_concealment_phase_out_nonland_yours>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func convokeGame(t *testing.T, mana int) (*GameState, *Card, []*Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(cleverConcealmentRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Clever Concealment")
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	var crs []*Permanent
	for i := 0; i < 2; i++ {
		c := addBattlefield(gs, 0, "Soldier", 2, 2, "creature")
		c.Card.Colors = []string{"W"}
		crs = append(crs, c)
	}
	card := &Card{Name: "Clever Concealment", Owner: 0, AST: ast, Types: []string{"instant"}, CMC: 4, Colors: []string{"W"}, ManaCostString: "{2}{W}{W}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "W", mana, "probe")
	return gs, card, crs
}

func TestConvoke_CreaturesThatPayAreTapped(t *testing.T) {
	gs, card, crs := convokeGame(t, 2)
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast with 2 mana and 2 creatures: %v", err)
	}
	for i, c := range crs {
		if !c.Tapped {
			t.Fatalf("creature %d paid for convoke but is untapped", i)
		}
	}
}

func TestConvoke_FloatingManaPaysFirst(t *testing.T) {
	gs, card, crs := convokeGame(t, 6)
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if got := EnsureTypedPool(gs.Seats[0]).Total(); got != 2 {
		t.Fatalf("%d mana left, want 2 (the spell costs 4 and mana was available)", got)
	}
	for i, c := range crs {
		if c.Tapped {
			t.Fatalf("creature %d was tapped although mana paid the whole cost", i)
		}
	}
}

// #1617 follow-up: paying the convoke share with floating mana must not
// read as a 601.2f-h over-payment (the Hex Judge flagged 8).
func TestConvoke_FloatingManaPaymentIsLegal(t *testing.T) {
	for _, mana := range []int{6, 3, 2} {
		gs, card, _ := convokeGame(t, mana)
		gs.EventPolicy = EventLogFull
		gs.Legality = NewLegalityValidator(11)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("cast with %d mana: %v", mana, err)
		}
		for _, v := range gs.Legality.Violations {
			if v.Rule == "601.2f-h" {
				t.Fatalf("cast with %d mana: %v", mana, v)
			}
		}
	}
}
