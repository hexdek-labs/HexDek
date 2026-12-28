package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// target_type_or.go — "target artifact or enchantment", "target creature or
// planeswalker", "target artifact, creature, or land" (Disenchant,
// Naturalize, Krosan Grip, Hero's Downfall, Vault Guardsman, ...).
//
// The exporter keeps only the first type of such a target as the filter's
// base ("artifact"), so Disenchant could not target an enchantment and
// Hero's Downfall could not target a planeswalker: the spell fizzled or
// picked the wrong object. The loader puts the whole list back into the
// base ("artifact or enchantment"); the engine's base matcher already reads
// compound "X or Y" bases.
//
// The phrase is matched to its filter by position: the n-th "target" word
// of the ability's text is the n-th targeted filter, and the rewrite only
// happens when that filter's base is the list's first type. A list followed
// by "card" or "spell" names a card in a zone or a spell and is left alone.

var (
	targetTypeOrRE = regexp.MustCompile(`\btarget ((?:(?:artifact|enchantment|creature|land|planeswalker|battle), )*(?:artifact|enchantment|creature|land|planeswalker|battle),? (?:and/)?or (?:artifact|enchantment|creature|land|planeswalker|battle))\b( cards?| spells?)?`)
	targetWordOnlyRE = regexp.MustCompile(`\btarget\b`)
)

func postProcessTargetTypeOr(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
		}
		recoverTargetTypeOr(strings.ToLower(raw), ab)
	}
	for _, f := range card.Faces {
		postProcessTargetTypeOr(f)
	}
}

func recoverTargetTypeOr(raw string, root interface{}) {
	if raw == "" || !strings.Contains(raw, " or ") {
		return
	}
	matches := targetTypeOrRE.FindAllStringSubmatchIndex(raw, -1)
	if len(matches) == 0 {
		return
	}
	var filters []*gameast.Filter
	targetedFilters(reflect.ValueOf(root), &filters, 0)
	for _, m := range matches {
		if m[4] >= 0 { // "... card" / "... spell": not a permanent
			continue
		}
		list := raw[m[2]:m[3]]
		n := len(targetWordOnlyRE.FindAllStringIndex(raw[:m[0]], -1))
		if n >= len(filters) {
			continue
		}
		f := filters[n]
		types := splitTypeList(list)
		if len(types) < 2 || strings.ToLower(strings.TrimSpace(f.Base)) != types[0] {
			continue
		}
		f.Base = strings.Join(types, " or ")
	}
}

// splitTypeList turns "artifact, creature, or land" into its types.
func splitTypeList(list string) []string {
	list = strings.ReplaceAll(list, "and/or", "or")
	list = strings.ReplaceAll(list, ", or ", ", ")
	list = strings.ReplaceAll(list, " or ", ", ")
	var out []string
	for _, p := range strings.Split(list, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
