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
// stat_qualifiers.go.) A compound subject ("artifacts and enchantments",
// "each creature and each planeswalker", "non-Dragon creatures") is fixed
// the same way (applyMassBase).

var modalMassPhraseRE = regexp.MustCompile(`\b(?:all|each) ([a-z0-9 ,'/-]+?)(?:\.|$| to their owners?'? hands?)`)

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

// massCompoundTypes are the card types a compound mass subject lists.
var massCompoundTypes = map[string]string{
	"creature": "creature", "creatures": "creature",
	"planeswalker": "planeswalker", "planeswalkers": "planeswalker",
	"artifact": "artifact", "artifacts": "artifact",
	"enchantment": "enchantment", "enchantments": "enchantment",
	"battle": "battle", "battles": "battle",
	"land": "land", "lands": "land",
}

var reMassSubtypeCreatures = regexp.MustCompile(`^([a-z]+) creatures?$`)

var reMassNonType = regexp.MustCompile(`^non-?([a-z]+) (creatures?|permanents?|artifacts?)$`)

// applyMassBase fixes the subject itself: a list of types ("artifacts and
// enchantments", "creature and each planeswalker", "creature,
// planeswalker, and battle" — the export keeps the first) becomes "<t> or
// <t>", and "non-Dragon creatures" (exported with base "non") becomes base
// creature with the "non-dragon" extra the matcher reads; "Dragon creatures"
// (exported with base "dragon") becomes base creature of that type.
func applyMassBase(f *gameast.Filter, phrase string) {
	p := strings.TrimRight(phrase, " ;")
	// A plural type base ("planeswalkers": Blood on the Snow) is singular
	// to the matcher.
	if t, ok := massCompoundTypes[strings.ToLower(strings.TrimSpace(f.Base))]; ok {
		f.Base = t
	}
	if m := reMassNonType.FindStringSubmatch(p); m != nil && strings.EqualFold(strings.TrimSpace(f.Base), "non") {
		f.Base = massCompoundTypes[m[2]]
		if f.Base == "" {
			f.Base = strings.TrimSuffix(m[2], "s")
		}
		addExtra(f, "non-"+m[1])
		return
	}
	if m := reMassSubtypeCreatures.FindStringSubmatch(p); m != nil && strings.EqualFold(strings.TrimSpace(f.Base), m[1]) {
		if _, isType := massCompoundTypes[m[1]]; !isType {
			f.Base = "creature"
			f.CreatureTypes = append(f.CreatureTypes, m[1])
			return
		}
	}
	words := strings.Fields(strings.NewReplacer(",", " ", " and each ", " and ", " and/or ", " and ").Replace(" " + p + " "))
	var types []string
	for _, w := range words {
		if w == "and" || w == "each" || w == "or" {
			continue
		}
		t, ok := massCompoundTypes[w]
		if !ok {
			return // some other word: not a plain list of types
		}
		types = append(types, t)
	}
	if len(types) < 2 || !strings.EqualFold(strings.TrimSpace(f.Base), types[0]) {
		return
	}
	f.Base = strings.Join(types, " or ")
}

// applyMassRider writes the riders of phrase ("creature you don't
// control", "creature with flying", "nontoken creatures") onto f.
func applyMassRider(f *gameast.Filter, phrase string) {
	applyMassBase(f, phrase)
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
