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
// ResolveTemptingOffer. Each opponent decides by DefaultTemptingOfferAccept
// (tempting_offer_accept.go): it takes an offer that gives it something it
// can use, and declines Tempt with Vengeance (hasty attackers for the
// caster). The caster gets the base effect once plus once more per
// accepting opponent. 4 seats; verbatim prod ast_dataset.jsonl rows.

func TestPlaceholderTemptingOffer_CasterGetsTheBaseEffect(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderTemptingOfferRows)))
	if err != nil {
		t.Fatal(err)
	}
	count := func(gs *GameState, seat int, pred func(p *Permanent) bool) int {
		n := 0
		for _, p := range gs.Seats[seat].Battlefield {
			if pred(p) {
				n++
			}
		}
		return n
	}
	forest := func(p *Permanent) bool { return p.Card.Name == "Library Forest" }
	token := func(p *Permanent) bool { return p.IsToken() }
	dragon := func(p *Permanent) bool { return p.Card.Name == "Dead Dragon" }
	cases := []struct {
		name string
		// accepted: every opponent takes the offer (3), or none (0).
		accepted int
		check    func(t *testing.T, gs *GameState, seat, copies int)
	}{
		{"Tempt with Discovery", 3, func(t *testing.T, gs *GameState, seat, copies int) {
			if n := count(gs, seat, forest); n != copies {
				t.Errorf("seat %d: %d lands searched onto the battlefield, want %d", seat, n, copies)
			}
		}},
		{"Tempt with Bunnies", 3, func(t *testing.T, gs *GameState, seat, copies int) {
			if got := len(gs.Seats[seat].Hand); got != copies {
				t.Errorf("seat %d: hand %d, want %d", seat, got, copies)
			}
			if n := count(gs, seat, token); n != copies {
				t.Errorf("seat %d: %d rabbit tokens, want %d", seat, n, copies)
			}
		}},
		{"Tempt with Vengeance", 0, func(t *testing.T, gs *GameState, seat, copies int) {
			n := 0
			for _, p := range gs.Seats[seat].Battlefield {
				if p.IsToken() {
					n++
					if !gs.HasKeywordOf(p, "haste") {
						t.Errorf("an Elemental token has no haste")
					}
				}
			}
			if n != 3*copies {
				t.Errorf("seat %d: %d Elemental tokens, want %d", seat, n, 3*copies)
			}
		}},
		{"Tempt with Immortality", 3, func(t *testing.T, gs *GameState, seat, copies int) {
			if n := count(gs, seat, dragon); n != copies {
				t.Errorf("seat %d: %d creature cards returned, want %d", seat, n, copies)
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
				gs.Seats[i].Library = nil
				gs.Seats[i].Graveyard = nil
				for k := 0; k < 4; k++ {
					gs.Seats[i].Library = append(gs.Seats[i].Library,
						&Card{Name: "Library Card", Owner: i, Types: []string{"instant"}},
						&Card{Name: "Library Forest", Owner: i, Types: []string{"basic", "land", "forest"}})
					gs.Seats[i].Graveyard = append(gs.Seats[i].Graveyard,
						&Card{Name: "Dead Dragon", Owner: i, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 5})
				}
			}
			card := &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
			// X = 3 for Tempt with Vengeance (the stack item carries the
			// locked X, as a cast does).
			gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, ChosenX: 3, Effect: collectSpellEffect(card)})
			DrainStack(gs)
			// The caster: the base once, plus once per accepting opponent.
			tc.check(t, gs, 0, 1+tc.accepted)
			for i := 1; i < 4; i++ {
				want := 0
				if tc.accepted > 0 {
					want = 1
				}
				tc.check(t, gs, i, want)
			}
		})
	}
}

// An opponent with nothing to gain declines: Tempt with Discovery with no
// land left in that opponent's library, Tempt with Immortality with no
// creature card in its graveyard.
func TestTemptingOffer_DeclinesWhenNothingToGain(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderTemptingOfferRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Tempt with Discovery", "Tempt with Immortality"} {
		t.Run(name, func(t *testing.T) {
			ast, _ := c.Get(name)
			gs := NewGameState(4, rand.New(rand.NewSource(72)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			for i := range gs.Seats {
				gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i, Types: []string{"instant"}}}
				gs.Seats[i].Graveyard = nil
			}
			// Only seat 2 can use the offer.
			gs.Seats[2].Library = append(gs.Seats[2].Library, &Card{Name: "Library Forest", Owner: 2, Types: []string{"basic", "land", "forest"}})
			gs.Seats[2].Graveyard = []*Card{{Name: "Dead Dragon", Owner: 2, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 5}}
			gs.Seats[0].Library = append(gs.Seats[0].Library,
				&Card{Name: "Library Forest", Owner: 0, Types: []string{"basic", "land", "forest"}},
				&Card{Name: "Library Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
			gs.Seats[0].Graveyard = []*Card{
				{Name: "Dead Dragon", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 5},
				{Name: "Dead Dragon", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 5},
			}
			card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
			gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, Effect: collectSpellEffect(card)})
			DrainStack(gs)
			if n := len(gs.Seats[0].Battlefield); n != 2 {
				t.Errorf("caster has %d permanents, want 2 (base + one accepting opponent)", n)
			}
			for i := 1; i < 4; i++ {
				want := 0
				if i == 2 {
					want = 1
				}
				if n := len(gs.Seats[i].Battlefield); n != want {
					t.Errorf("seat %d has %d permanents, want %d", i, n, want)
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
