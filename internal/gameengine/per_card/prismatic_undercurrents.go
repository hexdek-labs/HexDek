package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Prismatic Undercurrents — {3}{G} Enchantment.
//
//	Vivid — When this enchantment enters, search your library for up to X
//	basic land cards, where X is the number of colors among permanents you
//	control. Reveal those cards, put them into your hand, then shuffle.
//	You may play an additional land on each of your turns.
//
// The Vivid trigger exports as a parsed_tail static (the "where X is"
// tail defeats the trigger grammar), so it never triggered: library and
// hand unchanged (tape r7 g601 #557-561). The extra land drop is its own
// static and is left to the AST.
//
// Policy: take as many basics as allowed, a different basic land type
// each where possible.
func init() {
	registerPrismaticUndercurrents(Global())
	AddResetHook(registerPrismaticUndercurrents)
}

func registerPrismaticUndercurrents(r *Registry) {
	r.OnETB("Prismatic Undercurrents", prismaticUndercurrentsETB)
	r.OwnsETBTrigger("Prismatic Undercurrents")
}

func prismaticUndercurrentsColors(gs *gameengine.GameState, seat int) int {
	seen := map[string]bool{}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut {
			continue
		}
		for _, c := range p.Card.Colors {
			if c = strings.ToUpper(strings.TrimSpace(c)); c != "" {
				seen[c] = true
			}
		}
	}
	return len(seen)
}

func prismaticUndercurrentsETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "prismatic_undercurrents_vivid"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	x := prismaticUndercurrentsColors(gs, seat)
	s := gs.Seats[seat]
	var picks []*gameengine.Card
	taken := map[*gameengine.Card]bool{}
	names := map[string]bool{}
	// Two passes: distinct basic names first, then any basic.
	for pass := 0; pass < 2 && len(picks) < x; pass++ {
		for _, c := range s.Library {
			if len(picks) >= x {
				break
			}
			if c == nil || taken[c] || !cardHasType(c, "basic") || !cardHasType(c, "land") {
				continue
			}
			if pass == 0 && names[c.DisplayName()] {
				continue
			}
			picks = append(picks, c)
			taken[c] = true
			names[c.DisplayName()] = true
		}
	}
	var got []string
	for _, c := range picks {
		gameengine.MoveCard(gs, c, seat, "library", "hand", slug)
		got = append(got, c.DisplayName())
	}
	shuffleLibraryPerCard(gs, seat)
	emit(gs, slug, "Prismatic Undercurrents", map[string]interface{}{
		"seat":    seat,
		"x":       x,
		"to_hand": got,
	})
}
