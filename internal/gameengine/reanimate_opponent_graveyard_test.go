package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Put target creature card from an opponent's graveyard onto the
// battlefield under your control." The exporter left the sentence as
// residual text nothing read: Gruesome Encore, Ashen Powder and Macabre
// Mockery did nothing, and Gruesome Encore's end-step clause logged
// delayed_rider_no_referent. astload reanimate_opponent_graveyard.go
// rebuilds it as a Reanimate from the opponents' graveyards. 4 seats;
// verbatim prod ast_dataset.jsonl rows.

func TestReanimateOpponentGraveyard_Spells(t *testing.T) {
	cases := []struct {
		name   string
		haste  bool
		leaves string // "" stays, "exile" or "graveyard" at the next end step
	}{
		{"Gruesome Encore", true, "exile"},
		{"Ashen Powder", false, ""},
		{"Macabre Mockery", true, "graveyard"},
	}
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(reanimateOpponentGraveyardRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast, _ := c.Get(tc.name)
			if ast == nil {
				t.Fatalf("no AST for %s", tc.name)
			}
			gs := NewGameState(4, rand.New(rand.NewSource(61)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			mine := &Card{Name: "My Dead Titan", Owner: 0, Types: []string{"creature"}, CMC: 9, BasePower: 9, BaseToughness: 9}
			gs.Seats[0].Graveyard = []*Card{mine}
			var best *Card
			for i := 1; i < 4; i++ {
				gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
				cr := &Card{Name: "Opponent Creature", Owner: i, Types: []string{"creature"}, CMC: i + 1, BasePower: i + 1, BaseToughness: i + 1}
				land := &Card{Name: "Opponent Land", Owner: i, Types: []string{"land"}, CMC: 0}
				gs.Seats[i].Graveyard = []*Card{cr, land}
				if i == 3 {
					best = cr
				}
			}
			card := &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
			gs.Seats[0].Hand = []*Card{card}
			AddMana(gs, gs.Seats[0], "any", 6, "test")
			done := make(chan struct{})
			go func() {
				defer close(done)
				if err := CastSpell(gs, 0, card, nil); err != nil {
					t.Errorf("cast: %v", err)
					return
				}
				DrainStack(gs)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("did not finish in 10s")
			}
			var got *Permanent
			for _, p := range gs.Seats[0].Battlefield {
				if p.Card == mine {
					t.Fatalf("%s returned the caster's own creature card", tc.name)
				}
				if p.Card == best {
					got = p
				}
			}
			if got == nil {
				t.Fatalf("%s did not put the opponent's creature card onto the battlefield under its caster's control", tc.name)
			}
			if got.Owner != 3 || got.Controller != 0 {
				t.Errorf("owner %d controller %d, want owner 3 controller 0", got.Owner, got.Controller)
			}
			if cardIn(gs.Seats[3].Graveyard, best) {
				t.Errorf("the card is still in its owner's graveyard too")
			}
			if gs.HasKeywordOf(got, "haste") != tc.haste {
				t.Errorf("haste = %v, want %v", !tc.haste, tc.haste)
			}
			if tc.name == "Macabre Mockery" && gs.PowerOf(got) != 6 {
				t.Errorf("Macabre Mockery: power %d, want 4+2", gs.PowerOf(got))
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			switch tc.leaves {
			case "":
				if !permOnBattlefield(gs, got) {
					t.Errorf("the creature left the battlefield")
				}
			case "exile":
				if permOnBattlefield(gs, got) || !cardIn(gs.Seats[3].Exile, best) {
					t.Errorf("the creature was not exiled at the end step (to its owner's exile)")
				}
			case "graveyard":
				if permOnBattlefield(gs, got) || !cardIn(gs.Seats[3].Graveyard, best) {
					t.Errorf("the creature was not sacrificed at the end step (to its owner's graveyard)")
				}
			}
		})
	}
}

const reanimateOpponentGraveyardRows = `
{"name": "Gruesome Encore", "oracle_text": "Put target creature card from an opponent's graveyard onto the battlefield under your control. It gains haste. Exile it at the beginning of the next end step. If that creature would leave the battlefield, exile it instead of putting it anywhere else.", "type_line": "Sorcery", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gruesome Encore", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put target creature card from an opponent's graveyard onto the battlefield under your control"], "layer": null}], "layer": null}, "raw": "put target creature card from an opponent's graveyard onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["that creature would leave the battlefield", "exile it instead of putting it anywhere else"], "layer": null}, "raw": "if that creature would leave the battlefield, exile it instead of putting it anywhere else"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ashen Powder", "oracle_text": "Put target creature card from an opponent's graveyard onto the battlefield under your control.", "type_line": "Sorcery", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Ashen Powder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put target creature card from an opponent's graveyard onto the battlefield under your control"], "layer": null}], "layer": null}, "raw": "put target creature card from an opponent's graveyard onto the battlefield under your control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Macabre Mockery", "oracle_text": "Put target creature card from an opponent's graveyard onto the battlefield under your control. It gets +2/+0 and gains haste until end of turn. Sacrifice it at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{2}{B}{R}", "cmc": 4.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Macabre Mockery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put target creature card from an opponent's graveyard onto the battlefield under your control"], "layer": null}], "layer": null}, "raw": "put target creature card from an opponent's graveyard onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_buff_and_grant", "args": ["it gets +2/+0 and gains haste until end of turn"], "layer": null}, "raw": "it gets +2/+0 and gains haste until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
