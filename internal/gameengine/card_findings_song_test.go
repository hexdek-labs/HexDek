package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

const auditSongRow = `{"name": "Song of Inspiration", "oracle_text": "Choose up to two target permanent cards in your graveyard. Roll a d20 and add the total mana value of those cards.\n1—14 | Return those cards to your hand.\n15+ | Return those cards to your hand. You gain life equal to their total mana value.", "type_line": "Instant", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Song of Inspiration", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "choose_target", "args": ["choose up to two target permanent cards in your graveyard"], "layer": null}], "layer": null}, "raw": "choose up to two target permanent cards in your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}], "layer": null}, "raw": "roll a d20 and add the total mana value of those cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "1-14 | return those cards to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "station_level_ability", "args": [15, "return those cards to your hand"], "layer": null}, "raw": "15+ | return those cards to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to their total mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func auditSongGame(t *testing.T, seed int64) (*GameState, *Card, *Card, *Card, *Card, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(auditSongRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Song of Inspiration")
	if !ok {
		t.Fatal("missing Song AST")
	}
	gs := NewGameState(3, rand.New(rand.NewSource(seed)), nil)
	gs.EventPolicy = EventLogFull
	gs.Active = 0
	gs.Phase = "main"
	gs.Step = "precombat_main"
	for _, s := range gs.Seats {
		s.Life = 40
		s.Library = []*Card{{Name: "Forest", Types: []string{"land"}, Owner: s.Idx}}
	}
	song := &Card{Name: "Song of Inspiration", Owner: 0, Types: []string{"instant"}, CMC: 5, AST: ast}
	a := &Card{Name: "Selected artifact", Owner: 0, Types: []string{"artifact"}, CMC: 9}
	b := &Card{Name: "Selected creature", Owner: 0, Types: []string{"creature"}, CMC: 8}
	control := &Card{Name: "Unselected land", Owner: 0, Types: []string{"land"}}
	instant := &Card{Name: "Illegal instant", Owner: 0, Types: []string{"instant"}, CMC: 5}
	gs.Seats[0].Graveyard = []*Card{a, b, control, instant}
	gs.Seats[0].Hand = []*Card{song}
	gs.Seats[0].ManaPool = 5
	return gs, song, a, b, control, instant
}
func auditSongTarget(c *Card) Target {
	return Target{Kind: TargetKindCard, Card: c, Seat: c.Owner, Zone: "graveyard"}
}
func auditSongHas(cards []*Card, c *Card) bool {
	for _, v := range cards {
		if v == c {
			return true
		}
	}
	return false
}
func auditSongResult(t *testing.T, gs *GameState, expectRoll bool, total int) {
	t.Helper()
	rolls := 0
	roll := 0
	for _, e := range gs.EventLog {
		if e.Source != "Song of Inspiration" {
			continue
		}
		if e.Kind == "roll_die" {
			rolls++
			roll = e.Amount
		}
		if e.Kind == "parser_gap" {
			t.Errorf("AUDIT_MISMATCH: parser gap: %v", e.Details)
		}
	}
	wantRolls := 0
	if expectRoll {
		wantRolls = 1
	}
	if rolls != wantRolls {
		t.Errorf("AUDIT_MISMATCH: rolls=%d want %d", rolls, wantRolls)
	}
	wantLife := 40
	if expectRoll && roll+total >= 15 {
		wantLife += total
	}
	if gs.Seats[0].Life != wantLife {
		t.Errorf("AUDIT_MISMATCH: life=%d want %d, raw roll=%d total=%d", gs.Seats[0].Life, wantLife, roll, total)
	}
}

func TestCardFindings_SongCast(t *testing.T) {
	for _, count := range []int{0, 1, 2} {
		t.Run(map[int]string{0: "zero", 1: "one", 2: "two"}[count], func(t *testing.T) {
			gs, song, a, b, control, instant := auditSongGame(t, 51)
			targets := []Target{auditSongTarget(a), auditSongTarget(b)}[:count]
			if err := CastSpell(gs, 0, song, targets); err != nil {
				t.Errorf("AUDIT_MISMATCH: valid cast rejected: %v", err)
				return
			}
			DrainStack(gs)
			for i, c := range []*Card{a, b} {
				if auditSongHas(gs.Seats[0].Hand, c) != (i < count) {
					t.Errorf("AUDIT_MISMATCH: %s returned incorrectly", c.Name)
				}
			}
			for _, c := range []*Card{control, instant} {
				if !auditSongHas(gs.Seats[0].Graveyard, c) {
					t.Errorf("AUDIT_MISMATCH: unselected card %s moved", c.Name)
				}
			}
			total := []int{0, 9, 17}[count]
			auditSongResult(t, gs, true, total)
		})
	}
}

func TestCardFindings_SongInvalidAnnouncement(t *testing.T) {
	for _, kind := range []string{"instant", "duplicate", "too_many", "opponent"} {
		t.Run(kind, func(t *testing.T) {
			gs, song, a, b, control, instant := auditSongGame(t, 51)
			other := &Card{Name: "Opponent artifact", Owner: 1, Types: []string{"artifact"}}
			gs.Seats[1].Graveyard = []*Card{other}
			choices := map[string][]Target{"instant": {auditSongTarget(instant)}, "duplicate": {auditSongTarget(a), auditSongTarget(a)}, "too_many": {auditSongTarget(a), auditSongTarget(b), auditSongTarget(control)}, "opponent": {auditSongTarget(other)}}
			if err := CastSpell(gs, 0, song, choices[kind]); err == nil {
				t.Error("AUDIT_MISMATCH: accepted illegal targets")
			}
			if !auditSongHas(gs.Seats[0].Hand, song) || gs.Seats[0].ManaPool != 5 {
				t.Error("AUDIT_MISMATCH: invalid announcement spent card or mana")
			}
		})
	}
}

func TestCardFindings_SongResolution(t *testing.T) {
	for _, kind := range []string{"one_illegal", "all_illegal", "leave_and_return"} {
		t.Run(kind, func(t *testing.T) {
			gs, song, a, b, control, _ := auditSongGame(t, 52)
			gs.Seats[0].Hand = nil
			item := &StackItem{Kind: "spell", Card: song, Controller: 0, Effect: collectSpellEffect(song), Targets: []Target{auditSongTarget(a), auditSongTarget(b)}}
			PushStackItem(gs, item)
			MoveCard(gs, a, 0, "graveyard", "exile", "audit_response")
			if kind == "all_illegal" {
				MoveCard(gs, b, 0, "graveyard", "exile", "audit_response")
			}
			if kind == "leave_and_return" {
				MoveCard(gs, a, 0, "exile", "graveyard", "audit_response")
			}
			ResolveStackTop(gs)
			if auditSongHas(gs.Seats[0].Hand, a) || auditSongHas(gs.Seats[0].Hand, control) {
				t.Error("AUDIT_MISMATCH: invalid or unselected card returned")
			}
			if auditSongHas(gs.Seats[0].Hand, b) != (kind != "all_illegal") {
				t.Error("AUDIT_MISMATCH: remaining legal target not returned")
			}
			total := 8
			if kind == "all_illegal" {
				total = 0
			}
			auditSongResult(t, gs, kind != "all_illegal", total)
		})
	}
}
