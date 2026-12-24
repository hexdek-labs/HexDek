package gameengine

import (
	"regexp"
	"strconv"

	"github.com/hexdek/hexdek/internal/gameast"
)

// entryLifePaymentPlaceholder matches the exporter's per-card placeholder
// for the same clause: The Black Gate carries only
// Static{custom: "black_gate_etb_pay_3_life_or_tapped"}, whose raw text is
// "<per-card:...>", so the printed-text pattern below never saw it and the
// land entered untapped for free (tape r3 g201 #347, g204 #22, g206 #13).
var entryLifePaymentPlaceholder = regexp.MustCompile(`(?:^|_)pay_([0-9]+)_life_or_tapped$`)

// entryLifePaymentFromPlaceholder reads the cost from such a placeholder.
func entryLifePaymentFromPlaceholder(card *Card) int {
	if card == nil || card.AST == nil {
		return 0
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "custom" {
			continue
		}
		for _, a := range st.Modification.Args {
			s, ok := a.(string)
			if !ok {
				continue
			}
			if m := entryLifePaymentPlaceholder.FindStringSubmatch(s); m != nil {
				n, _ := strconv.Atoi(m[1])
				return n
			}
		}
	}
	return 0
}

var entryLifePaymentPattern = regexp.MustCompile("(?i)\\bas [^.\\n]+ enters( the battlefield)?, you may pay ([0-9]+) life\\.\\s*if you don['’]t, [^.\\n]+ enters( the battlefield)? tapped\\b")

// EntryLifePaymentCost identifies the optional payment on enters-tapped
// replacements. The printed-text path also supports cards outside the
// registered fixtures.
func EntryLifePaymentCost(card *Card) int {
	if card == nil || !cardHasType(card, "land") {
		return 0
	}
	if EntryLifePaymentHook != nil {
		if cost := EntryLifePaymentHook(card); cost > 0 {
			return cost
		}
	}
	if cost := entryLifePaymentFromPlaceholder(card); cost > 0 {
		return cost
	}
	if match := entryLifePaymentPattern.FindStringSubmatch(OracleTextLower(card)); len(match) == 4 {
		cost, _ := strconv.Atoi(match[2])
		return cost
	}
	return 0
}

// ApplyEntryLifePayment applies the self-replacement once per battlefield
// entry, before ETB triggers observe the permanent. A destination already
// forcing tapped entry stays tapped without spending life.
func ApplyEntryLifePayment(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Tapped || IsFaceDown(perm) ||
		perm.Flags["entry_life_choice_applied"] != 0 {
		return
	}
	cost := EntryLifePaymentCost(perm.Card)
	if cost == 0 || SeatHasLeftGame(gs, perm.Controller) {
		return
	}
	if perm.Flags == nil {
		perm.Flags = make(map[string]int)
	}
	perm.Flags["entry_life_choice_applied"] = 1
	player := gs.Seats[perm.Controller]
	canPay := gs.Flags["ended"] == 0 && player.Life >= cost && player.Flags["life_cant_change"] <= 0
	pay := false
	if canPay {
		pay = player.Life > 5
		if pilot, ok := player.Hat.(interface {
			ChooseEntryLifePayment(*GameState, int, *Permanent, int) bool
		}); ok {
			pay = pilot.ChooseEntryLifePayment(gs, perm.Controller, perm, cost)
		}
	}
	if pay {
		LoseLife(gs, perm.Controller, cost, perm.Card.DisplayName())
	} else {
		perm.Tapped = true
	}
	gs.LogEvent(Event{
		Kind: "entry_life_payment", Seat: perm.Controller, Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{"cost": cost, "paid": pay, "tapped": perm.Tapped},
	})
}
