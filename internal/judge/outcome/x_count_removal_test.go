package outcome

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Destroy up to X target artifacts" (Red Sun's Twilight, Serra's Liturgy):
// the count is the X chosen at cast, which the scenario does not fix, so
// the outcome interpreter declines instead of expecting exactly one
// removal. The live re-export parsed Red Sun's Twilight for the first time
// and the judge flagged its correct resolution as an outcome finding.
func TestRemovalCount_NonNumericCountDeclines(t *testing.T) {
	spec := BoardSpec{Controller: 0, Opponent: 1, OppArtifacts: 3}
	x := gameast.Filter{Base: "artifact", Quantifier: "up_to_n", Targeted: true,
		Count: &gameast.NumberOrRef{IsStr: true, Str: "x"}}
	if _, _, ok := removalCount(spec, x); ok {
		t.Errorf("up to X target artifacts: the interpreter claimed an expected removal count")
	}
	two := gameast.Filter{Base: "artifact", Quantifier: "up_to_n", Targeted: true,
		Count: &gameast.NumberOrRef{IsInt: true, Int: 2}}
	if k, _, ok := removalCount(spec, two); !ok || k != 2 {
		t.Errorf("up to two target artifacts: got k=%d ok=%v, want 2 true", k, ok)
	}
}
