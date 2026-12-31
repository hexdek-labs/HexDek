package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// umbra_armor.go — Umbra armor (CR 702.89a; "totem armor" on older cards,
// 702.89b): "If enchanted permanent would be destroyed, instead remove all
// damage marked on it and destroy this Aura." Bear Umbra, Hyena Umbra,
// Spider Umbra, Snake Umbra, Mammoth Umbra, Felidar Umbra and the rest
// (~25 Auras) did nothing: the creature died to Wrath of God or lethal
// damage with the Umbra beside it.
//
// It is a replacement effect, not regeneration, so "can't be regenerated"
// (Wrath of God) doesn't stop it. Indestructible means there is no
// destruction to replace, so it is checked first.

// umbraArmorAura is an Aura with umbra armor attached to
// perm, or nil.
func umbraArmorAura(gs *GameState, perm *Permanent) *Permanent {
	if gs == nil || perm == nil {
		return nil
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == nil || q == perm || q.AttachedTo != perm || q.Card == nil || q.Card.AST == nil || q.PhasedOut {
				continue
			}
			if gs.HasLostAllAbilities(q) {
				continue
			}
			for _, ab := range q.Card.AST.Abilities {
				if k, ok := ab.(*gameast.Keyword); ok {
					switch strings.ToLower(strings.TrimSpace(k.Name)) {
					case "umbra armor", "totem armor":
						return q
					}
				}
			}
		}
	}
	return nil
}

// tryUmbraArmor applies umbra armor to a destruction of perm: the marked
// damage is removed and the Aura is destroyed instead. Reports whether it
// replaced the destruction.
func tryUmbraArmor(gs *GameState, perm *Permanent) bool {
	aura := umbraArmorAura(gs, perm)
	if aura == nil {
		return false
	}
	perm.MarkedDamage = 0
	if perm.Flags != nil {
		delete(perm.Flags, "deathtouch_damaged")
	}
	gs.LogEvent(Event{
		Kind:   "umbra_armor",
		Seat:   perm.Controller,
		Source: aura.Card.DisplayName(),
		Details: map[string]interface{}{
			"saved": perm.Card.DisplayName(),
			"rule":  "702.89a",
		},
	})
	destroyPermanentImpl(gs, aura, nil, true)
	gs.InvalidateCharacteristicsCache()
	return true
}
