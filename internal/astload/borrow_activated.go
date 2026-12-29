package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// borrow_activated.go — "<this object> has all activated abilities of
// <a set of other objects>" (Trazyn the Infinite, Necrotic Ooze,
// Thranduil, Mirran Safehouse, Robaran Mercenaries, Marvin, Experiment
// Kraj, Sharkey, Drana and Linvala, Myr Welder, Dark Impostor, Patchwork
// Crawler, Manascape Refractor). The grammar leaves the sentence as a
// parsed_tail / conditional_static with the text in it (or, for a
// long-tail placeholder such as Trazyn, only in the oracle text), so none
// of these cards borrowed anything.
//
// One compiler rule turns the phrase family into one part,
//
//	Static{Modification{ModKind: "borrow_activated_abilities",
//	       Args: [zone, Filter, except]}}
//
// with zone "graveyard" (Filter.YouControl = your graveyard only),
// "battlefield" (YouControl / OpponentControls = whose permanents) or
// "exiled_with" (the cards linked to this object, CR §607.2a); the
// Filter's Base is the card type ("card" for any), CreatureTypes a
// subtype, Extra "legendary" / "other" / "counter:+1/+1" /
// "not_same_name"; except is "" or "mana" (Sharkey). The engine resolves
// the part in gameengine/borrowed_activated.go.
//
// Not covered: grants to a group ("creatures you control have all
// activated abilities of ...": Steward of the Harvest, Hazel's
// Brewmaster), Mairsil's cage counters (a per_card handler owns it) and
// Conspicuous Snoop / Skill Borrower's library top.

const BorrowActivatedKind = "borrow_activated_abilities"

var (
	borrowSentenceRE = regexp.MustCompile(`^(?:[a-z' ]{1,40} [-—] )?(?:as long as [^,]+ is on the battlefield, )?([a-z~][a-z0-9' ,~/+-]*?) (?:has|have) all activated abilities of (.+?)\.?$`)
	// "Creatures you control [with +1/+1 counters on them] have ..."
	// (Steward of the Harvest, Agatha's Soul Cauldron), "Foods you
	// control have ..." (Hazel's Brewmaster): the abilities go to each
	// permanent of that group the source's controller controls.
	borrowGroupSubjectRE = regexp.MustCompile(`^(creatures|foods|artifacts|lands|permanents) you control( with \+1/\+1 counters on them)?$`)

	borrowGraveyardRE  = regexp.MustCompile(`^all (?:([a-z]+) )?cards in (all graveyards|your graveyard)$`)
	borrowControlledRE = regexp.MustCompile(`^(?:all )?(legendary )?(creatures|lands|artifacts) (you control|your opponents control)( that don't have the same name as this creature)?( except mana abilities)?$`)
	borrowExiledWithRE = regexp.MustCompile(`^all (?:(creature|artifact|land) )?cards exiled with (?:it|~|this creature|this artifact)$`)
)

var borrowSingular = map[string]string{"creatures": "creature", "lands": "land", "artifacts": "artifact"}

var borrowCardTypes = map[string]bool{"artifact": true, "creature": true, "land": true, "enchantment": true, "planeswalker": true}

// "As long as the top card of your library is an artifact or creature
// card, this creature has all activated abilities of that card" (Skill
// Borrower; Conspicuous Snoop's "a Goblin card"): zone library_top, the
// card's types as "types:a|b" in Extra, a creature type in CreatureTypes.
var borrowLibraryTopRE = regexp.MustCompile(`^as long as the top card of your library is an? (.+?) card, (?:~|this creature|it) has all activated abilities of that card\.?$`)

