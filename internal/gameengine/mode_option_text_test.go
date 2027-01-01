package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// A Choice mode the exporter kept only as text (UnknownEffect) did
// nothing when chosen; the modal text path ran the same text through its
// executor. It now does the same inside a Choice. Four seats, the
// controller is seat 3.
func TestModeOption_UnknownTextModeRunsThroughTextExecutor(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Seats[3].Hat = &modePickerHat{pick: 1}
	src := &Permanent{Card: &Card{Name: "Charm", Owner: 3, Types: []string{"instant"}}, Controller: 3, Owner: 3, Flags: map[string]int{}}
	before := gs.Seats[3].Life
	resolveChoice(gs, src, &gameast.Choice{
		Options: []gameast.Effect{
			&gameast.UnknownEffect{RawText: "you draw a card"},
			&gameast.UnknownEffect{RawText: "you gain 3 life"},
		},
		Pick: *gameast.NumInt(1),
	})
	if got := gs.Seats[3].Life - before; got != 3 {
		t.Errorf("chosen text mode 'you gain 3 life' gained %d, want 3", got)
	}
}

// A mode the exporter labelled but kept as text (destroy_effect "destroy
// target artifact") resolved through its ModKind case as a Destroy with no
// target; it now runs through the text executor like the modal text path.
func TestModeOption_LabelledTextModeRunsThroughTextExecutor(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Seats[0].Hat = &modePickerHat{pick: 0}
	relic := addBattlefield(gs, 2, "Relic", 0, 0, "artifact")
	ogre := addBattlefield(gs, 2, "Ogre", 5, 5, "creature")
	mine := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	src := &Permanent{Card: &Card{Name: "Charm", Owner: 0, Types: []string{"instant"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	resolveChoice(gs, src, &gameast.Choice{
		Options: []gameast.Effect{
			&gameast.ModificationEffect{ModKind: "destroy_effect", Args: []interface{}{"destroy target artifact"}},
			&gameast.UnknownEffect{RawText: "you gain 3 life"},
		},
		Pick: *gameast.NumInt(1),
	})
	alive := func(p *Permanent) bool {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q == p {
					return true
				}
			}
		}
		return false
	}
	if alive(relic) || !alive(ogre) || !alive(mine) {
		t.Errorf("'destroy target artifact': relic alive=%v, ogre alive=%v, own bear alive=%v; want only the artifact destroyed", alive(relic), alive(ogre), alive(mine))
	}
}
