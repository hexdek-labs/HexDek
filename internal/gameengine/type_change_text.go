package gameengine

import "strings"

// type_change_text.go — the exporter's type_change node holds a whole
// clause, not a type: 38 nodes on the live 2026-12-29 export, e.g. Warden
// of the First Tree's "this creature becomes a Human Warrior with base
// power and toughness 3/3", Goldspan Dragon's "or becomes the target of a
// spell, create a Treasure token" (the rest of a compound trigger), Beorn's
// "it becomes a Bear in addition to its other types". The resolver used to
// append the whole clause to the source's Types as one junk type and do
// nothing else.
//
// The clause is resolved as text by the shared residual resolver. A
// leading "or <second trigger event>, " is the tail of a compound trigger
// whose first event has already fired; the effect after it is what
// resolves.
func resolveTypeChangeText(gs *GameState, src *Permanent, text string) bool {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(strings.ToLower(t), "or ") {
		if i := strings.Index(t, ", "); i > 0 {
			t = strings.TrimSpace(t[i+2:])
		}
	}
	if t == "" {
		return false
	}
	return resolveResidualByText(gs, src, t)
}
