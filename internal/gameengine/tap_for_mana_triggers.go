package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tap_for_mana_triggers.go — triggered mana abilities that add mana when a
// permanent is tapped for mana (CR 605.1b: they resolve immediately, not on
// the stack):
//
//	Wild Growth      "Whenever enchanted land is tapped for mana, its
//	                  controller adds an additional {G}."
//	Crypt Ghast,
//	Nirkana Revenant "Whenever you tap a Swamp for mana, add an additional {B}."
//	Mirari's Wake    "Whenever you tap a land for mana, add one mana of any
//	                  type that land produced."
//	Vernal Bloom, Chaos Moon, Mana Flare, Zhur-Taa Ancient, Utopia Sprawl's
//	"any color" kin, Leyline of Abundance ("a creature") …
//
// Nothing fired these when a land was tapped to pay a cost, so the extra
// mana never came. The subject (which permanent, whose) and the mana are
// read from the trigger's text; anything else (a condition, "for each",
// damage, untap) is left to the trigger dispatcher as before.

var (
	reTapManaSubject = regexp.MustCompile(`^whenever (enchanted (?:land|forest|island|swamp|mountain|plains) is tapped|you tap an? ([a-z]+(?: [a-z]+)?)|an? ([a-z]+) is tapped|a player taps an? ([a-z]+(?: [a-z]+)?)) for mana, (.+)$`)
	reTapManaAddFixed = regexp.MustCompile(`^(?:its controller |that player )?(?:may )?adds? an additional ((?:\{[wubrgc]\})+)$`)
	reTapManaAddSame  = regexp.MustCompile(`^(?:its controller |that player )?adds? (?:an additional )?one mana of any type that (?:land|permanent) produced$`)
	reTapManaAddAny   = regexp.MustCompile(`^(?:its controller |that player )?adds? an additional one mana of any color$`)
)

type tapManaTrigger struct {
	enchanted bool   // "enchanted land is tapped"
	yours     bool   // "you tap a ..."
	kind      string // "land", "swamp", "creature", "basic land", ...
	toTapper  bool   // "its controller" / "that player" adds (else the trigger's controller)
	symbols   []string
	same      bool // one mana of the type the tapped permanent produced
	any       bool
}

func parseTapManaTrigger(raw string) (tapManaTrigger, bool) {
	s := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reTapManaSubject.FindStringSubmatch(s)
	if m == nil {
		return tapManaTrigger{}, false
	}
	t := tapManaTrigger{}
	switch {
	case strings.HasPrefix(m[1], "enchanted "):
		t.enchanted = true
		t.kind = strings.TrimSuffix(strings.TrimPrefix(m[1], "enchanted "), " is tapped")
	case m[2] != "":
		t.yours, t.kind = true, m[2]
	case m[3] != "":
		t.kind = m[3]
	default:
		t.kind = m[4]
	}
	eff := m[5]
	t.toTapper = strings.HasPrefix(eff, "its controller") || strings.HasPrefix(eff, "that player")
	if !t.yours && !t.enchanted && !t.toTapper {
		return tapManaTrigger{}, false
	}
	switch {
	case reTapManaAddFixed.MatchString(eff):
		for _, sym := range regexp.MustCompile(`\{([wubrgc])\}`).FindAllStringSubmatch(eff, -1) {
			t.symbols = append(t.symbols, strings.ToUpper(sym[1]))
		}
	case reTapManaAddSame.MatchString(eff):
		t.same = true
	case reTapManaAddAny.MatchString(eff):
		t.any = true
	default:
		return tapManaTrigger{}, false
	}
	return t, true
}

func (t tapManaTrigger) coversKind(gs *GameState, p *Permanent) bool {
	switch t.kind {
	case "land":
		return gs.HasTypeOf(p, "land")
	case "creature":
		return gs.IsCreatureOf(p)
	case "basic land":
		return gs.HasTypeOf(p, "land") && (gs.HasSupertypeOf(p, "basic") || cardHasType(p.Card, "basic"))
	case "nonbasic land":
		return gs.HasTypeOf(p, "land") && !gs.HasSupertypeOf(p, "basic") && !cardHasType(p.Card, "basic")
	case "forest", "island", "swamp", "mountain", "plains":
		return gs.HasSubtypeOf(p, t.kind) || cardHasType(p.Card, t.kind)
	}
	return false
}

