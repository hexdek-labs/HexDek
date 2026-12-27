package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tempting offer spells the exporter wrote as lone <per-card:…>
// placeholders with no handler (they did nothing): Tempt with Discovery,
// Bunnies, Vengeance and Immortality. astload placeholder_sentences.go
// rebuilds the base effect as a "tempting_offer" effect resolved through
// ResolveTemptingOffer. No decision layer is wired for the opponents'
// "may", so they decline and the caster gets the base effect once.
// 4 seats; verbatim prod ast_dataset.jsonl rows.

func TestPlaceholderTemptingOffer_CasterGetsTheBaseEffect(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderTemptingOfferRows)))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		check func(t *testing.T, gs *GameState, before int)
	}{
		{"Tempt with Discovery", func(t *testing.T, gs *GameState, _ int) {
			lands := 0
			for _, p := range gs.Seats[0].Battlefield {
				if p.Card.Name == "Library Forest" {
					lands++
				}
			}
			if lands != 1 {
				t.Errorf("%d lands searched onto the battlefield, want 1", lands)
			}
		}},
		{"Tempt with Bunnies", func(t *testing.T, gs *GameState, before int) {
			if got := len(gs.Seats[0].Hand); got != before+1 {
				t.Errorf("hand %d, want %d (drew a card)", got, before+1)
			}
			rabbits := 0
			for _, p := range gs.Seats[0].Battlefield {
				if p.IsToken() {
					rabbits++
				}
			}
			if rabbits != 1 {
				t.Errorf("%d rabbit tokens, want 1", rabbits)
			}
		}},
		{"Tempt with Vengeance", func(t *testing.T, gs *GameState, _ int) {
			n := 0
			for _, p := range gs.Seats[0].Battlefield {
				if p.IsToken() {
					n++
					if !gs.HasKeywordOf(p, "haste") {
						t.Errorf("an Elemental token has no haste")
					}
				}
			}
			if n != 3 {
				t.Errorf("%d Elemental tokens, want X=3", n)
			}
		}},
		{"Tempt with Immortality", func(t *testing.T, gs *GameState, _ int) {
			back := false
			for _, p := range gs.Seats[0].Battlefield {
				if p.Card.Name == "Dead Dragon" {
					back = true
				}
			}
			if !back {
				t.Errorf("the creature card did not return from the graveyard")
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast, _ := c.Get(tc.name)
			if ast == nil {
				t.Fatalf("no AST for %s", tc.name)
			}
			gs := NewGameState(4, rand.New(rand.NewSource(71)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			for i := range gs.Seats {
				gs.Seats[i].Library = []*Card{
					{Name: "Library Card", Owner: i, Types: []string{"instant"}},
					{Name: "Library Forest", Owner: i, Types: []string{"basic", "land", "forest"}},
					{Name: "Library Card", Owner: i, Types: []string{"instant"}},
				}
				gs.Seats[i].Graveyard = []*Card{{Name: "Dead Dragon", Owner: i, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 5}}
			}
			card := &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
			// X = 3 for Tempt with Vengeance (the stack item carries the
			// locked X, as a cast does).
			gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, ChosenX: 3, Effect: collectSpellEffect(card)})
			DrainStack(gs)
			tc.check(t, gs, 0)
			for i := 1; i < 4; i++ {
				if len(gs.Seats[i].Battlefield) != 0 {
					t.Errorf("seat %d got permanents without accepting", i)
				}
			}
		})
	}
}

const placeholderTemptingOfferRows = `
{"name": "Tempt with Discovery", "oracle_text": "Tempting offer — Search your library for a land card and put it onto the battlefield. Each opponent may search their library for a land card and put it onto the battlefield. For each opponent who searches a library this way, search your library for a land card and put it onto the battlefield. Then each player who searched a library this way shuffles.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tempt with Discovery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempting_offer_search_land"], "layer": null}, "raw": "<per-card:tempting_offer_search_land>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempt_discovery_self_extra_per_taker"], "layer": null}, "raw": "<per-card:tempt_discovery_self_extra_per_taker>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tempt with Bunnies", "oracle_text": "Tempting Offer — Draw a card and create a 1/1 white Rabbit creature token. Then each opponent may draw a card and create a 1/1 white Rabbit creature token. For each opponent who does, you draw a card and you create a 1/1 white Rabbit creature token.", "type_line": "Sorcery", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Tempt with Bunnies", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempting_offer_draw_and_rabbit"], "layer": null}, "raw": "<per-card:tempting_offer_draw_and_rabbit>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempt_bunnies_self_extra_per_taker"], "layer": null}, "raw": "<per-card:tempt_bunnies_self_extra_per_taker>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tempt with Vengeance", "oracle_text": "Tempting offer — Create X 1/1 red Elemental creature tokens with haste. Each opponent may create X 1/1 red Elemental creature tokens with haste. For each opponent who does, create X 1/1 red Elemental creature tokens with haste.", "type_line": "Sorcery", "mana_cost": "{X}{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Tempt with Vengeance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempting_offer_x_haste_elemental"], "layer": null}, "raw": "<per-card:tempting_offer_x_haste_elemental>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempt_vengeance_self_extra_per_taker"], "layer": null}, "raw": "<per-card:tempt_vengeance_self_extra_per_taker>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tempt with Immortality", "oracle_text": "Tempting offer — Return a creature card from your graveyard to the battlefield. Each opponent may return a creature card from their graveyard to the battlefield. For each opponent who does, return a creature card from your graveyard to the battlefield.", "type_line": "Sorcery", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tempt with Immortality", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["tempt_with_immortality"], "layer": null}, "raw": "<per-card:tempt_with_immortality>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
