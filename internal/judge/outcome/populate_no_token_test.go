package outcome

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// populateNode is the exporter's rendering of "populate" (Growing Ranks,
// Nesting Dovehawk, Vitu-Ghazi Guildmage ...).
func populateNode() *gameast.CreateToken {
	return &gameast.CreateToken{Count: intRef(1), Types: []string{"copy_token"}}
}

// The scaffold board stocks no creature token, so populate creates
// nothing (CR 701.36b). Since #1532 the engine agrees; the interpreter
// used to expect a +1 battlefield token and flagged every populate card.
func TestOutcome_PopulateWithNoCreatureTokenExpectsNothing(t *testing.T) {
	set, ok := ExpectSet(DefaultSpec(), populateNode())
	if !ok {
		t.Fatalf("populate should stay in scope")
	}
	if len(set) != 1 || !set[0].IsZero() {
		t.Fatalf("expected one empty delta for populate with no creature token, got %v", set)
	}
	if f, ran := RunEffect("unit:populate", "populate", populateNode()); !ran || f != nil {
		t.Fatalf("populate with no creature token: ran=%v finding=%+v", ran, f)
	}
}

// The populate carve-out must not weaken ordinary token creation: a
// creature token with a body still expects +1 on the controller's side.
func TestOutcome_PlainCreatureTokenStillExpected(t *testing.T) {
	eff := &gameast.CreateToken{Count: intRef(1), PT: &[2]int{1, 1}, Types: []string{"creature", "spirit"}}
	set, ok := ExpectSet(DefaultSpec(), eff)
	if !ok || len(set) != 1 || set[0].BattlefieldBySeat[0] != 1 {
		t.Fatalf("plain creature token expectation changed: ok=%v set=%v", ok, set)
	}
	// A copy_token node that carries a P/T is not the populate shape.
	odd := &gameast.CreateToken{Count: intRef(1), PT: &[2]int{2, 2}, Types: []string{"copy_token"}}
	if set, ok := ExpectSet(DefaultSpec(), odd); !ok || set[0].IsZero() {
		t.Fatalf("P/T-bearing copy_token must not take the populate path: ok=%v set=%v", ok, set)
	}
}
