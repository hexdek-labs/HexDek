package gameengine

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"math/rand"
	"strings"
	"testing"
)

type auditWildStackHat struct {
	GreedyHatStub
	mode, calls int
}

func (h *auditWildStackHat) ChooseMode(_ *GameState, _ int, _ []gameast.Effect) int {
	h.calls++
	return h.mode
}

func TestCardFindings_WildspeakerStack(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(`{"name": "Return of the Wildspeaker", "oracle_text": "Choose one —\n• Draw cards equal to the greatest power among non-Human creatures you control.\n• Non-Human creatures you control get +3/+3 until end of turn.", "type_line": "Instant", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Return of the Wildspeaker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • draw cards equal to the greatest power among non-human creatures you control. ; • non-human creatures you control get +3/+3 until end of turn"], "layer": null}, "raw": "choose one — • draw cards equal to the greatest power among non-human creatures you control. ; • non-human creatures you control get +3/+3 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Return of the Wildspeaker")
	if !ok {
		t.Fatal("missing AST")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(54)), nil)
	gs.EventPolicy = EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	hat := &auditWildStackHat{mode: 0}
	gs.Seats[0].Hat = hat
	card := &Card{Name: "Return of the Wildspeaker", Types: []string{"instant"}, Owner: 0, AST: ast}
	item := &StackItem{Kind: "spell", Card: card, Controller: 0, Effect: collectSpellEffect(card)}
	p := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature", "bear"}, TypeLine: "Creature — Bear", BasePower: 2, BaseToughness: 2}, Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{}, Timestamp: gs.NextTimestamp()}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	for i := 0; i < 12; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Forest", Types: []string{"land"}, Owner: 0})
	}
	PushStackItem(gs, item)
	if hat.calls != 1 {
		t.Errorf("AUDIT_MISMATCH: prepared stack announcement selected %d modes", hat.calls)
	}
	// The response changes both power and the Hat's preference. The spell
	// and its copy retain draw mode, but both draw using current power.
	hat.mode = 1
	p.Card.BasePower = 3
	gs.InvalidateCharacteristicsCache()
	copyCard := *card
	duplicate := &StackItem{Kind: "spell", Card: &copyCard, Controller: 0, Effect: item.Effect, IsCopy: true}
	PushStackItem(gs, duplicate)
	if hat.calls != 1 {
		t.Error("AUDIT_MISMATCH: copy reselected mode")
	}
	ResolveStackTop(gs)
	ResolveStackTop(gs)
	if hat.calls != 1 || len(gs.Seats[0].Hand) != 6 || gs.PowerOf(p) != 3 {
		t.Errorf("AUDIT_MISMATCH: choices=%d hand=%d power=%d, want 1/6/3", hat.calls, len(gs.Seats[0].Hand), gs.PowerOf(p))
	}
}
