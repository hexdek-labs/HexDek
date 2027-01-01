package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// modal_mass_riders.go — the riders a modal spell's mass mode prints
// after "all" / "each", read back mode by mode: "each creature you don't
// control" / "your opponents control" (Artistic Process, Iroh's
// Demonstration, Smash to Dust), "each creature you control", "each
// creature with flying" / "without flying" (Take Down, Hurly-Burly),
// "all nontoken creatures". The exporter keeps only the noun
// (Filter{base: creature, quantifier: each}), so the mode hit every
// creature. A mode's bullet text pairs with its Choice option when the
// counts agree, and a rider is written only to a mode carrying exactly one
// such filter. (Power / toughness / mana value riders are
// stat_qualifiers.go.)

var modalMassPhraseRE = regexp.MustCompile(`\b(?:all|each) ([a-z ,'/-]+?)(?:\.|$| to their owners?'? hands?)`)

func postProcessModalMassRiders(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			modalMassRiders(a.Effect, a.Raw)
		case *gameast.Triggered:
			modalMassRiders(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" && len(a.Modification.Args) == 1 {
				if e, ok := a.Modification.Args[0].(gameast.Effect); ok {
					modalMassRiders(e, a.Raw)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessModalMassRiders(f)
	}
}

func modalMassRiders(eff gameast.Effect, raw string) {
	ch, ok := eff.(*gameast.Choice)
	if !ok || raw == "" {
		return
	}
	segs := strings.Split(strings.ToLower(raw), "•")
	if len(segs)-1 != len(ch.Options) {
		return
	}
	for i, opt := range ch.Options {
		ms := modalMassPhraseRE.FindAllStringSubmatch(segs[i+1], -1)
		var fs []*gameast.Filter
		massFilters(reflect.ValueOf(opt), &fs, 0)
		if len(ms) != 1 || len(fs) != 1 {
			continue
		}
		applyMassRider(fs[0], strings.TrimSpace(ms[0][1]))
	}
}

// applyMassRider writes the riders of phrase ("creature you don't
// control", "creature with flying", "nontoken creatures") onto f.
func applyMassRider(f *gameast.Filter, phrase string) {
	p := strings.TrimRight(phrase, " ;")
	switch {
	case strings.HasSuffix(p, " you don't control"), strings.HasSuffix(p, " your opponents control"):
		if !f.YouControl {
			f.OpponentControls = true
		}
	case strings.HasSuffix(p, " you control"):
		if !f.OpponentControls {
			f.YouControl = true
		}
	}
	switch {
	case strings.HasSuffix(p, " without flying"):
		addExtra(f, "without_flying")
	case strings.HasSuffix(p, " with flying"):
		addExtra(f, "flying")
	}
	if strings.HasPrefix(p, "nontoken ") {
		f.NonToken = true
	}
}
