package progression

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Growing Ranks: "At the beginning of your upkeep, populate." With no
// creature token on the scaffold board populate does nothing (CR
// 701.36b), so the trigger's fire is unobservable and must not be
// reported as a missed fire.
func TestProgression_PopulateUpkeepNoFalseFire(t *testing.T) {
	tr := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "phase", Phase: "upkeep", Controller: "you"},
		Effect:  &gameast.CreateToken{Count: gameast.NumberOrRef{IsInt: true, Int: 1}, Types: []string{"copy_token"}},
		Raw:     "at the beginning of your upkeep, populate",
	}
	findings, _ := CheckAny("Growing Ranks", tr)
	for _, f := range findings {
		t.Errorf("unexpected finding %s/%s: expected %s actual %s", f.Event, f.Check, f.Expected, f.Actual)
	}
}
