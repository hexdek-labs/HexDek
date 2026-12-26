package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g802: Robe of Stars phased Lyse Hext out, and for the rest of
// the turn she still made noncreature spells cost {1} less, still got
// prowess, and still counted spells toward double strike. A phased-out
// permanent is treated as though it doesn't exist (CR 702.26b). Row is the
// verbatim prod ast_dataset.jsonl entry.
const lyseHextR9Row = `
{"name": "Lyse Hext", "oracle_text": "Prowess (Whenever you cast a noncreature spell, this creature gets +1/+1 until end of turn.)\nNoncreature spells you cast cost {1} less to cast.\nAs long as you've cast two or more noncreature spells this turn, Lyse Hext has double strike.", "type_line": "Legendary Creature — Human Rebel Monk", "mana_cost": "{1}{W}{U}", "cmc": 3.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Lyse Hext", "abilities": [{"__ast_type__": "Keyword", "name": "prowess", "args": [], "raw": "prowess"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["noncreature", "{1}"], "layer": null}, "raw": "noncreature spells you cast cost {1} less to cast"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you've cast two or more noncreature spells this turn, ~ has double strike"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you've cast two or more noncreature spells this turn, ~ has double strike"], "layer": null}, "raw": "as long as you've cast two or more noncreature spells this turn, ~ has double strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func lyseHextR9Game(t *testing.T, phasedOut bool) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lyseHextR9Row)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Lyse Hext")
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	lyse := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Lyse Hext", Owner: 2, Types: []string{"legendary", "creature", "human", "monk"}, BasePower: 2, BaseToughness: 2, CMC: 2, AST: ast},
		Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{},
		PhasedOut: phasedOut,
	}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, lyse)
	return gs, lyse
}

func lyseR9Sorcery() *gameengine.Card {
	return &gameengine.Card{Name: "Divination", Owner: 2, Types: []string{"sorcery"}, CMC: 3}
}

// lyseR9Cast runs both cast dispatchers a real cast runs: the built-in
// observers (prowess) and the trigger walk (per_card spell_cast hooks).
func lyseR9Cast(gs *gameengine.GameState) {
	c := lyseR9Sorcery()
	gameengine.FireCastTriggerObservers(gs, c, 2, false)
	gameengine.FireCastTriggers(gs, 2, c)
}

func TestLyseHextR9_PhasedOutGivesNoCostReduction(t *testing.T) {
	gs, _ := lyseHextR9Game(t, false)
	if got := gameengine.CalculateTotalCost(gs, lyseR9Sorcery(), 2); got != 2 {
		t.Fatalf("fixture: phased-in Lyse makes a 3-mana sorcery cost %d, want 2", got)
	}
	gs, _ = lyseHextR9Game(t, true)
	if got := gameengine.CalculateTotalCost(gs, lyseR9Sorcery(), 2); got != 3 {
		t.Fatalf("phased-out Lyse makes a 3-mana sorcery cost %d, want 3", got)
	}
}

func TestLyseHextR9_PhasedOutGetsNoProwessOrSpellCount(t *testing.T) {
	gs, lyse := lyseHextR9Game(t, false)
	lyseR9Cast(gs)
	gameengine.DrainStack(gs)
	if len(lyse.Modifications) != 1 || lyse.Flags["lyse_noncreature_count"] != 1 {
		t.Fatalf("fixture: phased-in Lyse got %d modifications and counted %d spells, want 1 and 1",
			len(lyse.Modifications), lyse.Flags["lyse_noncreature_count"])
	}
	gs, lyse = lyseHextR9Game(t, true)
	lyseR9Cast(gs)
	gameengine.DrainStack(gs)
	if len(lyse.Modifications) != 0 {
		t.Fatalf("phased-out Lyse got %d modifications (prowess)", len(lyse.Modifications))
	}
	if n := lyse.Flags["lyse_noncreature_count"]; n != 0 {
		t.Fatalf("phased-out Lyse counted %d noncreature spells", n)
	}
}
