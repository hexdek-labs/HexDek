package judge

import "testing"

// dec2026_unban_test.go — Commander Banned & Restricted, 2026-12-14.
//
// Griselbrand and Sylvan Primordial were unbanned effective that date and
// simultaneously added to the Game Changers list. Both are still present in
// commanderBannedList (stamped "as of April 2026"), so these pin that the
// override layer — the single correction seam every banned-determination
// site consults — reports them legal.
//
// The hardcoded list is deliberately NOT edited: the comment on
// unbannedOverrides states it is the one source read by judge deck
// legality, the moxfield import validator and the commander-check CLI, so
// correcting a stale ban here reads legal everywhere at once. Editing the
// hardcoded list instead would fix one of those three.

func TestDec2026_UnbannedInCommander(t *testing.T) {
	for _, name := range []string{
		"Griselbrand",
		"Sylvan Primordial",
		// Case and whitespace must fold, because callers pass raw
		// deck-list text.
		"griselbrand",
		"  Sylvan Primordial  ",
	} {
		if IsCommanderBanned(name) {
			t.Errorf("%q reads BANNED; unbanned 2026-12-14", name)
		}
	}
}

// The override must not leak: cards still on the banned list stay banned.
// Without this, an over-broad override would read as a pass above.
func TestDec2026_StillBannedAreUntouched(t *testing.T) {
	for _, name := range []string{
		"Black Lotus",
		"Time Walk",
		"Dockside Extortionist",
		"Nadu, Winged Wisdom",
		// Explicitly discussed in the same announcement and NOT
		// unbanned — the panel said it would "cool off on talking about
		// this card for now".
		"Iona, Shield of Emeria",
		// Also discussed, no change: "could imagine it coming off"
		// later, "no huge rush".
		"Sundering Titan",
		// Discussed, no change, and not revisited until 2027-10-04.
		"Jeweled Lotus",
	} {
		if !IsCommanderBanned(name) {
			t.Errorf("%q reads LEGAL but is still on the Commander banned list", name)
		}
	}
}
