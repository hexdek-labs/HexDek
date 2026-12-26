package gameengine

import (
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// #1253 remainder: about 20 "draw" emitters (cantrips, Uro, Niv-Mizzet,
// Arcane Denial, the residual "draw N" resolver, ...) set Seat to the
// drawer and left Target at Go's zero value, so the log said every one of
// those draws went to seat 0. The canonical draw event (draw_n.go) puts
// the drawer in Target.

func TestDrawEventTarget_ResidualDrawNamesTheDrawer(t *testing.T) {
	for _, raw := range []string{"draw two cards", "draw two cards and you lose 2 life"} {
		gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
		gs.EventPolicy = EventLogFull
		for s := 0; s < 4; s++ {
			gs.Seats[s].Life = 40
			gs.Seats[s].Library = []*Card{{Name: "A", Owner: s}, {Name: "B", Owner: s}, {Name: "C", Owner: s}}
		}
		src := &Permanent{Card: &Card{Name: "Drawer", Owner: 2, Types: []string{"creature"}}, Controller: 2, Owner: 2}
		gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, src)
		if !resolveLifeDrawResidual(gs, src, raw) {
			t.Fatalf("%q not resolved", raw)
		}
		found := false
		for _, ev := range gs.EventLog {
			if ev.Kind != "draw" {
				continue
			}
			found = true
			if ev.Target != 2 {
				t.Errorf("%q: seat 2's draw logged Target %d, want 2", raw, ev.Target)
			}
		}
		if !found {
			t.Errorf("%q: no draw event", raw)
		}
	}
}

// TestDrawEventTarget_EveryEmitterSetsTarget is a source guard: a draw
// event literal must say who drew. Without Target the zero value names
// seat 0.
func TestDrawEventTarget_EveryEmitterSetsTarget(t *testing.T) {
	kind := regexp.MustCompile(`Kind:\s*"draw"`)
	target := regexp.MustCompile(`\bTarget:`)
	for _, dir := range []string{".", "per_card"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			s := string(b)
			for i := strings.Index(s, "Event{"); i >= 0; {
				j, depth := i+len("Event{"), 1
				for depth > 0 && j < len(s) {
					switch s[j] {
					case '{':
						depth++
					case '}':
						depth--
					}
					j++
				}
				lit := s[i:j]
				if kind.MatchString(lit) && !target.MatchString(lit) {
					t.Errorf("%s:%d: draw event without Target", f, strings.Count(s[:i], "\n")+1)
				}
				next := strings.Index(s[j:], "Event{")
				if next < 0 {
					break
				}
				i = j + next
			}
		}
	}
}