// borrowStatic returns the borrow part for one sentence, or nil.
func borrowStatic(sentence string) *gameast.Static {
	s := strings.ToLower(strings.TrimSpace(sentence))
	s = strings.ReplaceAll(s, "’", "'")
	if m := borrowLibraryTopRE.FindStringSubmatch(s); m != nil {
		f := gameast.Filter{Base: "card", Quantifier: "one"}
		var types []string
		for _, w := range strings.Split(m[1], " or ") {
			w = strings.TrimSpace(w)
			switch {
			case borrowCardTypes[w]:
				types = append(types, w)
			case !strings.Contains(w, " ") && w != "":
				f.CreatureTypes = append(f.CreatureTypes, w)
			default:
				return nil
			}
		}
		if len(types) > 0 && len(f.CreatureTypes) > 0 {
			return nil // "an artifact or Goblin card": not a shape seen
		}
		if len(types) > 0 {
			f.Extra = []string{"types:" + strings.Join(types, "|")}
		}
		return &gameast.Static{
			Modification: &gameast.Modification{ModKind: BorrowActivatedKind, Args: []interface{}{"library_top", f, ""}},
			Raw:          s,
		}
	}
	m := borrowSentenceRE.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	// The subject is this object, or a group of permanents its
	// controller controls (a 4th arg: the recipients' filter).
	subj := m[1]
	var recipients *gameast.Filter
	if g := borrowGroupSubjectRE.FindStringSubmatch(subj); g != nil {
		r := gameast.Filter{Base: strings.TrimSuffix(g[1], "s"), Quantifier: "all", YouControl: true}
		if r.Base == "food" {
			r.Base, r.CreatureTypes = "artifact", []string{"food"}
		}
		if g[2] != "" {
			r.Extra = []string{"counter:+1/+1"}
		}
		recipients = &r
	} else if strings.Contains(subj, " you control") || strings.Contains(subj, ",") || strings.HasPrefix(subj, "each ") ||
		strings.Contains(m[0], " have all activated") {
		return nil
	}
	zone, f, except, ok := borrowSource(m[2])
	if !ok {
		return nil
	}
	args := []interface{}{zone, f, except}
	if recipients != nil {
		args = append(args, *recipients)
	}
	return &gameast.Static{
		Modification: &gameast.Modification{ModKind: BorrowActivatedKind, Args: args},
		Raw:          s,
	}
}

func borrowSource(src string) (zone string, f gameast.Filter, except string, ok bool) {
	f = gameast.Filter{Base: "card", Quantifier: "all"}
	if m := borrowGraveyardRE.FindStringSubmatch(src); m != nil {
		switch t := m[1]; {
		case t == "":
		case borrowCardTypes[t]:
			f.Base = t
		default:
			f.CreatureTypes = []string{t}
		}
		f.YouControl = m[2] == "your graveyard"
		return "graveyard", f, "", true
	}
	if m := borrowControlledRE.FindStringSubmatch(src); m != nil {
		f.Base = borrowSingular[m[2]]
		if m[1] != "" {
			f.Extra = append(f.Extra, "legendary")
		}
		if m[3] == "you control" {
			f.YouControl = true
		} else {
			f.OpponentControls = true
		}
		if m[4] != "" {
			f.Extra = append(f.Extra, "not_same_name")
		}
		if m[5] != "" {
			except = "mana"
		}
		return "battlefield", f, except, true
	}
	// "all cards you own in exile with cage counters on them" (Mairsil):
	// the cards its enter ability caged (marked "cage_counter").
	if src == "all cards you own in exile with cage counters on them" {
		f.YouControl = true
		f.Extra = []string{"marker:cage_counter"}
		return "exile_marked", f, "", true
	}
	switch src {
	case "all lands on the battlefield":
		f.Base = "land"
		return "battlefield", f, "", true
	case "each other creature with a +1/+1 counter on it":
		f.Base = "creature"
		f.Extra = []string{"other", "counter:+1/+1"}
		return "battlefield", f, "", true
	}
	if m := borrowExiledWithRE.FindStringSubmatch(src); m != nil {
		if m[1] != "" {
			f.Base = m[1]
		}
		return "exiled_with", f, "", true
	}
	return "", f, "", false
}

// postProcessBorrowActivated rewrites a parsed_tail / conditional_static
// that is the borrow sentence into the borrow part.
func postProcessBorrowActivated(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for i, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		switch st.Modification.ModKind {
		case "parsed_tail", "conditional_static", "has_all_activated_abilities_of", "top_card_borrow",
			"permanents_have_keyword", "anthem_by_counter_presence_plural":
		default:
			continue
		}
		text := st.Raw
		if len(st.Modification.Args) > 0 {
			if a, ok := st.Modification.Args[0].(string); ok && strings.Contains(a, " has all activated abilities of ") {
				text = a
			}
		}
		if !strings.Contains(text, "all activated abilities of") {
			continue
		}
		if n := strings.ToLower(card.Name); n != "" {
			text = strings.ReplaceAll(strings.ToLower(text), n, "~")
		}
		if b := borrowStatic(text); b != nil {
			card.Abilities[i] = b
			// "You may activate each of those abilities only once each
			// turn" (Mairsil) right after it limits the borrowed copies.
			if i+1 < len(card.Abilities) && borrowOncePerTurnLine(card.Abilities[i+1]) {
				f := b.Modification.Args[1].(gameast.Filter)
				f.Extra = append(append([]string{}, f.Extra...), "once_per_turn")
				b.Modification.Args[1] = f
				card.Abilities = append(card.Abilities[:i+1], card.Abilities[i+2:]...)
			}
		}
	}
}

func borrowOncePerTurnLine(ab gameast.Ability) bool {
	st, ok := ab.(*gameast.Static)
	return ok && strings.Contains(strings.ToLower(st.Raw), "activate each of those abilities only once each turn")
}
