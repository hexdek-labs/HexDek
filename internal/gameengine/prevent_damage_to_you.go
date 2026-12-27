package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// prevent_damage_to_you.go — "If a <source> would deal damage to you,
// prevent N of that damage." (Orbs of Warding, the Spheres, Urza's Armor,
// Guardian Seraph, Protection of the Hekma, Heart-Shaped Herb ...)
//
// The sentence exports as if_intervening_tail{"<source> would deal damage
// to you", "prevent N of that damage"}, which nothing read: tape r15 g1405
// #1540, #1722, #1724 — S3 controlled Orbs of Warding and took full damage
// from Fearless Pup and Wolfbitten Captive, and lost the monarchy to
// damage that should have been prevented to 0.
//
// It is registered as a damage replacement (CR 615) that reduces damage
// to the controller from a matching source by N while the permanent is on
// the battlefield (and not phased out).

var (
	rePreventToYouSubject = regexp.MustCompile(`^an? (.+?) would deal damage to you$`)
	rePreventToYouAmount  = regexp.MustCompile(`^prevent (\d+) of that damage$`)
)

var preventToYouColors = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

// preventToYouSourceMatch returns the source predicate for subject, or
// ok=false for a subject this does not read.
func preventToYouSourceMatch(subject string) (func(gs *GameState, owner *Permanent, src *Permanent) bool, bool) {
	isCard := func(src *Permanent) bool { return src != nil && src.Card != nil }
	switch subject {
	case "source":
		return func(*GameState, *Permanent, *Permanent) bool { return true }, true
	case "source an opponent controls":
		return func(_ *GameState, owner, src *Permanent) bool { return isCard(src) && src.Controller != owner.Controller }, true
	case "creature":
		return func(_ *GameState, _ *Permanent, src *Permanent) bool {
			return isCard(src) && cardHasType(src.Card, "creature")
		}, true
	case "artifact":
		return func(_ *GameState, _ *Permanent, src *Permanent) bool {
			return isCard(src) && cardHasType(src.Card, "artifact")
		}, true
	}
	if color, ok := strings.CutSuffix(subject, " source"); ok {
		if letter, known := preventToYouColors[color]; known {
			return func(_ *GameState, _ *Permanent, src *Permanent) bool {
				if !isCard(src) {
					return false
				}
				for _, c := range src.Card.Colors {
					if strings.EqualFold(c, letter) {
						return true
					}
				}
				return false
			}, true
		}
	}
	return nil, false
}

func registerPreventDamageToYou(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" || st.Condition != nil {
			continue
		}
		subj := strings.ToLower(strings.TrimSpace(modArgString(st.Modification.Args, 0)))
		tail := strings.ToLower(strings.TrimSpace(modArgString(st.Modification.Args, 1)))
		sm := rePreventToYouSubject.FindStringSubmatch(subj)
		am := rePreventToYouAmount.FindStringSubmatch(tail)
		if sm == nil || am == nil {
			continue
		}
		match, ok := preventToYouSourceMatch(sm[1])
		if !ok {
			continue
		}
		n, err := strconv.Atoi(am[1])
		if err != nil || n <= 0 {
			continue
		}
		id := "prevent_damage_to_you_" + itoaLayers(i)
		dup := false
		for _, rep := range gs.DamageReplacements {
			if rep != nil && rep.SourcePerm == p && rep.HandlerID == id {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		owner := p
		gs.RegisterDamageReplacement(&DamageReplacement{
			SourcePerm: p,
			HandlerID:  id,
			Fn: func(gs *GameState, ctx *DamageContext) {
				if ctx == nil || ctx.TargetPerm != nil || ctx.TargetSeat != owner.Controller || ctx.Amount <= 0 {
					return
				}
				if ctx.Kind != DamageCombatPlayer && ctx.Kind != DamageNonCombatPlayer {
					return
				}
				if owner.PhasedOut || !permOnBattlefield(gs, owner) || !match(gs, owner, ctx.Source) {
					return
				}
				prevented := n
				if prevented > ctx.Amount {
					prevented = ctx.Amount
				}
				ctx.Amount -= prevented
				gs.LogEvent(Event{
					Kind:   "damage_prevented",
					Seat:   owner.Controller,
					Source: owner.Card.DisplayName(),
					Amount: prevented,
					Details: map[string]interface{}{
						"rule": "615.1",
					},
				})
			},
		})
	}
}
