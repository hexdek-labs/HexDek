package hat

// Collective Brutality's third mode is "target opponent loses 2 life and
// you gain 2 life". The exporter cut "and you gain 2 life" out of the
// Choice into an effect after it, so the caster gained 2 life whichever
// mode they chose. Row from the candidate export with the fix (not yet
// the live dataset); four seats, the opponent with the creature is seat 2.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestModeSet_CollectiveBrutalityLifeGainStaysInItsMode(t *testing.T) {
	for _, tc := range []struct {
		name         string
		handCards    int
		wantGain     int
		wantDiscards int
	}{
		// No card to pay escalate with: one mode, the -2/-2; no life.
		{"one mode", 0, 0, 0},
		// One card: escalate once, -2/-2 and the drain.
		{"escalate once", 1, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corpus, err := astload.LoadReader(strings.NewReader(brutalityRow))
			if err != nil {
				t.Fatal(err)
			}
			gs := modeSetGame(t, &GreedyHat{})
			bear := modeSetPerm(gs, 2, "Bear", []string{"creature", "bear"}, 2, 2)
			for i := 0; i < tc.handCards; i++ {
				gs.Seats[0].Hand = append(gs.Seats[0].Hand, &gameengine.Card{Name: "Spare", Owner: 0, Types: []string{"land"}})
			}
			life := gs.Seats[0].Life
			gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
			gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
			modeSetCast(t, gs, corpus, "Collective Brutality", "{1}{B}", 2, []string{"sorcery"})
			if modeSetOnBF(gs, bear) {
				t.Errorf("the -2/-2 mode did not kill the 2/2")
			}
			if got := gs.Seats[0].Life - life; got != tc.wantGain {
				t.Errorf("caster gained %d life, want %d", got, tc.wantGain)
			}
			if got := len(gs.Seats[0].Graveyard) - 1; got != tc.wantDiscards {
				t.Errorf("%d cards discarded for escalate, want %d", got, tc.wantDiscards)
			}
		})
	}
}

const brutalityRow = `{"name": "Collective Brutality", "oracle_text": "Escalate—Discard a card. (Pay this cost for each mode chosen beyond the first.)\nChoose one or more —\n• Target opponent reveals their hand. You choose an instant or sorcery card from it. That player discards that card.\n• Target creature gets -2/-2 until end of turn.\n• Target opponent loses 2 life and you gain 2 life.", "type_line": "Sorcery", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Collective Brutality", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_escalate_nonmana", "args": [], "layer": null}, "raw": "escalate-discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "targeted_effect", "args": ["target opponent reveals their hand. you choose an instant or sorcery card from it. that player discards that card"], "layer": null}, {"__ast_type__": "Buff", "kind": "buff", "power": -2, "toughness": -2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "pick": "1+", "or_more": true}], "layer": null}, "raw": "choose one or more — • target opponent reveals their hand. you choose an instant or sorcery card from it. that player discards that card. ; • target creature gets -2/-2 until end of turn. ; • target opponent loses 2 life and you gain 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["collective_brutality_choose_one_or_more"], "layer": null}, "raw": "<yield:per-card:collective_brutality_choose_one_or_more>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["collective_brutality_iss_targeted_discard"], "layer": null}, "raw": "<yield:per-card:collective_brutality_iss_targeted_discard>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["collective_brutality_target_minus_2_minus_2"], "layer": null}, "raw": "<yield:per-card:collective_brutality_target_minus_2_minus_2>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["collective_brutality_drain_2"], "layer": null}, "raw": "<yield:per-card:collective_brutality_drain_2>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
