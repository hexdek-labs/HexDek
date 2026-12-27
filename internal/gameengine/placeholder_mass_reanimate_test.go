package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Mass temporary reanimation placeholders (astload placeholder_sentences.go
// + reanimate_those.go): Rally the Ancestors and Wake the Dead were lone
// <long-tail:…> placeholders that resolved doing nothing. Verbatim prod
// ast_dataset.jsonl rows; 4 seats, the caster on seat 1.

func massReanimateSetup(t *testing.T, name string) (*GameState, *Card, []*Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(massReanimateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
	gs.Turn, gs.Active = 5, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	var gy []*Card
	for _, mv := range []int{1, 2, 3, 5} {
		gy = append(gy, &Card{Name: "Dead Creature", Owner: 1, Types: []string{"creature"}, BasePower: mv, BaseToughness: mv, CMC: mv})
	}
	gs.Seats[1].Graveyard = append([]*Card(nil), gy...)
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		if i != 1 {
			// Only the caster's graveyard is returned from.
			gs.Seats[i].Graveyard = []*Card{{Name: "Opponent Creature", Owner: i, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1, CMC: 1}}
		}
	}
	return gs, &Card{Name: name, AST: ast, Owner: 1, Types: []string{"instant"}, CMC: 2, ManaCostString: "{X}{W}{W}"}, gy
}

func massReanimateResolve(gs *GameState, spell *Card, x int) {
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 1, Card: spell, ChosenX: x, Effect: collectSpellEffect(spell)})
	DrainStack(gs)
}

func massReanimateOnBF(gs *GameState, seat int, c *Card) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == c {
			return true
		}
	}
	return false
}

func TestRallyTheAncestors_ReturnsAndExilesAtNextUpkeep(t *testing.T) {
	gs, spell, gy := massReanimateSetup(t, "Rally the Ancestors")
	massReanimateResolve(gs, spell, 3)
	for i, c := range gy {
		if want := i < 3; massReanimateOnBF(gs, 1, c) != want {
			t.Errorf("mana value %d creature on the battlefield = %v, want %v (X=3)", c.CMC, !want, want)
		}
	}
	if !cardIn(gs.Seats[1].Exile, spell) {
		t.Errorf("Rally the Ancestors did not exile itself")
	}
	if len(gs.Seats[0].Battlefield)+len(gs.Seats[2].Battlefield)+len(gs.Seats[3].Battlefield) != 0 {
		t.Errorf("an opponent's graveyard creature was returned")
	}
	// The next end step and an opponent's upkeep leave them alone; the
	// caster's next upkeep exiles all three.
	FireDelayedTriggers(gs, "ending", "end")
	gs.Turn, gs.Active = 6, 2
	FireDelayedTriggers(gs, "beginning", "upkeep")
	for i := 0; i < 3; i++ {
		if !massReanimateOnBF(gs, 1, gy[i]) {
			t.Fatalf("the mana value %d creature left before its controller's next upkeep", gy[i].CMC)
		}
	}
	gs.Turn, gs.Active = 9, 1
	FireDelayedTriggers(gs, "beginning", "upkeep")
	for i := 0; i < 3; i++ {
		if massReanimateOnBF(gs, 1, gy[i]) || !cardIn(gs.Seats[1].Exile, gy[i]) {
			t.Errorf("the mana value %d creature was not exiled at the caster's next upkeep", gy[i].CMC)
		}
	}
}

func TestWakeTheDead_ReturnsXAndSacrificesAtEndStep(t *testing.T) {
	gs, spell, gy := massReanimateSetup(t, "Wake the Dead")
	gs.Active = 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	if !CastTimingRestrictionOK(gs, 1, spell) {
		t.Errorf("Wake the Dead refused during combat on an opponent's turn")
	}
	gs.Active = 1
	if CastTimingRestrictionOK(gs, 1, spell) {
		t.Errorf("Wake the Dead castable during combat on its controller's own turn")
	}
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	if CastTimingRestrictionOK(gs, 1, spell) {
		t.Errorf("Wake the Dead castable outside combat")
	}
	massReanimateResolve(gs, spell, 2)
	n := 0
	for _, c := range gy {
		if massReanimateOnBF(gs, 1, c) {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("X=2 returned %d creatures", n)
	}
	FireDelayedTriggers(gs, "ending", "end")
	for _, c := range gy {
		if massReanimateOnBF(gs, 1, c) {
			t.Errorf("a returned creature (mana value %d) survived the next end step", c.CMC)
		}
	}
	// The two sacrificed creatures, the two never returned, and the
	// spell itself.
	if got := len(gs.Seats[1].Graveyard); got != 5 {
		t.Errorf("caster's graveyard holds %d cards, want 5", got)
	}
}

const massReanimateRows = `
{"name": "Rally the Ancestors", "oracle_text": "Return each creature card with mana value X or less from your graveyard to the battlefield. Exile those creatures at the beginning of your next upkeep. Exile Rally the Ancestors.", "type_line": "Instant", "mana_cost": "{X}{W}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rally the Ancestors", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["rally_the_ancestors"], "layer": null}, "raw": "<long-tail:rally_the_ancestors>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wake the Dead", "oracle_text": "Cast this spell only during combat on an opponent's turn.\nReturn X target creature cards from your graveyard to the battlefield. Sacrifice those creatures at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{X}{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Wake the Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["wake_the_dead"], "layer": null}, "raw": "<long-tail:wake_the_dead>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
