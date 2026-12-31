package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Hideaway's "You may play the exiled card without paying its mana cost
// if ..." is done as the ability resolves (CR 608.2g); the engine only
// granted a permission for the rest of the turn, which nothing used.
// Rows are verbatim; four seats.
const hwPlayRows = `{"name": "Mosswort Bridge", "oracle_text": "Hideaway 4 (When this land enters, look at the top four cards of your library, exile one face down, then put the rest on the bottom in a random order.)\nThis land enters tapped.\n{T}: Add {G}.\n{G}, {T}: You may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mosswort Bridge", "abilities": [{"__ast_type__": "Keyword", "name": "hideaway", "args": [4], "raw": "hideaway 4"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater"], "layer": null}, "timing_restriction": null, "raw": "{g}, {t}: you may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blightsteel Colossus", "oracle_text": "Trample, infect, indestructible\nIf Blightsteel Colossus would be put into a graveyard from anywhere, reveal Blightsteel Colossus and shuffle it into its owner's library instead.", "type_line": "Artifact Creature — Phyrexian Golem", "mana_cost": "{12}", "cmc": 12.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Blightsteel Colossus", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "infect", "args": [], "raw": "infect"}, {"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "this_would_zone_change", "args": ["die_anywhere"], "layer": null}, "reveal ~ and shuffle it into its owner's library instead"], "layer": null}, "raw": "if ~ would be put into a graveyard from anywhere, reveal ~ and shuffle it into its owner's library instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shelldock Isle", "oracle_text": "Hideaway 4 (When this land enters, look at the top four cards of your library, exile one face down, then put the rest on the bottom in a random order.)\nThis land enters tapped.\n{T}: Add {U}.\n{U}, {T}: You may play the exiled card without paying its mana cost if a library has twenty or fewer cards in it.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Shelldock Isle", "abilities": [{"__ast_type__": "Keyword", "name": "hideaway", "args": [4], "raw": "hideaway 4"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {u}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play the exiled card without paying its mana cost if a library has twenty or fewer cards in it"], "layer": null}, "timing_restriction": null, "raw": "{u}, {t}: you may play the exiled card without paying its mana cost if a library has twenty or fewer cards in it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func hwPlayGame(t *testing.T, land string) (*GameState, *Permanent, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(hwPlayRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(702)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	la, ok := corpus.Get(land)
	if !ok {
		t.Fatalf("fixture missing %q", land)
	}
	l := addBattlefieldWithAST(gs, 1, land, 0, 0, la, "land")
	ba, _ := corpus.Get("Blightsteel Colossus")
	bc := &Card{Name: "Blightsteel Colossus", Owner: 1, AST: ba, Types: []string{"artifact", "creature"},
		ManaCostString: "{12}", CMC: 12, BasePower: 11, BaseToughness: 11}
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, bc)
	l.HideawayCard = bc
	return gs, l, bc
}

func hwActivatePlay(t *testing.T, gs *GameState, l *Permanent) {
	t.Helper()
	for i := range l.Card.AST.Abilities {
		if HideawayPlayCard(gs, l, i) != nil {
			AddMana(gs, gs.Seats[1], "G", 1, "probe")
			AddMana(gs, gs.Seats[1], "U", 1, "probe")
			if err := ActivateAbility(gs, 1, l, i, nil); err != nil {
				t.Fatalf("activate the hideaway play ability: %v", err)
			}
			DrainStack(gs)
			return
		}
	}
	t.Fatal("no usable hideaway play ability")
}

func hwOnBF(gs *GameState, c *Card) bool {
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == c {
			return true
		}
	}
	return false
}

func TestHideaway_MosswortBridgePlaysTheCard(t *testing.T) {
	gs, l, bc := hwPlayGame(t, "Mosswort Bridge")
	addBattlefield(gs, 1, "Colossal Dreadmaw", 6, 6, "creature")
	addBattlefield(gs, 1, "Colossal Dreadmaw", 6, 6, "creature")
	hwActivatePlay(t, gs, l)
	if !hwOnBF(gs, bc) {
		t.Fatal("twelve power: Blightsteel Colossus is cast as the ability resolves")
	}
}

// Sibling (not on the benchmark): Shelldock Isle, a library of twenty or
// fewer cards.
func TestHideaway_ShelldockIsle(t *testing.T) {
	gs, l, bc := hwPlayGame(t, "Shelldock Isle")
	hwActivatePlay(t, gs, l)
	if !hwOnBF(gs, bc) {
		t.Fatal("an empty library: Shelldock Isle plays the hidden card")
	}
}
