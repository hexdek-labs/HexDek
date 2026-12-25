package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tutor_count_tapped.go — #1292 (Migration Path).
//
// "Search your library for up to two basic land cards, put them onto the
// battlefield tapped, then shuffle" is exported as a Tutor with count 1
// and destination "battlefield": Migration Path fetched one land,
// untapped. The count word and the "tapped" survive only in the
// sentence. This pass reads them back:
//
//   - "search … library for [up to] two|three|four|five <cards> … put them
//     …" with an exported count of 1 → that count;
//   - "… onto the battlefield tapped" with destination "battlefield" →
//     "battlefield_tapped".
//
// Split placements ("put one onto the battlefield tapped and the other
// into your hand" — Kodama's Reach, Cultivate) and opponent-chosen piles
// (Intuition, Gifts Ungiven, "with different names") are left alone.

var (
	tutorCountRE = regexp.MustCompile(`\bsearch (?:your|their|his or her|that player's|its owner's) library for (?:up to )?(two|three|four|five) `)
	tutorNumbers = map[string]int{"two": 2, "three": 3, "four": 4, "five": 5}
)

func tutorSplitOrPile(raw string) bool {
	return strings.Contains(raw, " the other") || strings.Contains(raw, "put one ") ||
		strings.Contains(raw, "different names") || strings.Contains(raw, "different powers") ||
		strings.Contains(raw, "opponent chooses") || strings.Contains(raw, "an opponent")
}

func postProcessTutorCountTapped(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			bindTutorCountTapped(a.Effect, a.Raw)
		case *gameast.Activated:
			bindTutorCountTapped(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			for _, arg := range a.Modification.Args {
				switch x := arg.(type) {
				case gameast.Effect:
					bindTutorCountTapped(x, a.Raw)
				case *gameast.Triggered:
					bindTutorCountTapped(x.Effect, x.Raw)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTutorCountTapped(f)
	}
}

func bindTutorCountTapped(eff gameast.Effect, raw string) {
	low := strings.ToLower(raw)
	switch e := eff.(type) {
	case *gameast.Tutor:
		// "put one onto the battlefield tapped and the other into your
		// hand" (Kodama's Reach, Flare of Cultivation, Navigation Orb,
		// Troop of Ponies): two cards, split placement. Exported as one
		// card to the battlefield untapped (tape r5 g406).
		if strings.Contains(low, "put one onto the battlefield tapped and the other into your hand") &&
			e.Destination == "battlefield" {
			if n, ok := e.Count.IntVal(); ok && n == 1 {
				if m := tutorCountRE.FindStringSubmatch(low); m != nil && tutorNumbers[m[1]] == 2 {
					e.Count = *gameast.NumInt(2)
					e.Destination = "split_battlefield_tapped_hand"
				}
			}
			return
		}
		if tutorSplitOrPile(low) {
			return
		}
		if n, ok := e.Count.IntVal(); ok && n == 1 && strings.Contains(low, "put them ") {
			if m := tutorCountRE.FindStringSubmatch(low); m != nil {
				e.Count = *gameast.NumInt(tutorNumbers[m[1]])
			}
		}
		if e.Destination == "battlefield" && strings.Contains(low, "onto the battlefield tapped") {
			e.Destination = "battlefield_tapped"
		}
	case *gameast.Sequence:
		for _, it := range e.Items {
			bindTutorCountTapped(it, raw)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			bindTutorCountTapped(it, raw)
		}
	case *gameast.Optional_:
		bindTutorCountTapped(e.Body, raw)
	case *gameast.Conditional:
		bindTutorCountTapped(e.Body, raw)
		bindTutorCountTapped(e.ElseBody, raw)
	}
}
