package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// chosen_card_type.go — "As this creature enters, choose a card type. You
// and creatures you control have protection from the chosen card type."
// (Serra's Emissary, #1429).
//
// The choice exported as choose["type","card"], which had no case (a
// parser gap), and the protection static as a parsed_tail that nothing
// registered, so the Emissary was a plain 4/4 flier. The choice is now
// stored on the permanent and the static grants each creature its
// controller controls "protection from <type>s" in layer 6, read live.
// Player protection ("You ... have protection") is not modelled by the
// engine and is left out.

// cardTypePlural is the printed protection quality for a card type.
var cardTypePlural = map[string]string{
	"artifact": "artifacts", "creature": "creatures", "enchantment": "enchantments",
	"instant": "instants", "land": "lands", "planeswalker": "planeswalkers",
	"sorcery": "sorceries",
}

// chooseCardTypeForSeat picks the card type the seat's opponents lean on
// most: the type counted most often among their permanents and graveyard
// cards (instants and sorceries show up in graveyards). Ties and an empty
// board favour creature.
func chooseCardTypeForSeat(gs *GameState, seat int) string {
	counts := map[string]int{}
	tally := func(types []string) {
		for _, t := range types {
			t = strings.ToLower(t)
			if _, ok := cardTypePlural[t]; ok {
				counts[t]++
			}
		}
	}
	if gs != nil {
		for _, opp := range gs.LivingOpponents(seat) {
			s := gs.Seats[opp]
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p != nil && p.Card != nil {
					tally(p.Card.Types)
				}
			}
			for _, c := range s.Graveyard {
				if c != nil {
					tally(c.Types)
				}
			}
		}
	}
	best, bestN := "creature", counts["creature"]
	for _, t := range []string{"instant", "sorcery", "artifact", "enchantment", "planeswalker", "land"} {
		if counts[t] > bestN {
			best, bestN = t, counts[t]
		}
	}
	return best
}

func resolveChooseCardType(gs *GameState, src *Permanent) {
	if src == nil || src.Card == nil || src.ChosenCardType != "" {
		return
	}
	src.ChosenCardType = chooseCardTypeForSeat(gs, controllerSeat(src))
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "choose_card_type",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"card_type": src.ChosenCardType,
		},
	})
}

// registerChosenCardTypeProtection registers the "creatures you control
// have protection from the chosen card type" static for p.
func registerChosenCardTypeProtection(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	found := false
	for _, ab := range p.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok &&
			strings.Contains(strings.ToLower(st.Raw), "creatures you control have protection from the chosen card type") {
			found = true
			break
		}
	}
	if !found {
		return
	}
	source := p
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer:          LayerAbility,
		Timestamp:      gs.NextTimestamp(),
		SourcePerm:     source,
		SourceCardName: source.Card.DisplayName(),
		ControllerSeat: source.Controller,
		HandlerID:      "chosen_card_type_protection:" + itoaLayers(source.Timestamp),
		ApplyFn: func(g *GameState, q *Permanent, chars *Characteristics) {
			plural := cardTypePlural[source.ChosenCardType]
			if plural == "" || q == nil || chars == nil || q.Controller != source.Controller {
				return
			}
			creature := false
			for _, t := range chars.Types {
				if strings.EqualFold(t, "creature") {
					creature = true
					break
				}
			}
			if !creature {
				return
			}
			chars.Keywords = append(chars.Keywords, "protection from "+plural)
		},
	})
}
