package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6: a changeling creature is every creature type (rule 702.73a), but
// Changeling Outcast got none of the Nazgul's "+1/+1 counter on each Wraith
// you control" (g501) and a changeling Shapeshifter token didn't count
// toward Riders of the Mark's affinity for Humans (g502).
func TestChangeling_CountsAsEveryCreatureType(t *testing.T) {
	gs := NewGameState(2, nil, nil)
	gs.Turn, gs.Active = 3, 0
	src := addBattlefield(gs, 0, "Nazgul", 1, 2, "creature", "wraith", "knight")
	outcast := addBattlefield(gs, 0, "Changeling Outcast", 1, 1, "creature", "shapeshifter")
	outcast.Card.AST = &gameast.CardAST{Name: "Changeling Outcast", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "changeling", Raw: "changeling"}}}
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	ResolveEffect(gs, src, &gameast.CounterMod{Op: "put", Count: *gameast.NumInt(1), CounterKind: "+1/+1",
		Target: gameast.Filter{Base: "creature", Quantifier: "each", YouControl: true, CreatureTypes: []string{"wraith"}}})
	if outcast.Counters["+1/+1"] != 1 {
		t.Fatalf("Changeling Outcast got %d counters for 'each Wraith you control', want 1", outcast.Counters["+1/+1"])
	}
	if bear.Counters["+1/+1"] != 0 {
		t.Fatal("a Bear got a Wraith counter")
	}

	// A granted changeling (token keyword flag) counts for affinity for Humans.
	tok := CreateCreatureToken(gs, 0, "Shapeshifter Token", []string{"creature", "shapeshifter"}, 2, 2)
	SetKeywordFlags(gs, tok, "changeling")
	addBattlefield(gs, 0, "Alesha", 3, 2, "creature", "human")
	if got := CountPermanentsByType(gs, 0, "human"); got != 3 {
		t.Fatalf("affinity for Humans counts %d, want 3 (Alesha, the changeling token, Changeling Outcast)", got)
	}
}
