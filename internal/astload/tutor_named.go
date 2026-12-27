package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tutor_named.go — "search your library [and/or graveyard] for a card named
// X, ... put it into your hand / onto the battlefield".
//
// The exporter drops the name: the tutor's query is a bare "card" filter,
// so the resolver fetched the highest mana value card in the library
// (Sorin's Guide, Vraska's Scorn and the other planeswalker-deck finders;
// Nissa Revane's +1). It also drops "and/or graveyard" (only the library
// was searched) and, for some rows, "put it onto the battlefield" (the
// card went to hand: Nissa Revane's Nissa's Chosen, Elspeth, Undaunted
// Hero's Sunlit Hoplite). Read all three back from the ability's text:
//   - Extra "named:<lower-case name>" restricts the query to that name;
//   - Extra "also_graveyard" lets the resolver search the graveyard too;
//   - Destination "battlefield" when the text says "onto the battlefield".

var tutorNamedRE = regexp.MustCompile(`search your library( and/or graveyard)? for a card named (.+?)(?:, reveal|, and put|, put| and put|, then|$)`)

// tutorNamedSpec reads the name, graveyard flag and battlefield flag off an
// ability's text. ok is false for any other wording, including a named card
// offered as one alternative ("a basic land card or a card named ...").
func tutorNamedSpec(raw string) (name string, graveyard, battlefield, ok bool) {
	if !strings.Contains(raw, "card named") && !strings.Contains(raw, "Card named") {
		return "", false, false, false
	}
	r := strings.ToLower(strings.TrimSpace(raw))
	if strings.Contains(r, " or a card named ") {
		return "", false, false, false
	}
	m := tutorNamedRE.FindStringSubmatch(r)
	if m == nil {
		return "", false, false, false
	}
	name = strings.TrimSpace(m[2])
	if name == "" || name == "~" {
		return "", false, false, false
	}
	head := "search your library" + m[1] + " for a card named " + m[2]
	rest := r[strings.Index(r, head)+len(head):]
	battlefield = strings.Contains(rest, "onto the battlefield")
	return name, m[1] != "", battlefield, true
}

func markTutorNamed(eff gameast.Effect, name string, graveyard, battlefield bool) bool {
	switch e := eff.(type) {
	case *gameast.Tutor:
		if b := strings.ToLower(e.Query.Base); b != "card" && b != "" {
			return false
		}
		addExtra(&e.Query, "named:"+name)
		if graveyard {
			addExtra(&e.Query, "also_graveyard")
		}
		if battlefield && (e.Destination == "" || e.Destination == "hand") {
			e.Destination = "battlefield"
		}
		return true
	case *gameast.Optional_:
		return markTutorNamed(e.Body, name, graveyard, battlefield)
	case *gameast.Sequence:
		for _, it := range e.Items {
			if markTutorNamed(it, name, graveyard, battlefield) {
				return true
			}
		}
	}
	return false
}

func postProcessTutorNamed(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		var raw string
		var effs []gameast.Effect
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw, effs = a.Raw, []gameast.Effect{a.Effect}
		case *gameast.Activated:
			raw, effs = a.Raw, []gameast.Effect{a.Effect}
		case *gameast.Static:
			if a.Modification == nil || a.Modification.ModKind != "typed_spell_effect" {
				continue
			}
			raw = a.Raw
			for _, arg := range a.Modification.Args {
				if e, ok := arg.(gameast.Effect); ok {
					effs = append(effs, e)
				}
			}
		default:
			continue
		}
		name, gy, bf, ok := tutorNamedSpec(raw)
		if !ok {
			continue
		}
		for _, e := range effs {
			if e != nil && markTutorNamed(e, name, gy, bf) {
				break
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTutorNamed(f)
	}
}
