package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
	"testing"
)

func coramAuditGame(t *testing.T, seats int) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, seats)
	gs.EventPolicy = gameengine.EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	return gs
}

func TestAuditRemaining_CoramGroupedAttack(t *testing.T) {
	gs := coramAuditGame(t, 4)
	coram := addPerm(gs, 0, "Coram, the Undertaker", "creature")
	coram.Card.BaseToughness = 5
	// Lands avoid conflating the attack-mill check with spell-selection logic.
	for i, s := range gs.Seats {
		s.Library = []*gameengine.Card{addCard(gs, i, "Land A", "land"), addCard(gs, i, "Land B", "land")}
	}
	gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{"attacker_perm": coram})
	for i, s := range gs.Seats {
		if got := len(s.Library); got != 1 {
			t.Errorf("seat %d library=%d, want 1", i, got)
		}
		if got := s.Turn.Milled; got != 1 {
			t.Errorf("seat %d turn mill count=%d, want 1", i, got)
		}
	}
	if got := hasEvent(gs, "mill_batch"); got != 1 {
		t.Errorf("mill_batch events=%d, want 1", got)
	}
}

func TestAuditRemaining_CoramGroupedAttackReplacement(t *testing.T) {
	gs := coramAuditGame(t, 4)
	coram := addPerm(gs, 0, "Coram, the Undertaker", "creature")
	coram.Card.BasePower, coram.Card.BaseToughness = 3, 5
	addPerm(gs, 0, "The Water Crystal", "artifact")
	for i, s := range gs.Seats {
		for j := 0; j < 8; j++ {
			s.Library = append(s.Library, addCard(gs, i, "Land", "land"))
		}
	}
	gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{"attacker_perm": coram})
	for i, s := range gs.Seats {
		want := 5
		if i == 0 {
			want = 1
		}
		if s.Turn.Milled != want || len(s.Graveyard) != want {
			t.Errorf("seat %d milled %d, graveyard %d, want %d", i, s.Turn.Milled, len(s.Graveyard), want)
		}
	}
	if n := hasEvent(gs, "mill_batch"); n != 1 {
		t.Errorf("batches=%d, want 1", n)
	}
}
