package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "You may play lands and cast spells from the top of your library." The
// cast permission now follows the top card; Bolas's Citadel used to grant
// only the card on top as it entered. Rows are verbatim export entries.
const topLibRows = `
{"name": "Bolas's Citadel", "oracle_text": "You may look at the top card of your library any time.\nYou may play lands and cast spells from the top of your library. If you cast a spell this way, pay life equal to its mana value rather than pay its mana cost.\n{T}, Sacrifice ten nonland permanents: Each opponent loses 10 life.", "type_line": "Legendary Artifact", "mana_cost": "{3}{B}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bolas's Citadel", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "may_peek_top", "args": [], "layer": null}, "raw": "you may look at the top card of your library any time"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_from_top", "args": ["you may play lands and cast spells from the top of your library"], "layer": null}, "raw": "you may play lands and cast spells from the top of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_alt_path", "args": [], "layer": null}, "pay life equal to its mana value rather than pay its mana cost"], "layer": null}, "raw": "if you cast a spell this way, pay life equal to its mana value rather than pay its mana cost"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": 10, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 10, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice ten nonland permanents: each opponent loses 10 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Future Sight", "oracle_text": "Play with the top card of your library revealed.\nYou may play lands and cast spells from the top of your library.", "type_line": "Enchantment", "mana_cost": "{2}{U}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Future Sight", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "top_card_revealed", "args": [], "layer": null}, "raw": "play with the top card of your library revealed"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_from_top", "args": ["you may play lands and cast spells from the top of your library"], "layer": null}, "raw": "you may play lands and cast spells from the top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func topLibGame(t *testing.T, name string) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(topLibRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(149)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "artifact")
	for _, c := range []*Card{
		{Name: "Hill Giant", Owner: 0, CMC: 4, ManaCostString: "{3}{R}", Types: []string{"creature"}, BasePower: 3, BaseToughness: 3},
		{Name: "Sol Ring", Owner: 0, CMC: 1, ManaCostString: "{1}", Types: []string{"artifact"}},
		{Name: "Wastes", Owner: 0, Types: []string{"land"}},
		{Name: "Shock", Owner: 0, CMC: 1, ManaCostString: "{R}", Types: []string{"instant"}},
	} {
		gs.Seats[0].Library = append(gs.Seats[0].Library, c)
	}
	return gs
}

func castTop(t *testing.T, gs *GameState) {
	t.Helper()
	top := gs.Seats[0].Library[0]
	grant := GetZoneCastGrant(gs, top)
	if grant == nil {
		t.Fatalf("no permission to cast %s from the top of the library", top.Name)
	}
	if _, err := CastFromZone(gs, 0, top, ZoneLibrary, grant, nil); err != nil {
		t.Fatalf("cast %s: %v", top.Name, err)
	}
	DrainStack(gs)
}

func TestTopOfLibraryCast_CitadelEachTopCard(t *testing.T) {
	gs := topLibGame(t, "Bolas's Citadel")
	start := gs.Seats[0].Life
	castTop(t, gs)
	castTop(t, gs)
	if got := start - gs.Seats[0].Life; got != 5 {
		t.Fatalf("Hill Giant then Sol Ring for life: paid %d, want 4+1", got)
	}
	second := gs.Seats[0].Library[1]
	if GetZoneCastGrant(gs, second) != nil {
		t.Fatal("only the top card may be cast")
	}
}

// Sibling (not on the benchmark): Future Sight casts each top card for its
// mana cost.
func TestTopOfLibraryCast_FutureSight(t *testing.T) {
	gs := topLibGame(t, "Future Sight")
	gs.Seats[0].Mana = &ColoredManaPool{R: 1, C: 4}
	gs.Seats[0].ManaPool = 5
	start := gs.Seats[0].Life
	castTop(t, gs)
	castTop(t, gs)
	if gs.Seats[0].Life != start {
		t.Fatal("Future Sight pays mana, not life")
	}
	if n := len(gs.Seats[0].Battlefield); n != 3 {
		t.Fatalf("Hill Giant and Sol Ring entered, battlefield %d", n)
	}
}
