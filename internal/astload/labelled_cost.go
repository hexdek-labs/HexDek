package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Ability-word / keyword-labelled activated costs (#1206).
//
// "Domain — {5}{R}: ...", "Boast — {4}{R}: ...", "Exhaust — {2}{G}{G}: ...",
// "Cohort — {T}, Untap an untapped Ally you control: ..." — the exporter
// leaves the labelled cost unstructured: Cost.Mana is null and the whole
// "<label> - {5}{r}" piece sits in Cost.Extra, which ActivateAbility does
// not charge. The abilities were free (273 cards in the 2026-10 export).
// Until the exporter structures the cost, the loader lifts the leading mana
// symbols into Cost.Mana and {T} into Cost.Tap. The Extra entry is kept, so
// label readers (channel detection, boast, exhaust) still see it.

// The label is any run without braces or a colon (#1279): flavour-word
// labels carry punctuation and digits ("i love squirrels! - {1}{g}{g}{g}",
// "warp-strike - {3}", "descend 8 - {4}{u}{b}", "throw ... - {3}"), and the
// old [a-z' ] class let those ten abilities activate for free. The Unbeatable
// Squirrel Girl doubled her Squirrels for nothing until the board held
// thousands and Loki seeds 11 and 13 hung minting them.
var labelledCostRE = regexp.MustCompile(`^([^{}:]+?) - ((?:\{[^}]+\})+)`)
var costSymbolRE = regexp.MustCompile(`\{([^}]+)\}`)
var bareCostSymbolsRE = regexp.MustCompile(`^(?:\{[^}]+\})+$`)

// LabelledCost splits a labelled cost entry: label ("boast") and the leading
// symbol run ("{4}{r}"). ok is false when the entry has no such shape.
func LabelledCost(extra string) (label, symbols string, ok bool) {
	m := labelledCostRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(extra)))
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// parseCostSymbols turns "{4}{r}{t}" into mana symbols plus a tap flag. ok
// is false on any symbol it does not understand, so an odd cost is left
// exactly as the exporter wrote it.
func parseCostSymbols(s string) (mana []gameast.ManaSymbol, tap, ok bool) {
	for _, m := range costSymbolRE.FindAllStringSubmatch(s, -1) {
		tok := m[1]
		raw := "{" + tok + "}"
		switch {
		case tok == "t":
			tap = true
		case tok == "x":
			mana = append(mana, gameast.ManaSymbol{Raw: raw, IsX: true})
		case tok == "c":
			mana = append(mana, gameast.ManaSymbol{Raw: raw, Color: []string{"C"}})
		case len(tok) == 1 && strings.Contains("wubrg", tok):
			mana = append(mana, gameast.ManaSymbol{Raw: raw, Color: []string{strings.ToUpper(tok)}})
		case len(tok) == 3 && tok[1] == '/' && strings.ContainsRune("wubrg", rune(tok[0])) && strings.ContainsRune("wubrg", rune(tok[2])):
			mana = append(mana, gameast.ManaSymbol{Raw: raw, Color: []string{strings.ToUpper(tok[:1]), strings.ToUpper(tok[2:])}})
		default:
			n, err := strconv.Atoi(tok)
			if err != nil || n < 0 {
				return nil, false, false
			}
			mana = append(mana, gameast.ManaSymbol{Raw: raw, Generic: n})
		}
	}
	return mana, tap, true
}

// liftLabelledCost fills Cost.Mana / Cost.Tap from a labelled Extra entry
// when the exporter left Cost.Mana empty.
func liftLabelledCost(a *gameast.Activated) {
	if a == nil || a.Cost.Mana != nil {
		return
	}
	for _, e := range a.Cost.Extra {
		_, syms, ok := LabelledCost(e)
		if !ok {
			// A bare mana entry: "{2}, {T}, Sacrifice this land: ..."
			// (Demolition Field), "{2}, {T}: ..." (Elixir of Immortality)
			// left "{2}" in Extra with Cost.Mana null, so the ability
			// was free (30 abilities in the 2026-10 export).
			if bare := strings.ToLower(strings.TrimSpace(e)); bareCostSymbolsRE.MatchString(bare) {
				syms, ok = bare, true
			}
		}
		if !ok {
			continue
		}
		mana, tap, ok := parseCostSymbols(syms)
		if !ok {
			return
		}
		if len(mana) > 0 {
			a.Cost.Mana = &gameast.ManaCost{Symbols: mana}
		}
		if tap {
			a.Cost.Tap = true
		}
		return
	}
}

func postProcessLabelledCosts(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			liftLabelledCost(a)
		}
	}
	for _, f := range card.Faces {
		postProcessLabelledCosts(f)
	}
}
