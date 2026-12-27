package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Threaten-style steal spells the exporter wrote as a lone <per-card:…>
// placeholder with no handler (they resolved and did nothing): Slave of
// Bolas, Unexpected Request, Harness by Force. astload
// placeholder_sentences.go rebuilds them from GainControl + untap + haste
// (+ the delayed sacrifice). 4 seats; verbatim prod ast_dataset.jsonl rows.

func placeholderStealCast(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderStealRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	mine.Tapped = true
	var victim *Permanent
	for seat := 1; seat < 4; seat++ {
		p := addBattlefield(gs, seat, "Opponent Creature", seat, seat, "creature")
		p.Owner, p.Card.Owner = seat, seat
		p.Tapped = true
		if seat == 3 {
			victim = p // the biggest
		}
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 4}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 8, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs, victim
}

func stolenBy(gs *GameState, seat int) []*Permanent {
	var out []*Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && p.Card.Owner != seat {
			out = append(out, p)
		}
	}
	return out
}

func TestPlaceholderSteal_TakesUntapsAndHastes(t *testing.T) {
	cases := []struct {
		name      string
		permanent bool // control stays; the creature is sacrificed at the end step
	}{
		{"Slave of Bolas", true},
		{"Unexpected Request", false},
		{"Harness by Force", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs, _ := placeholderStealCast(t, tc.name)
			got := stolenBy(gs, 0)
			if len(got) != 1 {
				t.Fatalf("%s: seat 0 controls %d opponents' creatures, want 1", tc.name, len(got))
			}
			p := got[0]
			owner := p.Card.Owner
			if p.Tapped {
				t.Errorf("%s: the stolen creature is still tapped", tc.name)
			}
			if p.SummoningSick && !gs.HasKeywordOf(p, "haste") {
				t.Errorf("%s: the stolen creature can't attack this turn", tc.name)
			}
			if p.Owner != owner {
				t.Errorf("%s: Permanent.Owner=%d, want %d (control changes, ownership does not)", tc.name, p.Owner, owner)
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			if tc.permanent {
				if permOnBattlefield(gs, p) {
					t.Fatalf("%s: the creature was not sacrificed at the end step", tc.name)
				}
				if !cardIn(gs.Seats[owner].Graveyard, p.Card) {
					t.Errorf("%s: the sacrificed creature is not in its owner's graveyard", tc.name)
				}
				return
			}
			if !permOnBattlefield(gs, p) {
				t.Fatalf("%s: the creature left the battlefield", tc.name)
			}
			ExpireTempControlGrants(gs)
			if p.Controller != owner {
				t.Errorf("%s: control did not return at end of turn (controller %d)", tc.name, p.Controller)
			}
		})
	}
}

const placeholderStealRows = `
{"name": "Slave of Bolas", "oracle_text": "Gain control of target creature. Untap that creature. It gains haste until end of turn. Sacrifice it at the beginning of the next end step.", "type_line": "Sorcery", "mana_cost": "{3}{U/R}{B}", "cmc": 5.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Slave of Bolas", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["slave_of_bolas"], "layer": null}, "raw": "<per-card:slave_of_bolas>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unexpected Request", "oracle_text": "Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn. You may attach an Equipment you control to that creature. If you do, unattach it at the beginning of the next end step.", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Unexpected Request", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["unexpected_request"], "layer": null}, "raw": "<per-card:unexpected_request>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Harness by Force", "oracle_text": "Strive — This spell costs {2}{R} more to cast for each target beyond the first.\nGain control of any number of target creatures until end of turn. Untap those creatures. They gain haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Harness by Force", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["harness_by_force"], "layer": null}, "raw": "<per-card:harness_by_force>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
