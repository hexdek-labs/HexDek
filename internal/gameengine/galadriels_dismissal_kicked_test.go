package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1202 #1806: Galadriel's Dismissal was kicked and only the one
// targeted creature phased out ("If this spell was kicked, each creature
// target player controls phases out instead" resolved=false). Verbatim
// prod row.
const galadrielsKickedRow = `{"name": "Galadriel's Dismissal", "oracle_text": "Kicker {2}{W} (You may pay an additional {2}{W} as you cast this spell.)\nTarget creature phases out. If this spell was kicked, each creature target player controls phases out instead. (Treat phased-out creatures and anything attached to them as though they don't exist until their controller's next turn.)", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Galadriel's Dismissal", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{2}{w}"], "raw": "kicker {2}{w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "phase_out_typed", "args": ["creature"], "layer": null}], "layer": null}, "raw": "target creature phases out"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "each creature target player controls phases out instead"], "layer": null}, "raw": "if this spell was kicked, each creature target player controls phases out instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func galadrielsResolve(t *testing.T, kicked bool) (*GameState, []*Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(galadrielsKickedRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Galadriel's Dismissal")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 43, 0, "main", "precombat_main"
	var theirs []*Permanent
	for i := 0; i < 3; i++ {
		theirs = append(theirs, addBattlefield(gs, 1, "Assassin Token", 1, 1, "token", "creature", "assassin"))
	}
	bystander := addBattlefield(gs, 2, "Bystander", 2, 2, "creature")
	card := &Card{Name: "Galadriel's Dismissal", Owner: 0, Types: []string{"instant"}, AST: ast, CMC: 1, ManaCostString: "{W}"}
	item := &StackItem{Controller: 0, Card: card, Effect: collectSpellEffect(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: theirs[0], Seat: 1}}}
	// keywords_batch.go stamps "kicked" on every real cast, true or false.
	item.CostMeta = map[string]interface{}{"kicked": kicked}
	if kicked {
		item.CostMeta["multikick_count"] = 1
	}
	gs.Stack = append(gs.Stack, item)
	ResolveStackTop(gs)
	return gs, theirs, bystander
}

func TestGaladrielsDismissal_KickedPhasesOutAllOfThatPlayersCreatures(t *testing.T) {
	_, theirs, bystander := galadrielsResolve(t, true)
	for i, p := range theirs {
		if !p.PhasedOut {
			t.Fatalf("seat 1 creature %d did not phase out with the kicker paid", i)
		}
	}
	if bystander.PhasedOut {
		t.Fatal("another player's creature phased out")
	}
}

func TestGaladrielsDismissal_UnkickedPhasesOutOne(t *testing.T) {
	_, theirs, _ := galadrielsResolve(t, false)
	if !theirs[0].PhasedOut || theirs[1].PhasedOut || theirs[2].PhasedOut {
		t.Fatalf("unkicked: phased out %v %v %v, want only the target", theirs[0].PhasedOut, theirs[1].PhasedOut, theirs[2].PhasedOut)
	}
}