// fireTapForManaTriggers adds the extra mana the battlefield's triggered
// mana abilities give for tapped having been tapped for mana; produced is
// the colour it made ("" when unknown).
func fireTapForManaTriggers(gs *GameState, tapped *Permanent, produced string) {
	if gs == nil || tapped == nil || tapped.Card == nil {
		return
	}
	fireSelfTappedForMana(gs, tapped)
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == nil || q.Card == nil || q.Card.AST == nil || q.PhasedOut || IsFaceDown(q) || gs.HasLostAllAbilities(q) {
				continue
			}
			for _, ab := range q.Card.AST.Abilities {
				tr, ok := ab.(*gameast.Triggered)
				if !ok || !EventEquals(tr.Trigger.Event, "tap_for_mana") && !EventEquals(tr.Trigger.Event, "any_player_tap_land") &&
					!strings.EqualFold(tr.Trigger.Event, "tapped_for_mana") {
					continue
				}
				// "Whenever you tap this land for mana, target opponent
				// creates ..." (Forbidden Orchard): not a mana ability, so
				// it goes on the stack. Read from the printed line when the
				// ability is a placeholder.
				if q == tapped && effectIsPlaceholder(tr.Effect) && selfTapTriggerLine(q.Card, tr) {
					PushTriggeredAbility(gs, q, tr.Effect)
					continue
				}
				t, ok := parseTapManaTrigger(tr.Raw)
				if !ok {
					continue
				}
				if t.enchanted && q.AttachedTo != tapped {
					continue
				}
				if t.yours && tapped.Controller != q.Controller {
					continue
				}
				if !t.coversKind(gs, tapped) {
					continue
				}
				recipient := q.Controller
				if t.toTapper {
					recipient = tapped.Controller
				}
				seat := gs.Seats[recipient]
				switch {
				case len(t.symbols) > 0:
					for _, sym := range t.symbols {
						AddMana(gs, seat, sym, 1, q.Card.DisplayName())
					}
				case t.same:
					c := produced
					if c == "" {
						c = "any"
					}
					AddMana(gs, seat, c, 1, q.Card.DisplayName())
				case t.any:
					AddMana(gs, seat, "any", 1, q.Card.DisplayName())
				}
				gs.LogEvent(Event{
					Kind:   "mana_trigger",
					Seat:   recipient,
					Source: q.Card.DisplayName(),
					Details: map[string]interface{}{
						"tapped": tapped.Card.DisplayName(),
						"rule":   "605.1b",
					},
				})
			}
		}
	}
}

// fireSelfTappedForMana: "Whenever you tap this land for mana, target
// opponent creates a 1/1 Spirit" (Forbidden Orchard), "Whenever you tap
// this creature for mana, it deals 1 damage to each opponent" (Zhur-Taa
// Druid). Not mana abilities (they target, or add no mana), so they go on
// the stack (CR 605.1b, 603.2).
func fireSelfTappedForMana(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || IsFaceDown(p) || gs.HasLostAllAbilities(p) {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Event == "self_tapped_for_mana" {
			PushTriggeredAbilityNode(gs, p, tr)
		}
	}
}

var reSelfTapForMana = regexp.MustCompile(`^whenever you tap (?:this (?:land|artifact|creature|permanent)|~) for mana, `)

// selfTapTriggerLine: the placeholder trigger's printed line is "Whenever
// you tap this land for mana, ...".
func selfTapTriggerLine(c *Card, tr *gameast.Triggered) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for i, ab := range c.AST.Abilities {
		if ab != tr {
			continue
		}
		line, ok := placeholderAbilityLine(c, i)
		return ok && reSelfTapForMana.MatchString(strings.ToLower(line))
	}
	return false
}
