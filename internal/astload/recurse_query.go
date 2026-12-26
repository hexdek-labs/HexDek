package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// recurse_query.go — "Return up to three target land cards from your
// graveyard to your hand" (Life from the Loam), "return up to two target
// creature cards ..." (Sanguine Indulgence, Soul of Innistrad, ~45 more),
// "return another target artifact card ..." (Myr Retriever, Junk Diver,
// Carrion Thrash).
//
// The exporter writes the Recurse query of an "up to N target <type>
// cards" return with base "card" and no count, so the engine returned ONE
// card of ANY type (tape r11 g1004: Life from the Loam returned Defiler of
// Souls and Lightning Skelemental). And "another" was dropped, so a dies
// trigger returned its own source (tape r11 g1002: Myr Retriever returned
// itself). Read both back from the ability text: the type phrase becomes
// the query base, "up to N" its count, and "another" an "another" extra
// the resolver honours (the source card is not a legal choice).

var recurseReturnRE = regexp.MustCompile(`\breturn (up to (one|two|three|four|five) )?(another )?target ([a-z ,/-]+?) cards? from your graveyard to your hand\b`)

var recurseCardTypes = map[string]bool{
	"artifact": true, "creature": true, "enchantment": true, "instant": true,
	"land": true, "planeswalker": true, "sorcery": true, "permanent": true,
}

var recurseCountWords = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5}

// recurseQueryBase turns the ability's type phrase into a query base the
// card matcher reads: one word ("land", "zombie"), or two card types
// joined by "or" / "and/or". Anything longer is left alone.
func recurseQueryBase(phrase string) (string, bool) {
	p := strings.TrimSpace(strings.ReplaceAll(phrase, " and/or ", " or "))
	if !strings.Contains(p, " ") {
		return p, p != "" && p != "multicolored"
	}
	parts := strings.Split(p, " or ")
	if len(parts) == 2 && recurseCardTypes[parts[0]] && recurseCardTypes[parts[1]] {
		return p, true
	}
	return "", false
}

func postProcessRecurseQuery(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		var eff gameast.Effect
		switch a := ab.(type) {
		case *gameast.Activated:
			raw, eff = a.Raw, a.Effect
		case *gameast.Triggered:
			raw, eff = a.Raw, a.Effect
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" && len(a.Modification.Args) > 0 {
				raw = a.Raw
				eff, _ = a.Modification.Args[0].(gameast.Effect)
			}
		}
		m := recurseReturnRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil || eff == nil {
			continue
		}
		rec := singleRecurse(eff)
		if rec == nil || !rec.Query.Targeted {
			continue
		}
		if base, ok := recurseQueryBase(m[4]); ok && (rec.Query.Base == "card" || rec.Query.Base == "") {
			rec.Query.Base = base
		}
		if n, ok := recurseCountWords[m[2]]; ok && rec.Query.Count == nil {
			rec.Query.Quantifier = "up_to_n"
			rec.Query.Count = gameast.NumInt(n)
		}
		if m[3] != "" && !recurseHasExtra(rec.Query.Extra, "another") {
			rec.Query.Extra = append(rec.Query.Extra, "another")
		}
	}
	for _, f := range card.Faces {
		postProcessRecurseQuery(f)
	}
}

// singleRecurse returns eff's Recurse node when it has exactly one
// (directly, or as the only Recurse in a Sequence).
func singleRecurse(eff gameast.Effect) *gameast.Recurse {
	switch e := eff.(type) {
	case *gameast.Recurse:
		return e
	case *gameast.Sequence:
		var found *gameast.Recurse
		for _, it := range e.Items {
			if r, ok := it.(*gameast.Recurse); ok {
				if found != nil {
					return nil
				}
				found = r
			}
		}
		return found
	}
	return nil
}

func recurseHasExtra(extra []string, want string) bool {
	for _, e := range extra {
		if e == want {
			return true
		}
	}
	return false
}
