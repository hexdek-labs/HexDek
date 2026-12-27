package astload

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// stat_qualifiers.go — "creature with power N or greater", "creature with
// toughness N or less", "permanent with mana value N or less".
//
// The exporter keeps the object as Filter{base: creature} and drops the
// "with <stat> N or greater/less" rider, so:
//
//	Retribution of the Meek  "destroy all creatures with power 4 or
//	                          greater" destroyed EVERY creature;
//	Bring Down               "destroy target creature with power 4 or
//	                          greater" could kill a 1/1;
//	Abrupt Decay             "destroy target nonland permanent with mana
//	                          value 3 or less" could kill a 7-drop.
//
// For each effect filter the ability's text qualifies this way, this pass
// writes the rider back: power and toughness as Extra "power>=N" /
// "power<=N" / "toughness>=N" / "toughness<=N" (read by the engine's
// permanent matcher against layer-effective P/T), mana value into the
// filter's own ManaValueOp / ManaValue.
//
// Only battlefield nouns are touched (creature, permanent, artifact,
// enchantment, planeswalker, land), and only filters whose base is that
// noun. A "target ..." phrase pairs with targeted filters, an "all ..." /
// "each ..." phrase with untargeted all/each filters. Several phrases pair
// with filters in order only when the counts agree; otherwise the ability
// is left as exported. A modal ability is matched mode by mode.

var statQualifierRE = regexp.MustCompile(`\b(target|all|each)\s+((?:[a-z+/-]+ ){0,4}?)(creatures?|permanents?|artifacts?|enchantments?|planeswalkers?|lands?) with (power|toughness|mana value) (\d+) or (greater|less|more)\b`)

// statPhrase is one "<quantifier> <noun> with <stat> N or <dir>" match.
type statPhrase struct {
	targeted bool
	noun     string // singular
	stat     string // power / toughness / mana value
	op       string // ">=" / "<="
	n        int
}

func parseStatPhrases(low string) []statPhrase {
	var out []statPhrase
	for _, m := range statQualifierRE.FindAllStringSubmatch(low, -1) {
		bad := false
		for _, w := range strings.Fields(m[2]) {
			switch w {
			case "equal", "number", "where", "as", "to", "from", "among", "for", "that",
				"this", "if", "the", "a", "an", "of", "player", "players", "opponent",
				"opponents", "you", "with", "and", "each", "all", "target", "control", "controls":
				bad = true
			}
		}
		if bad {
			continue
		}
		n, err := strconv.Atoi(m[5])
		if err != nil {
			continue
		}
		op := ">="
		if m[6] == "less" {
			op = "<="
		}
		noun := m[3]
		if strings.HasSuffix(noun, "s") {
			noun = noun[:len(noun)-1]
		}
		out = append(out, statPhrase{targeted: m[1] == "target", noun: noun, stat: m[4], op: op, n: n})
	}
	return out
}

// statFilters collects, in walk order, the targeted (targeted=true) or
// untargeted all/each (targeted=false) filters reachable from v.
func statFilters(v reflect.Value, targeted bool, out *[]*gameast.Filter, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		statFilters(v.Elem(), targeted, out, depth+1)
	case reflect.Struct:
		if v.Type() == filterType {
			if v.CanAddr() {
				f := v.Addr().Interface().(*gameast.Filter)
				q := strings.ToLower(f.Quantifier)
				if targeted && f.Targeted {
					*out = append(*out, f)
				} else if !targeted && !f.Targeted && (q == "all" || q == "each") {
					*out = append(*out, f)
				}
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				statFilters(v.Field(i), targeted, out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			statFilters(v.Index(i), targeted, out, depth+1)
		}
	}
}

// StatExtra is the Extra word the engine reads for a power/toughness rider:
// "power>=4", "toughness<=2".
func StatExtra(stat, op string, n int) string {
	return stat + op + strconv.Itoa(n)
}

func applyStatPhrase(f *gameast.Filter, p statPhrase) {
	if p.stat == "mana value" {
		if f.ManaValueOp == "" {
			n := p.n
			f.ManaValueOp, f.ManaValue = p.op, &n
		}
		return
	}
	addExtra(f, StatExtra(p.stat, p.op, p.n))
}

func recoverStatQualifiers(raw string, root interface{}) {
	low := strings.ToLower(raw)
	phrases := parseStatPhrases(low)
	if len(phrases) == 0 {
		return
	}
	for _, targeted := range []bool{true, false} {
		var ps []statPhrase
		for _, p := range phrases {
			if p.targeted == targeted {
				ps = append(ps, p)
			}
		}
		if len(ps) == 0 {
			continue
		}
		var all []*gameast.Filter
		statFilters(reflect.ValueOf(root), targeted, &all, 0)
		var fs []*gameast.Filter
		for _, f := range all {
			for _, p := range ps {
				if strings.ToLower(strings.TrimSpace(f.Base)) == p.noun {
					fs = append(fs, f)
					break
				}
			}
		}
		if len(fs) != len(ps) {
			continue
		}
		for i, f := range fs {
			if strings.ToLower(strings.TrimSpace(f.Base)) != ps[i].noun {
				fs = nil
				break
			}
		}
		for i, f := range fs {
			applyStatPhrase(f, ps[i])
		}
	}
}

// recoverStatQualifiersEffect matches a Choice mode by mode (bullet
// segments pair with options when the counts agree).
func recoverStatQualifiersEffect(eff gameast.Effect, raw string) {
	if eff == nil || raw == "" {
		return
	}
	if ch, ok := eff.(*gameast.Choice); ok {
		segs := strings.Split(strings.ToLower(raw), "•")
		if len(segs)-1 == len(ch.Options) {
			for i, opt := range ch.Options {
				recoverStatQualifiersEffect(opt, segs[i+1])
			}
		}
		return
	}
	recoverStatQualifiers(raw, eff)
}

func postProcessStatQualifiers(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverStatQualifiersEffect(a.Effect, a.Raw)
		case *gameast.Triggered:
			recoverStatQualifiersEffect(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification == nil || a.Modification.ModKind != "typed_spell_effect" {
				continue
			}
			if len(a.Modification.Args) == 1 {
				if e, ok := a.Modification.Args[0].(gameast.Effect); ok {
					recoverStatQualifiersEffect(e, a.Raw)
				}
				continue
			}
			recoverStatQualifiers(a.Raw, a.Modification.Args)
		}
	}
	for _, f := range card.Faces {
		postProcessStatQualifiers(f)
	}
}
