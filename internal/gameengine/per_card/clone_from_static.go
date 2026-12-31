package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// clone_from_static.go — "You may have this creature enter as a copy of
// <scope>" (CR 707.5, 614.1c) for every card that prints it, not just the
// four with a named handler (Clone, Phyrexian Metamorph, Copy Enchantment,
// Phantasmal Image).
//
// The exporter writes the sentence as Static{etb_may_copy, [scope]}, which
// the engine only logged, so Mirror Image, Vizier of Many Faces, Mocking
// Doppelganger, Vesuva, Sculpting Steel and ~25 more entered as their own
// 0/0 or blank selves. When a card has no named ETB handler, fireETB now
// runs the shared clone replacement (cloneVariantETB) with the scope
// parsed into a copy-source predicate ("enter tapped as a copy", Vesuva,
// also taps it). An "except" rider the shared reader knows (Spark Double)
// is applied; one it doesn't, or a scope outside the table below, leaves
// the card alone rather than copied without its rider.

type cloneScope struct {
	types []string // any one of these card types
	who   string   // "any", "you", "opp"
}

var cloneScopes = map[string]cloneScope{
	"any creature on the battlefield":                {[]string{"creature"}, "any"},
	"a creature you control":                         {[]string{"creature"}, "you"},
	"a creature an opponent controls":                {[]string{"creature"}, "opp"},
	"any artifact or creature on the battlefield":    {[]string{"artifact", "creature"}, "any"},
	"an artifact or creature you control":            {[]string{"artifact", "creature"}, "you"},
	"any artifact on the battlefield":                {[]string{"artifact"}, "any"},
	"any land on the battlefield":                    {[]string{"land"}, "any"},
	"any enchantment on the battlefield":             {[]string{"enchantment"}, "any"},
	"an enchantment you control":                     {[]string{"enchantment"}, "you"},
	"any artifact or enchantment on the battlefield": {[]string{"artifact", "enchantment"}, "any"},
	"a creature or planeswalker you control":         {[]string{"creature", "planeswalker"}, "you"},
	"any nonland permanent on the battlefield":       {[]string{"nonland"}, "any"},
}

// cloneFromStatic returns the copy-source predicate for perm's printed
// "enter as a copy of <scope>" and the rider to apply after the copy, or
// a nil predicate.
func cloneFromStatic(gs *gameengine.GameState, perm *gameengine.Permanent) (clonePredicate, cloneRider) {
	if gs == nil || perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return nil, nil
	}
	for _, ab := range perm.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "etb_may_copy" || len(st.Modification.Args) == 0 {
			continue
		}
		lraw := strings.ToLower(st.Raw)
		// An "except" rider is applied when every clause of it is one the
		// shared reader knows (Spark Double: the extra counter and "isn't
		// legendary"; gameengine/copy_except.go); otherwise the card is
		// left alone rather than copied without its rider.
		except, known := gameengine.ParseCopyExcept(st.Raw)
		if !known {
			return nil, nil
		}
		raw, _ := st.Modification.Args[0].(string)
		sc, ok := cloneScopes[strings.ToLower(strings.TrimSpace(raw))]
		if !ok {
			return nil, nil
		}
		tapped := strings.Contains(lraw, "enter tapped as a copy")
		var rider cloneRider
		if tapped || !except.IsZero() {
			rider = func(p *gameengine.Permanent) {
				if tapped {
					p.Tapped = true
				}
				if p.OriginalCard != nil {
					except.Apply(gs, p) // only when it did become a copy
				}
			}
		}
		controller := perm.Controller
		return func(p *gameengine.Permanent) bool {
			switch sc.who {
			case "you":
				if p.Controller != controller {
					return false
				}
			case "opp":
				if p.Controller == controller {
					return false
				}
			}
			for _, t := range sc.types {
				if t == "nonland" {
					if !gs.HasTypeOf(p, "land") {
						return true
					}
					continue
				}
				if gs.HasTypeOf(p, t) {
					return true
				}
			}
			return false
		}, rider
	}
	return nil, nil
}
