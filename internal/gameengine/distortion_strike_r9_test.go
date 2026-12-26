package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g802 / r10 g902: Distortion Strike ("Target creature gets +1/+0
// until end of turn and can't be blocked this turn. Rebound") was exported
// as a bare long-tail placeholder: it pumped nothing, granted nothing, and
// went to the graveyard instead of rebounding. Row is the verbatim prod
// ast_dataset.jsonl entry.
const distortionStrikeRow = `
{"name": "Distortion Strike", "oracle_text": "Target creature gets +1/+0 until end of turn and can't be blocked this turn.\nRebound (If you cast this spell from your hand, exile it as it resolves. At the beginning of your next upkeep, you may cast this card from exile without paying its mana cost.)", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Distortion Strike", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["distortion_strike"], "layer": null}, "raw": "<long-tail:distortion_strike>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestDistortionStrike_PumpsUnblockableAndRebounds(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(distortionStrikeRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Distortion Strike")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	bear := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	card := &Card{Name: "Distortion Strike", Owner: 2, Types: []string{"sorcery"}, CMC: 1, AST: ast}
	gs.Stack = append(gs.Stack, &StackItem{
		ID: 1, Controller: 2, Card: card, CastZone: "hand",
		Effect:  collectSpellEffect(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 2}},
	})
	ResolveStackTop(gs)
	if bear.Power() != 3 || bear.Toughness() != 2 {
		t.Fatalf("Grizzly Bears is %d/%d, want 3/2", bear.Power(), bear.Toughness())
	}
	if bear.Flags[flagUnblockableEOT] == 0 {
		t.Fatalf("Grizzly Bears wasn't made unblockable (flags %v)", bear.Flags)
	}
	for _, c := range gs.Seats[2].Graveyard {
		if c == card {
			t.Fatal("Distortion Strike went to the graveyard instead of rebounding")
		}
	}
	inExile := false
	for _, c := range gs.Seats[2].Exile {
		inExile = inExile || c == card
	}
	if !inExile {
		t.Fatal("Distortion Strike was not exiled by rebound")
	}
}
