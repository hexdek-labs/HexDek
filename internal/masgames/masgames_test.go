package masgames

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestDeckText(t *testing.T) {
	d := Deck{ID: "x", Commanders: []string{"Atogatog"}, Cards: [][]interface{}{{"Forest", float64(30)}, {"Grizzly Bears", float64(1)}}}
	got := DeckText(d)
	for _, want := range []string{"30 Forest\n", "1 Grizzly Bears\n", "COMMANDER: Atogatog\n"} {
		if !strings.Contains(got, want) {
			t.Fatalf("deck text lacks %q:\n%s", want, got)
		}
	}
}

func creature(gs *gameengine.GameState, seat int, name string, p, tg int) *gameengine.Permanent {
	perm := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: p, BaseToughness: tg},
		Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
	return perm
}

// A combat in which one creature attacks and is blocked is written as one
// attack line (attacker, could_attack, state) and one block line for the
// defender (the block, could_block); the game, turn and end lines frame it.
func TestRecorderCombatLines(t *testing.T) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	gs.Active, gs.Turn = 0, 5
	creature(gs, 0, "Craw Wurm", 6, 4)
	for s := 1; s < 4; s++ {
		creature(gs, s, "Wall of Stone", 0, 8)
	}
	rec := NewRecorder()
	rec.Start(gs, "t", 1, Options{Setting: "default"}, [][]string{{"A"}, {"B"}, {"C"}, {"D"}})
	gs.EventTap = rec.OnEvent
	rec.TurnStart(gs, 5, false)
	gameengine.CombatPhase(gs)
	rec.Finish(gs, Result{End: "finished", Winner: -1})
	var buf bytes.Buffer
	if err := rec.Write(&buf); err != nil {
		t.Fatal(err)
	}
	kinds := map[string][]map[string]interface{}{}
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatal(err)
		}
		kinds[m["e"].(string)] = append(kinds[m["e"].(string)], m)
	}
	for _, k := range []string{"game", "turn", "attack", "end"} {
		if len(kinds[k]) != 1 {
			t.Fatalf("want one %s line, got %d (%v)", k, len(kinds[k]), buf.String())
		}
	}
	at := kinds["attack"][0]
	if len(at["could_attack"].([]interface{})) != 1 || at["state"] == nil {
		t.Fatalf("attack line: could_attack and state: %v", at)
	}
	atks := at["attackers"].([]interface{})
	if len(atks) == 1 {
		if len(kinds["block"]) == 0 {
			t.Fatal("a block line for the defender")
		}
		cb := kinds["block"][0]["could_block"].([]interface{})
		if len(cb) != 1 {
			t.Fatalf("Wall of Stone could block: %v", kinds["block"][0])
		}
	}
}

// A token that dies emits no zone_change (it ceases to exist), so the
// recorder wrote no leave for it: the scorer then saw a Spirit token block
// and kill Ragavan and survive, and counted Ragavan as lost for nothing
// (bad_attack). Four seats.
func TestRecorderTokenDeathLeaves(t *testing.T) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	gs.Active, gs.Turn = 0, 6
	tok := creature(gs, 2, "Spirit Token", 1, 1)
	tok.Card.Types = append(tok.Card.Types, "token")
	creature(gs, 0, "Ragavan, Nimble Pilferer", 2, 1)
	rec := NewRecorder()
	rec.Start(gs, "t", 1, Options{Setting: "default"}, [][]string{{"A"}, {"B"}, {"C"}, {"D"}})
	gs.EventTap = rec.OnEvent
	rec.TurnStart(gs, 6, false)
	id := rec.id(tok)
	tok.MarkedDamage = 2
	gameengine.StateBasedActions(gs)
	rec.Finish(gs, Result{End: "finished", Winner: -1})
	var buf bytes.Buffer
	if err := rec.Write(&buf); err != nil {
		t.Fatal(err)
	}
	leaves := 0
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatal(err)
		}
		if m["e"] == "leave" && m["name"] == "Spirit Token" {
			leaves++
			if m["id"] != float64(id) || m["token"] != true || m["why"] != "damage" || m["to"] != "graveyard" {
				t.Fatalf("token leave line: %v", m)
			}
		}
	}
	if leaves != 1 {
		t.Fatalf("one leave line for the dead token, got %d", leaves)
	}
}
