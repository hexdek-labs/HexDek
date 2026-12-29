package tournament

import (
	"fmt"
	"os"
	"strings"
	"testing"

	ge "github.com/hexdek/hexdek/internal/gameengine"
)

// Manual tool: POD_TRACE="Card A|Card B" casts each and prints the event log.
func TestPodTrace(t *testing.T) {
	names := os.Getenv("POD_TRACE")
	if names == "" {
		t.Skip("manual tool")
	}
	for _, n := range strings.Split(names, "|") {
		gs := podStage(t)
		s := podScene{t, gs}
		k := len(gs.EventLog)
		fmt.Println("###", n)
		if sw, ok := strings.CutPrefix(n, "swing:"); ok {
			s.swing(s.put(0, sw))
		} else {
			s.cast(n)
		}
		for _, e := range gs.EventLog[k:] {
			d := fmt.Sprint(e.Details)
			if len(d) > 170 {
				d = d[:170]
			}
			fmt.Printf("   %s seat=%d src=%s amt=%d %s\n", e.Kind, e.Seat, e.Source, e.Amount, d)
		}
	}
	_ = ge.IsGoaded
}
