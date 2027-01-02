package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// A payoff for other creatures dying was sacrificed first, so the
// creatures after it drained nothing (MAS decision board
// sacrifice-1-finish: Viscera Seer sacrificed Zulaport Cutthroat before
// three Elvish Mystics). Sibling off the benchmark: Cruel Celebrant. Four
// seats.
func TestSacrificeKeepsDeathPayoff(t *testing.T) {
	for _, pay := range []struct{ name, raw string }{
		{"Zulaport Cutthroat", "whenever this creature or another creature you control dies, each opponent loses 1 life and you gain 1 life"},
		{"Cruel Celebrant", "whenever cruel celebrant or another creature or planeswalker you control dies, each opponent loses 1 life and you gain 1 life"},
	} {
		gs := newTestGame(t, 4)
		mk := func(name, raw string) *gameengine.Permanent {
			c := &gameengine.Card{Name: name, Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1}
			if raw != "" {
				c.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Triggered{Raw: raw}}}
			}
			p := &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
			return p
		}
		payoff := mk(pay.name, pay.raw)
		elf := mk("Elvish Mystic", "")
		h := NewYggdrasilHatWithNoise(nil, 50, 0)
		if got := h.ChooseSacrifice(gs, 0, nil, "cost", []*gameengine.Permanent{payoff, elf}); got != elf {
			t.Fatalf("%s drains for each creature that dies; sacrifice the Elvish Mystic, got %s", pay.name, got.Card.Name)
		}
	}
}
