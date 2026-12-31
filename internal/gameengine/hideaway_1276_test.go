package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1276 — Hideaway (CR 702.75): the land hides a card when it enters and
// its "play the exiled card" ability grants exactly that card, only when
// its condition holds. Rows are verbatim prod ast_dataset.jsonl entries.
const hideawayRows = `
{"name": "Mosswort Bridge", "oracle_text": "Hideaway 4 (When this land enters, look at the top four cards of your library, exile one face down, then put the rest on the bottom in a random order.)\nThis land enters tapped.\n{T}: Add {G}.\n{G}, {T}: You may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mosswort Bridge", "abilities": [{"__ast_type__": "Keyword", "name": "hideaway", "args": [4], "raw": "hideaway 4"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater"], "layer": null}, "timing_restriction": null, "raw": "{g}, {t}: you may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shelldock Isle", "oracle_text": "Hideaway 4 (When this land enters, look at the top four cards of your library, exile one face down, then put the rest on the bottom in a random order.)\nThis land enters tapped.\n{T}: Add {U}.\n{U}, {T}: You may play the exiled card without paying its mana cost if a library has twenty or fewer cards in it.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Shelldock Isle", "abilities": [{"__ast_type__": "Keyword", "name": "hideaway", "args": [4], "raw": "hideaway 4"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {u}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play the exiled card without paying its mana cost if a library has twenty or fewer cards in it"], "layer": null}, "timing_restriction": null, "raw": "{u}, {t}: you may play the exiled card without paying its mana cost if a library has twenty or fewer cards in it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func hideawayGame(t *testing.T) (*GameState, *gameast.CardAST, *gameast.CardAST) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(hideawayRows)))
	if err != nil {
		t.Fatal(err)
	}
	mb, _ := c.Get("Mosswort Bridge")
	si, _ := c.Get("Shelldock Isle")
	if mb == nil || si == nil {
		t.Fatal("fixture rows missing")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	lib := []*Card{
		{Name: "Forest", Types: []string{"land"}, Owner: 0},
		{Name: "Craterhoof Behemoth", Types: []string{"creature"}, CMC: 8, Owner: 0},
		{Name: "Llanowar Elves", Types: []string{"creature"}, CMC: 1, Owner: 0},
		{Name: "Island", Types: []string{"land"}, Owner: 0},
		{Name: "Fifth Card", Types: []string{"sorcery"}, CMC: 2, Owner: 0},
	}
	gs.Seats[0].Library = lib
	return gs, mb, si
}

func hideawayEnter(gs *GameState, name string, ast *gameast.CardAST) *Permanent {
	card := &Card{Name: name, Types: []string{"land"}, Owner: 0, AST: ast}
	p := &Permanent{Card: card, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	return p
}

func playAbilityIdx(t *testing.T, ast *gameast.CardAST) int {
	t.Helper()
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			if m, ok := a.Effect.(*gameast.ModificationEffect); ok && m.ModKind == "impulse_play" {
				return i
			}
		}
	}
	t.Fatal("no play ability")
	return -1
}

func TestHideaway_EntersAndHidesBestCard(t *testing.T) {
	gs, mb, _ := hideawayGame(t)
	p := hideawayEnter(gs, "Mosswort Bridge", mb)
	if p.HideawayCard == nil || p.HideawayCard.Name != "Craterhoof Behemoth" {
		t.Fatalf("hidden card = %v, want Craterhoof Behemoth", p.HideawayCard)
	}
	if !hideawayCardInExile(gs, p) {
		t.Fatalf("hidden card is not in exile")
	}
	lib := gs.Seats[0].Library
	if len(lib) != 4 || lib[0].Name != "Fifth Card" {
		t.Errorf("library %v: want the fifth card on top and the other three on the bottom", cardNames(lib))
	}
}

func TestHideaway_PlayNeedsItsCondition(t *testing.T) {
	gs, mb, _ := hideawayGame(t)
	p := hideawayEnter(gs, "Mosswort Bridge", mb)
	idx := playAbilityIdx(t, mb)
	if HideawayPlayUseful(gs, p, idx) {
		t.Errorf("offered with total power 0 (needs 10)")
	}
	act := mb.Abilities[idx].(*gameast.Activated)
	ResolveEffect(gs, p, act.Effect)
	if _, ok := gs.ZoneCastGrants[p.HideawayCard]; ok {
		t.Errorf("granted the hidden card with the condition unmet")
	}
	if len(gs.Seats[0].Library) != 4 {
		t.Errorf("library %d: the play ability exiled a library card", len(gs.Seats[0].Library))
	}

	addBattlefield(gs, 0, "Big Wurm", 10, 10, "creature")
	if !HideawayPlayUseful(gs, p, idx) {
		t.Errorf("not offered with total power 10")
	}
	hidden := p.HideawayCard
	ResolveEffect(gs, p, act.Effect)
	DrainStack(gs)
	// The hidden card is played as the ability resolves (CR 608.2g), for
	// free: it has left exile.
	for _, c := range gs.Seats[0].Exile {
		if c == hidden {
			t.Fatalf("the hidden card %s should have been played, still in exile", hidden.DisplayName())
		}
	}
}

func TestHideaway_ShelldockLibraryCondition(t *testing.T) {
	gs, _, si := hideawayGame(t)
	p := hideawayEnter(gs, "Shelldock Isle", si)
	idx := playAbilityIdx(t, si)
	gs.Seats[1].Library = make([]*Card, 30)
	for i := range gs.Seats[1].Library {
		gs.Seats[1].Library[i] = &Card{Name: "x", Owner: 1}
	}
	// Seat 0's library has 4 cards: "a library has twenty or fewer".
	if !HideawayPlayUseful(gs, p, idx) {
		t.Errorf("not offered with a 4-card library on the table")
	}
}

func cardNames(cs []*Card) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}
