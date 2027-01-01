package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// counter_unless_trigger.go — a charm's counter mode "unless its controller
// pays {N}", and a cast trigger's "counter it unless that
// player pays {N}" (Nether Void, Chancellor of the Annex, In the Eye of
// Chaos: "{X}, where X is its mana value"). The counter_spell_ability arm
// countered the spell outright; the caster now decides through the shared
// unless-pay decision (unless_pay_offer.go).

var reModeCounterUnless = regexp.MustCompile(`unless its controller pays \{(\d+)\}`)

// modalCounterPaid: a charm's "counter target spell unless its controller
// pays {N}" mode (Izzet Charm, Supreme Will, Soul Read, Decisive Denial)
// asks the targeted spell's controller. True when they paid (the spell is
// then not countered).
func modalCounterPaid(gs *GameState, src *Permanent, mode string, target *StackItem) bool {
	m := reModeCounterUnless.FindStringSubmatch(strings.ToLower(mode))
	if m == nil || target == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return false
	}
	paid := OfferUnlessPayment(gs, target.Controller, UnlessPayOffer{
		Source: sourceName(src), SourceSeat: controllerSeat(src), Amount: n, Stake: StakeCounterSpell, Spell: target,
	})
	if paid {
		gs.LogEvent(Event{Kind: "counter_spell_paid", Seat: target.Controller, Source: sourceName(src),
			Details: map[string]interface{}{"paid_amount": n, "target_card": stackItemName(target), "via": "modal"}})
	}
	return paid
}

var reCounterItUnless = regexp.MustCompile(`^counter (?:it|that spell) unless (?:that player|its controller) pays \{(\d+|x)\}(,? where x is its mana value)?$`)

// counterAbilityUnlessAmount reads the unless cost off the arm's text.
// ok is false when the text carries no cost this reader knows.
func counterAbilityUnlessAmount(raw string, spell *StackItem) (int, bool) {
	m := reCounterItUnless.FindStringSubmatch(strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". "))
	if m == nil {
		return 0, false
	}
	if m[1] == "x" {
		if m[2] == "" || spell == nil {
			return 0, false
		}
		return stackItemManaValue(spell), true
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

// offerCounterAbilityUnless asks the spell's controller to pay; true when
// paid (the spell is then not countered).
func offerCounterAbilityUnless(gs *GameState, src *Permanent, raw string, spell *StackItem) (paid, handled bool) {
	n, ok := counterAbilityUnlessAmount(raw, spell)
	if !ok {
		return false, false
	}
	paid = OfferUnlessPayment(gs, spell.Controller, UnlessPayOffer{
		Source: sourceName(src), SourceSeat: controllerSeat(src), Amount: n, Stake: StakeCounterSpell, Spell: spell,
	})
	if paid {
		gs.LogEvent(Event{
			Kind:   "counter_spell_paid",
			Seat:   spell.Controller,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"paid_amount": n,
				"target_card": stackItemName(spell),
			},
		})
	}
	return paid, true
}
