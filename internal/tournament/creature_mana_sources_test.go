package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Mana creatures never made mana: the pilot's tapAllManaSources tapped
// lands and mana artifacts only, the response funder likewise, and the AI's
// activation enumerator skips mana abilities. Llanowar Elves and Birds of
// Paradise sat untapped while the spell they could pay for stayed in hand.
// Rows are verbatim prod ast_dataset.jsonl entries.

func creatureManaGame(t *testing.T, dork string, sick bool, hand *gameengine.Card) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(creatureManaRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(dork)
	if !ok {
		t.Fatalf("no row for %q", dork)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	add := func(c *gameengine.Card) *gameengine.Permanent {
		c.Owner = 0
		p := &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		return p
	}
	d := add(&gameengine.Card{Name: dork, AST: ast, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1})
	d.SummoningSick = sick
	add(&gameengine.Card{Name: "Forest", Types: []string{"land", "forest"}, TypeLine: "basic land — forest"})
	hand.Owner = 0
	gs.Seats[0].Hand = []*gameengine.Card{hand}
	return gs, d
}

func inHand(gs *gameengine.GameState, c *gameengine.Card) bool {
	for _, h := range gs.Seats[0].Hand {
		if h == c {
			return true
		}
	}
	return false
}

func TestCreatureMana_LlanowarElvesPaysForATwoDrop(t *testing.T) {
	bears := &gameengine.Card{Name: "Grizzly Bears", Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{1}{G}"}
	gs, elf := creatureManaGame(t, "Llanowar Elves", false, bears)
	runMainPhase(gs, 0, true)
	if inHand(gs, bears) {
		t.Fatal("Grizzly Bears stayed in hand with a Forest and an untapped Llanowar Elves")
	}
	if !elf.Tapped {
		t.Fatal("Llanowar Elves was not tapped for mana")
	}
}

func TestCreatureMana_BirdsMakesTheMissingColour(t *testing.T) {
	sprite := &gameengine.Card{Name: "Blue Two-Drop", Types: []string{"creature"}, BasePower: 1, BaseToughness: 1, CMC: 2, ManaCostString: "{1}{U}"}
	gs, _ := creatureManaGame(t, "Birds of Paradise", false, sprite)
	runMainPhase(gs, 0, true)
	if inHand(gs, sprite) {
		t.Fatal("a {1}{U} spell stayed in hand with a Forest and an untapped Birds of Paradise")
	}
}

func TestCreatureMana_SummoningSickDorkDoesNotTap(t *testing.T) {
	bears := &gameengine.Card{Name: "Grizzly Bears", Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{1}{G}"}
	gs, elf := creatureManaGame(t, "Llanowar Elves", true, bears)
	runMainPhase(gs, 0, true)
	if elf.Tapped {
		t.Fatal("a summoning-sick Llanowar Elves was tapped for mana (CR 302.6)")
	}
	if !inHand(gs, bears) {
		t.Fatal("Grizzly Bears was cast from one Forest")
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const creatureManaRows = `
{"name": "Llanowar Elves", "oracle_text": "{T}: Add {G}.", "type_line": "Creature — Elf Druid", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Llanowar Elves", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Birds of Paradise", "oracle_text": "Flying\n{T}: Add one mana of any color.", "type_line": "Creature — Bird", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Birds of Paradise", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
