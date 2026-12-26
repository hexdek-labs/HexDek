package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	_ "github.com/hexdek/hexdek/internal/gameengine/per_card"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r15 g1404: Life // Death was cast for its Death half ({1}{B}) and
// charged {G}{1}{B} -- three lands for a two-mana spell. A split card
// pays only the half it is cast as (CR 709.3). Real main phase, 4 seats;
// the row is verbatim prod ast_dataset.jsonl.

func lifeDeathMainPhase(t *testing.T, lands []string, graveyard ...*gameengine.Card) (*gameengine.GameState, []*gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lifeDeathRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Life // Death")
	if !ok {
		t.Fatal("no Life // Death row")
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(15)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 9
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
		s.Life = 40
	}
	var ps []*gameengine.Permanent
	for _, l := range lands {
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: l, Owner: 0, Types: []string{"basic", "land", strings.ToLower(l)}, TypeLine: "Basic Land — " + l},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		ps = append(ps, p)
	}
	for _, c := range graveyard {
		c.Owner = 0
	}
	gs.Seats[0].Graveyard = graveyard
	gs.Seats[0].Hand = []*gameengine.Card{{Name: "Life // Death", AST: ast, Owner: 0, Types: []string{"sorcery"},
		TypeLine: "Sorcery // Sorcery", ManaCostString: "{G} // {1}{B}", CMC: 3, Colors: []string{"B", "G"}}}
	runMainPhase(gs, 0, true)
	// Unspent speculative floats return to their lands as the phase ends.
	gameengine.DrainAllPools(gs, "main", "precombat_main")
	return gs, ps
}

func lifeDeathTapped(ps []*gameengine.Permanent) int {
	n := 0
	for _, p := range ps {
		if p.Tapped {
			n++
		}
	}
	return n
}

func TestSplitHalfCost_DeathCostsTwo(t *testing.T) {
	bear := &gameengine.Card{Name: "Grizzly Bears", Types: []string{"creature", "bear"}, TypeLine: "Creature — Bear",
		BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{1}{G}"}
	gs, lands := lifeDeathMainPhase(t, []string{"Swamp", "Forest", "Mountain"}, bear)
	onField := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == bear {
			onField = true
		}
	}
	if !onField {
		t.Fatal("Death didn't return Grizzly Bears")
	}
	if n := lifeDeathTapped(lands); n != 2 {
		t.Errorf("casting Death ({1}{B}) tapped %d lands, want 2", n)
	}
}

func TestSplitHalfCost_LifeCastableWithOneForest(t *testing.T) {
	gs, lands := lifeDeathMainPhase(t, []string{"Forest"})
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("Life ({G}) wasn't cast with a Forest; it was priced at the combined cost")
	}
	if n := lifeDeathTapped(lands); n != 1 {
		t.Errorf("tapped %d lands, want 1", n)
	}
}

const lifeDeathRows = `
{"name": "Life // Death", "oracle_text": "All lands you control become 1/1 creatures until end of turn. They're still lands.\nReturn target creature card from your graveyard to the battlefield. You lose life equal to its mana value.", "type_line": "Sorcery // Sorcery", "mana_cost": "{G} // {1}{B}", "cmc": 3.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Life // Death", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["life"], "layer": null}, "raw": "<per-card:life>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
