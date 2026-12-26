package per_card

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"strings"
	"testing"
)

const auditWildspeakerRow = `{"name": "Return of the Wildspeaker", "oracle_text": "Choose one —\n• Draw cards equal to the greatest power among non-Human creatures you control.\n• Non-Human creatures you control get +3/+3 until end of turn.", "type_line": "Instant", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Return of the Wildspeaker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • draw cards equal to the greatest power among non-human creatures you control. ; • non-human creatures you control get +3/+3 until end of turn"], "layer": null}, "raw": "choose one — • draw cards equal to the greatest power among non-human creatures you control. ; • non-human creatures you control get +3/+3 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

type auditWildModeHat struct {
	testHat
	mode, calls int
	pushed      bool
	callsAtPush int
}

func (h *auditWildModeHat) ChooseMode(_ *gameengine.GameState, _ int, _ []gameast.Effect) int {
	h.calls++
	return h.mode
}
func (h *auditWildModeHat) ObserveEvent(_ *gameengine.GameState, _ int, e *gameengine.Event) {
	if e.Kind == "stack_push" && e.Source == "Return of the Wildspeaker" && !h.pushed {
		h.pushed = true
		h.callsAtPush = h.calls
		h.mode = 1 - h.mode
	}
}

func auditWildspeakerGame(t *testing.T, mode int, withBear bool) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newGame(t, 2)
	gs.Active = 0
	gs.Phase = "main"
	gs.Step = "precombat_main"
	gs.EventPolicy = gameengine.EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	addLibrary(gs, 0, "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l")
	var bear *gameengine.Permanent
	if withBear {
		bear = addPerm(gs, 0, "Bear", "creature", "bear")
		bear.Card.TypeLine = "Creature — Bear"
		bear.Card.BasePower, bear.Card.BaseToughness = 4, 4
	}
	human := addPerm(gs, 0, "Human", "creature", "human")
	human.Card.TypeLine = "Creature — Human"
	human.Card.BasePower, human.Card.BaseToughness = 8, 8
	ch := addPerm(gs, 0, "Changeling", "creature", "shapeshifter")
	ch.Card.TypeLine = "Creature — Shapeshifter"
	ch.Card.BasePower, ch.Card.BaseToughness = 7, 7
	ch.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "changeling"}}}
	rock := addPerm(gs, 0, "Rock", "artifact")
	rock.Card.TypeLine = "Artifact"
	phased := addPerm(gs, 0, "Phased bear", "creature", "bear")
	phased.Card.TypeLine = "Creature — Bear"
	phased.Card.BasePower, phased.Card.BaseToughness = 9, 9
	phased.PhasedOut = true
	opp := addPerm(gs, 1, "Opponent Bear", "creature", "bear")
	opp.Card.TypeLine = "Creature — Bear"
	opp.Card.BasePower, opp.Card.BaseToughness = 2, 2
	hat := &auditWildModeHat{mode: mode}
	gs.Seats[0].Hat = hat
	corpus, err := astload.LoadReader(strings.NewReader(auditWildspeakerRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Return of the Wildspeaker")
	if !ok {
		t.Fatal("missing actual card AST")
	}
	card := addCard(gs, 0, "Return of the Wildspeaker", "instant")
	card.CMC = 5
	card.AST = ast
	gs.Seats[0].Hand = []*gameengine.Card{card}
	gs.Seats[0].ManaPool = 5
	gs.InvalidateCharacteristicsCache()
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if hat.calls != 1 || !hat.pushed || hat.callsAtPush != 1 {
		t.Errorf("AUDIT_MISMATCH: mode calls=%d at push=%d pushed=%t; want one announcement-time choice", hat.calls, hat.callsAtPush, hat.pushed)
	}
	wantDraw := 0
	wantPower := 4
	if mode == 0 && withBear {
		wantDraw = 4
	}
	if mode == 1 {
		wantPower = 7
	}
	if n := len(gs.Seats[0].Hand); n != wantDraw {
		t.Errorf("AUDIT_MISMATCH: drew %d, want %d", n, wantDraw)
	}
	if bear != nil && gs.PowerOf(bear) != wantPower {
		t.Errorf("AUDIT_MISMATCH: bear power %d, want %d", gs.PowerOf(bear), wantPower)
	}
	for _, v := range []struct {
		p     *gameengine.Permanent
		power int
	}{{human, 8}, {ch, 7}, {rock, 0}, {phased, 9}, {opp, 2}} {
		if n := gs.PowerOf(v.p); n != v.power {
			t.Errorf("AUDIT_MISMATCH: %s power=%d, want %d", v.p.Card.Name, n, v.power)
		}
	}
	if mode == 1 && bear != nil {
		found := false
		for _, m := range bear.Modifications {
			if m.Power == 3 && m.Toughness == 3 && m.Duration == "until_end_of_turn" {
				found = true
			}
		}
		if !found {
			t.Error("AUDIT_MISMATCH: missing temporary +3/+3 modifier")
		}
	}
	for _, ev := range gs.EventLog {
		if ev.Kind == "parser_gap" && ev.Source == card.DisplayName() {
			t.Error("AUDIT_MISMATCH: Wildspeaker parser gap")
		}
	}
	return gs, bear
}

func TestCardFindings_Wildspeaker(t *testing.T) {
	for _, mode := range []int{0, 1} {
		for _, withBear := range []bool{false, true} {
			name := map[int]string{0: "draw", 1: "pump"}[mode] + map[bool]string{false: "_empty", true: "_eligible"}[withBear]
			t.Run(name, func(t *testing.T) { auditWildspeakerGame(t, mode, withBear) })
		}
	}
}
