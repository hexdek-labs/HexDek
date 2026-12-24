package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Exile the top two cards of your library. You may play them this turn."
// (#1190 follow-up: Bonehoard Dracosaur, Ecstatic Beauty, Jeska's Will,
// Chandra, Fire Artisan …)
//
// The exporter writes 60 of these Exile nodes with Filter base "card" and
// no count, which the engine reads as "exile target card from a graveyard",
// and some "library_top" nodes keep count 1 when the sentence says "top
// three". The loader restores both from the ability's own sentence: base
// library_top and the printed count. Only "your library" is rewritten; the
// other players' libraries are a different shape.

var exileTopOfYourLibraryRE = regexp.MustCompile(`exile the top (?:(a|one|two|three|four|five|six|seven|eight|nine|ten|\d+) )?cards? of your library`)

var exileTopCountWords = map[string]int{
	"": 1, "a": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
}

func postProcessExileLibraryTop(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
		}
		m := exileTopOfYourLibraryRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil || strings.Count(strings.ToLower(raw), "exile the top") != 1 {
			continue
		}
		n, ok := exileTopCountWords[m[1]]
		if !ok {
			v, err := strconv.Atoi(m[1])
			if err != nil || v <= 0 {
				continue
			}
			n = v
		}
		forEachExile(ab, func(e *gameast.Exile) {
			switch e.Target.Base {
			case "card":
				if e.Target.Count != nil || e.Target.Targeted {
					return
				}
			case "library_top":
			default:
				return
			}
			e.Target.Base = "library_top"
			e.Target.Count = gameast.NumInt(n)
		})
	}
	for _, f := range card.Faces {
		postProcessExileLibraryTop(f)
	}
}

// forEachExile visits the Exile effects an ability carries directly (its
// effect, a Sequence, or a typed spell body).
func forEachExile(ab gameast.Ability, fn func(*gameast.Exile)) {
	var visit func(eff gameast.Effect)
	visit = func(eff gameast.Effect) {
		switch e := eff.(type) {
		case *gameast.Exile:
			if e != nil {
				fn(e)
			}
		case *gameast.Sequence:
			if e != nil {
				for _, it := range e.Items {
					visit(it)
				}
			}
		}
	}
	switch a := ab.(type) {
	case *gameast.Triggered:
		visit(a.Effect)
	case *gameast.Activated:
		visit(a.Effect)
	case *gameast.Static:
		if a.Modification != nil && len(a.Modification.Args) > 0 &&
			(a.Modification.ModKind == "typed_spell_effect" || a.Modification.ModKind == "spell_effect") {
			if eff, ok := a.Modification.Args[0].(gameast.Effect); ok {
				visit(eff)
			}
		}
	}
}
